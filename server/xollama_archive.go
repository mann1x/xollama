package server

import (
	"archive/zip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/internal/xarchive"
	"github.com/ollama/ollama/manifest"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/version"
)

// `xollama archive` for one model (docs/xollama/archive.mdx). Export streams
// the zip; import is the CLI sending each blob with /api/blobs, which checks
// its digest, then naming the manifest here. Both are open to the clients
// create and pull are open to (the API key decides), unlike the system
// archive, which stays on the server's own machine.

// archiveModelBlobs lists the blobs of a named manifest's raw bytes, each
// with its size. A child manifest a list references but the store does not
// hold (a variant never pulled) is left out, as the store leaves it out; any
// other missing blob is a broken model and refused.
func archiveModelBlobs(data []byte) ([]xarchive.Blob, error) {
	digests, err := manifest.ReferencedBlobDigests(data)
	if err != nil {
		return nil, err
	}
	// The manifest's own blob is not one to copy: the manifest travels as
	// manifest.json, and the import writes its blob (WriteManifestBlob). A
	// model pulled before upstream v0.40 has none in blobs/ (its manifest is
	// a file under manifests/), and asking for it refused every such model
	// (v0.40.24-xollama.1 dry run, a gate store's qwen2.5:1.5b).
	self := manifest.NormalizeDigest(fmt.Sprintf("sha256:%x", sha256.Sum256(data)))
	children := map[string]bool{}
	var m manifest.Manifest
	if err := m.UnmarshalJSON(data); err == nil {
		for i := range m.Manifests {
			children[manifest.NormalizeDigest(m.Manifests[i].BlobDigest())] = true
		}
	}
	var out []xarchive.Blob
	for _, d := range digests {
		if manifest.NormalizeDigest(d) == self {
			continue
		}
		p, err := manifest.BlobsPath(d)
		if err != nil {
			return nil, err
		}
		fi, err := os.Stat(p)
		switch {
		case errors.Is(err, fs.ErrNotExist) && children[manifest.NormalizeDigest(d)]:
			slog.Warn("archive: a variant of the model list is not in the store; left out", "digest", d)
			continue
		case errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("the model's blob %s is missing from the store", d)
		case err != nil:
			return nil, err
		}
		out = append(out, xarchive.Blob{Digest: manifest.NormalizeDigest(d), Size: fi.Size()})
	}
	return out, nil
}

// archiveBlobEntry is a blob's entry name: blobs/sha256-<hex>, the store's
// own file name.
func archiveBlobEntry(digest string) string {
	return xarchive.BlobsPrefix + strings.Replace(digest, ":", "-", 1)
}

// ArchiveModelExportHandler streams a model's archive.
func (s *Server) ArchiveModelExportHandler(c *gin.Context) {
	var req api.ArchiveModelExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	n := model.ParseName(req.Model)
	if !n.IsValid() {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid model name %q", req.Model)})
		return
	}
	data, err := manifest.ReadManifestData(n)
	if errors.Is(err, fs.ErrNotExist) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("model %q not found", req.Model)})
		return
	} else if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	blobs, err := archiveModelBlobs(data)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	meta := xarchive.Meta{
		Format: xarchive.Format, Kind: xarchive.KindModel, Created: time.Now().UTC(),
		Xollama: version.Version, OS: runtime.GOOS, Arch: runtime.GOARCH,
		Model: n.DisplayShortest(), ManifestDigest: fmt.Sprintf("sha256:%x", sha256.Sum256(data)), Blobs: blobs,
	}
	var total int64
	for _, b := range blobs {
		total += b.Size
	}

	c.Header("Content-Type", "application/zip")
	c.Header(api.ArchiveBytesHeader, strconv.FormatInt(total+int64(len(data)), 10))
	c.Status(http.StatusOK)
	zw := zip.NewWriter(c.Writer)
	err = func() error {
		if err := xarchive.WriteJSON(zw, xarchive.MetaEntry, meta); err != nil {
			return err
		}
		if err := xarchive.WriteBytes(zw, xarchive.ManifestEntry, data, 0o644); err != nil {
			return err
		}
		for _, b := range blobs {
			p, err := manifest.BlobsPath(b.Digest)
			if err != nil {
				return err
			}
			if _, err := xarchive.WriteFile(zw, archiveBlobEntry(b.Digest), p); err != nil {
				return err
			}
		}
		return zw.Close()
	}()
	if err != nil {
		// The status is sent; a zip with no central directory is what the
		// client sees, and refuses.
		slog.Error("archive: model export broke off", "model", req.Model, "error", err)
		return
	}
	slog.Info("archive: model exported", "model", meta.Model, "blobs", len(blobs), "bytes", total)
}

// ArchiveModelImportHandler stores an archive's manifest under a name once
// every blob it reaches is in the store.
func (s *Server) ArchiveModelImportHandler(c *gin.Context) {
	var req api.ArchiveModelImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	n := model.ParseName(req.Model)
	if !n.IsValid() {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid model name %q", req.Model)})
		return
	}
	data := req.Manifest
	var m manifest.Manifest
	if len(data) == 0 || m.UnmarshalJSON(data) != nil || (len(m.Layers) == 0 && len(m.Manifests) == 0) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "the archive's manifest is not a model manifest"})
		return
	}
	_, err := manifest.ReadManifestData(n)
	exists := err == nil
	if exists && !req.Force {
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("a model named %q exists; import under another name, or pass --force to replace it", n.DisplayShortest())})
		return
	}
	// The manifest's own blob first: it is one of the blobs it reaches.
	own, err := manifest.WriteManifestBlob(data)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	blobs, err := archiveModelBlobs(data)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error() + "; send every blob of the archive first"})
		return
	}
	if err := manifest.WriteManifestData(n, data); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	slog.Info("archive: model imported", "model", n.DisplayShortest(), "blobs", len(blobs), "replaced", exists)
	c.JSON(http.StatusOK, api.ArchiveModelImportResponse{Model: n.DisplayShortest(), Digest: own, Replaced: exists})
}
