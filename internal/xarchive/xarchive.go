// Package xarchive is the format of `xollama archive`: a zip holding one
// model (its manifest and every blob it names) or the server's system
// state (its settings, secrets and installed runners). See
// docs/xollama/archive.mdx.
//
// A plain zip on purpose: any unzip tool lists and extracts it. Blobs are
// stored, not deflated (a GGUF does not compress), and Go's writer switches
// to zip64 by itself past 4 GiB. Only the secrets may be sealed, with a
// password (Seal): everything else stays readable.
package xarchive

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/ollama/ollama/internal/fsowner"
)

// Format is the version of the layout below. A reader refuses a newer one.
const Format = 1

// Kinds of archive.
const (
	KindModel  = "model"
	KindSystem = "system"
)

// Entry names. Directory prefixes end with a slash.
const (
	MetaEntry        = "xollama-archive.json"
	ManifestEntry    = "manifest.json"
	BlobsPrefix      = "blobs/"
	SettingsEntry    = "settings.json"
	EnvironmentEntry = "environment.json"
	SecretsPrefix    = "secrets/"
	SealedEntry      = "secrets.sealed"
	RunnersPrefix    = "runners/"
)

// Blob is one blob of a model archive.
type Blob struct {
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// Meta is MetaEntry: what the archive holds and what wrote it.
type Meta struct {
	Format  int       `json:"format"`
	Kind    string    `json:"kind"`
	Created time.Time `json:"created"`
	Xollama string    `json:"xollama"`
	OS      string    `json:"os"`
	Arch    string    `json:"arch"`

	// A model archive.
	Model          string `json:"model,omitempty"`
	ManifestDigest string `json:"manifest_digest,omitempty"`
	Blobs          []Blob `json:"blobs,omitempty"`

	// A system archive: Sealed says the secrets are SealedEntry, sealed with
	// a password, rather than plain files under SecretsPrefix.
	Sealed  bool     `json:"sealed,omitempty"`
	Secrets []string `json:"secrets,omitempty"`
	Runners bool     `json:"runners,omitempty"`
}

// Check refuses an archive this build cannot read, or of another kind.
func (m Meta) Check(kind string) error {
	switch {
	case m.Format == 0:
		return errors.New("not an xollama archive (no format in " + MetaEntry + ")")
	case m.Format > Format:
		return fmt.Errorf("archive format %d is newer than this xollama reads (%d): update xollama", m.Format, Format)
	case m.Kind != kind:
		return fmt.Errorf("this is a %s archive, not a %s archive", m.Kind, kind)
	}
	return nil
}

// ReadMeta reads MetaEntry from an open archive.
func ReadMeta(zr *zip.Reader) (Meta, error) {
	var m Meta
	data, err := ReadEntry(zr, MetaEntry)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%s: %w", MetaEntry, err)
	}
	return m, nil
}

// maxSmallEntry bounds what ReadEntry loads into memory: the metadata,
// manifest, settings and secrets are kilobytes.
const maxSmallEntry = 64 << 20

// ReadEntry returns the content of one small entry.
func ReadEntry(zr *zip.Reader, name string) ([]byte, error) {
	f := Find(zr, name)
	if f == nil {
		return nil, fmt.Errorf("the archive has no %s", name)
	}
	if f.UncompressedSize64 > maxSmallEntry {
		return nil, fmt.Errorf("%s is %d bytes, too large for what it should hold", name, f.UncompressedSize64)
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(io.LimitReader(r, maxSmallEntry))
}

// Find returns the entry called name, or nil.
func Find(zr *zip.Reader, name string) *zip.File {
	for _, f := range zr.File {
		if f.Name == name {
			return f
		}
	}
	return nil
}

// WriteJSON adds name holding v, deflated.
func WriteJSON(zw *zip.Writer, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return WriteBytes(zw, name, data, 0o644)
}

// WriteBytes adds name holding data, deflated.
func WriteBytes(zw *zip.Writer, name string, data []byte, mode fs.FileMode) error {
	h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()}
	h.SetMode(mode)
	w, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// WriteFile adds the file at p as name, stored (not deflated), and returns
// the bytes written.
func WriteFile(zw *zip.Writer, name, p string) (int64, error) {
	f, err := os.Open(p)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return 0, err
	}
	h := &zip.FileHeader{Name: name, Method: zip.Store, Modified: fi.ModTime()}
	h.SetMode(fi.Mode().Perm())
	w, err := zw.CreateHeader(h)
	if err != nil {
		return 0, err
	}
	return io.Copy(w, f)
}

// WriteTree adds every regular file and symbolic link under dir, as prefix
// plus its slash-separated path below dir. A missing dir adds nothing.
func WriteTree(zw *zip.Writer, prefix, dir string) (int, error) {
	n := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == dir {
				return fs.SkipAll
			}
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil || rel == "." {
			return err
		}
		name := prefix + filepath.ToSlash(rel)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			h := &zip.FileHeader{Name: name, Method: zip.Store}
			h.SetMode(fs.ModeSymlink | 0o777)
			w, err := zw.CreateHeader(h)
			if err != nil {
				return err
			}
			_, err = io.WriteString(w, filepath.ToSlash(target))
			n++
			return err
		case d.Type().IsRegular():
			_, err := WriteFile(zw, name, p)
			n++
			return err
		}
		return nil
	})
	return n, err
}

// Target resolves an entry name below prefix to a path under dst, refusing
// one that would land outside it.
func Target(dst, prefix, name string) (string, error) {
	rel := strings.TrimPrefix(name, prefix)
	clean := path.Clean("/" + rel)
	if rel == "" || strings.Contains(rel, "\\") || clean == "/" || clean != "/"+rel {
		return "", fmt.Errorf("unsafe path in the archive: %q", name)
	}
	return filepath.Join(dst, filepath.FromSlash(clean[1:])), nil
}

// ExtractTree writes every entry under prefix below dst, through fsowner so
// a root-run server leaves the files to the store's owner. A symbolic link
// is recreated only when it points inside dst.
func ExtractTree(zr *zip.Reader, prefix, dst string) (int, error) {
	n := 0
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, prefix) || strings.HasSuffix(f.Name, "/") {
			continue
		}
		p, err := Target(dst, prefix, f.Name)
		if err != nil {
			return n, err
		}
		if err := fsowner.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return n, err
		}
		if err := extractOne(f, p, dst); err != nil {
			return n, fmt.Errorf("%s: %w", f.Name, err)
		}
		n++
	}
	return n, nil
}

func extractOne(f *zip.File, p, dst string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	if f.Mode()&fs.ModeSymlink != 0 {
		target, err := io.ReadAll(io.LimitReader(r, 4096))
		if err != nil {
			return err
		}
		t := filepath.FromSlash(string(target))
		abs := t
		if !filepath.IsAbs(t) {
			abs = filepath.Join(filepath.Dir(p), t)
		}
		if rel, err := filepath.Rel(dst, abs); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("a link out of the restored tree (%s)", string(target))
		}
		_ = os.Remove(p)
		return fsowner.Symlink(t, p)
	}
	perm := f.Mode().Perm()
	if perm == 0 {
		perm = 0o644
	}
	_ = os.Remove(p) // a running binary on Windows cannot be truncated, but can be replaced
	out, err := fsowner.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
