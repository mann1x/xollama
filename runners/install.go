package runners

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"

	"github.com/ollama/ollama/internal/fsowner"
)

// maxArchiveBytes bounds what one archive may unpack to: a runner is an
// executable, its licence and a few libraries, never a model.
const maxArchiveBytes = 8 << 30

// Installed is one runner version on disk.
type Installed struct {
	Manifest Manifest
	Dir      string
}

// Executable is the path of the runner's binary for this platform.
func (i Installed) Executable() (string, error) {
	f, ok := i.Manifest.FileFor(HostPlatform())
	if !ok {
		return "", fmt.Errorf("runner %s %s has no build for %s", i.Manifest.Name, i.Manifest.Version, HostPlatform())
	}
	return filepath.Join(i.Dir, filepath.FromSlash(f.Path)), nil
}

// execStamp is what a verified executable looked like when it was hashed.
type execStamp struct {
	size  int64
	mtime int64
	sha   string
}

var (
	verifiedMu   sync.Mutex
	verifiedExec = map[string]execStamp{}
)

// VerifiedExecutable is Executable, checked against the manifest's sha256
// before every start: what runs is what was installed. A file whose size and
// modification time match the last check is not hashed again.
func (i Installed) VerifiedExecutable() (string, error) {
	path, err := i.Executable()
	if err != nil {
		return "", err
	}
	f, _ := i.Manifest.FileFor(HostPlatform())
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("runner %s %s: %w", i.Manifest.Name, i.Manifest.Version, err)
	}
	stamp := execStamp{size: st.Size(), mtime: st.ModTime().UnixNano(), sha: f.SHA256}
	verifiedMu.Lock()
	seen := verifiedExec[path] == stamp
	verifiedMu.Unlock()
	if seen {
		return path, nil
	}
	got, err := fileSHA256(path)
	if err != nil {
		return "", fmt.Errorf("runner %s %s: %w", i.Manifest.Name, i.Manifest.Version, err)
	}
	if got != f.SHA256 {
		return "", fmt.Errorf("runner %s %s: %s has sha256 %s, its manifest says %s; it changed since it was installed (xollama runners add %s --force reinstalls it)",
			i.Manifest.Name, i.Manifest.Version, path, got, f.SHA256, i.Manifest.Name)
	}
	verifiedMu.Lock()
	verifiedExec[path] = stamp
	verifiedMu.Unlock()
	return path, nil
}

// VerifyDir checks a runner directory against its manifest: the manifest
// itself, this platform's executable and its sha256, and the licence text.
// Builds for other platforms may be absent (a per-platform archive carries
// one), but one that is present must match its sha256 too.
func VerifyDir(dir string) (Manifest, error) {
	m, err := LoadManifest(dir)
	if err != nil {
		return Manifest{}, err
	}
	if _, ok := m.FileFor(HostPlatform()); !ok {
		return Manifest{}, fmt.Errorf("runner %s %s has no build for %s (it has %s)", m.Name, m.Version, HostPlatform(), platformList(m))
	}
	for _, f := range m.Files {
		// Only this platform's files are checked: another platform's build
		// may sit at the same path (bin/<exe> on linux-amd64, linux-arm64 and
		// darwin-arm64) with its own sha256, and it is never run here.
		if f.Platform != HostPlatform() {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(f.Path))
		got, err := fileSHA256(p)
		if err != nil {
			return Manifest{}, fmt.Errorf("%s: %w", f.Path, err)
		}
		if got != f.SHA256 {
			return Manifest{}, fmt.Errorf("%s: sha256 %s, the manifest says %s", f.Path, got, f.SHA256)
		}
	}
	if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(m.License.File))); err != nil || st.Size() == 0 {
		return Manifest{}, fmt.Errorf("the licence %s is missing or empty: a runner ships its licence", m.License.File)
	}
	return m, nil
}

func platformList(m Manifest) string {
	var p []string
	for _, f := range m.Files {
		p = append(p, f.Platform)
	}
	return strings.Join(p, ", ")
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// InstallDir verifies a runner directory and copies it into the store as
// <root>/<name>/<version>. An installed version is replaced only with force.
// InstallOptions are how an install may proceed.
type InstallOptions struct {
	// Force replaces an installed copy of the same version.
	Force bool
	// Prerelease lets a published install pick a pre-release as the newest.
	Prerelease bool
	// Busy, when set, reports whether a runner serves loaded models: a
	// version is never replaced under them.
	Busy func(name string) bool

	want *Manifest // the name and version a release must hold
}

// ErrBusy is an install that would replace a runner serving loaded models.
var ErrBusy = errors.New("serves loaded models")

func (s *Store) InstallDir(src string, o InstallOptions) (Installed, error) {
	m, err := VerifyDir(src)
	if err != nil {
		return Installed{}, err
	}
	// Before anything on disk changes: a release must hold what it is named.
	if o.want != nil && (m.Name != o.want.Name || m.Version != o.want.Version) {
		return Installed{}, fmt.Errorf("release %s holds %s %s", Tag(o.want.Name, o.want.Version), m.Name, m.Version)
	}
	dst := s.versionDir(m.Name, m.Version)
	if _, err := os.Stat(dst); err == nil {
		if !o.Force {
			return Installed{}, fmt.Errorf("runner %s %s is already installed (replace it with --force)", m.Name, m.Version)
		}
		if o.Busy != nil && o.Busy(m.Name) {
			return Installed{}, fmt.Errorf("runner %s %s %w: stop them before replacing it", m.Name, m.Version, ErrBusy)
		}
	}
	if err := fsowner.MkdirAll(s.root, 0o755); err != nil {
		return Installed{}, err
	}
	tmp, err := os.MkdirTemp(s.root, ".install-")
	if err != nil {
		return Installed{}, err
	}
	defer os.RemoveAll(tmp)
	if err := copyTree(src, tmp); err != nil {
		return Installed{}, err
	}
	// Check the copy, not only the source: the bytes that run are these.
	if _, err := VerifyDir(tmp); err != nil {
		return Installed{}, fmt.Errorf("the copied runner fails its check: %w", err)
	}
	if exe, err := (Installed{Manifest: m, Dir: tmp}).Executable(); err == nil {
		_ = os.Chmod(exe, 0o755)
	}
	// MkdirTemp made it 0700; it becomes the version's directory.
	_ = os.Chmod(tmp, 0o755)
	if err := fsowner.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return Installed{}, err
	}
	defer s.Refresh() // dst may be gone even if the rename below fails
	if err := os.RemoveAll(dst); err != nil {
		return Installed{}, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return Installed{}, err
	}
	s.Refresh()
	adoptTree(dst)
	return Installed{Manifest: m, Dir: dst}, nil
}

// InstallArchive unpacks a .tar.zst, .tar.gz, .tgz or .zip and installs the
// runner it holds: runner.json at the archive's root, or inside its single
// top-level directory.
func (s *Store) InstallArchive(path string, o InstallOptions) (Installed, error) {
	if err := fsowner.MkdirAll(s.root, 0o755); err != nil {
		return Installed{}, err
	}
	tmp, err := os.MkdirTemp(s.root, ".unpack-")
	if err != nil {
		return Installed{}, err
	}
	defer os.RemoveAll(tmp)
	if err := Unpack(path, tmp); err != nil {
		return Installed{}, err
	}
	dir, err := manifestRoot(tmp)
	if err != nil {
		return Installed{}, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return s.InstallDir(dir, o)
}

func manifestRoot(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, ManifestFile)); err == nil {
		return dir, nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(ents) == 1 && ents[0].IsDir() {
		sub := filepath.Join(dir, ents[0].Name())
		if _, err := os.Stat(filepath.Join(sub, ManifestFile)); err == nil {
			return sub, nil
		}
	}
	return "", fmt.Errorf("no %s at the archive's root or in its one top-level directory", ManifestFile)
}

// Unpack extracts an archive into dst, refusing entries that leave it, links,
// devices, and more than maxArchiveBytes in all.
func Unpack(path, dst string) error {
	name := strings.ToLower(path)
	switch {
	case strings.HasSuffix(name, ".zip"):
		return unzip(path, dst)
	case strings.HasSuffix(name, ".tar.zst"), strings.HasSuffix(name, ".tzst"):
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		zr, err := zstd.NewReader(f)
		if err != nil {
			return err
		}
		defer zr.Close()
		return untar(zr, dst)
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		gr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gr.Close()
		return untar(gr, dst)
	case strings.HasSuffix(name, ".tar"):
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return untar(f, dst)
	}
	return fmt.Errorf("%s: not a .tar.zst, .tar.gz, .tgz, .tar or .zip", filepath.Base(path))
}

// entryPath is dst joined with an archive entry's name, refused when it would
// land outside dst.
func entryPath(dst, name string) (string, error) {
	if err := relPath(name); err != nil {
		return "", fmt.Errorf("archive entry %w", err)
	}
	p := filepath.Join(dst, filepath.FromSlash(name))
	if rel, err := filepath.Rel(dst, p); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("archive entry %q leaves the runner directory", name)
	}
	return p, nil
}

func untar(r io.Reader, dst string) error {
	tr := tar.NewReader(r)
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(h.Name, "./")
		if name == "" || name == "." {
			continue
		}
		p, err := entryPath(dst, name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			total += h.Size
			if total > maxArchiveBytes {
				return fmt.Errorf("the archive unpacks to more than %d GiB", maxArchiveBytes>>30)
			}
			if err := writeEntry(p, tr, h.FileInfo().Mode().Perm()); err != nil {
				return err
			}
		default:
			return fmt.Errorf("archive entry %q is a link or a device: a runner archive holds files and directories only", h.Name)
		}
	}
}

func unzip(path, dst string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	var total uint64
	for _, f := range zr.File {
		p, err := entryPath(dst, f.Name)
		if err != nil {
			return err
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		case !mode.IsRegular():
			return fmt.Errorf("archive entry %q is a link or a device: a runner archive holds files and directories only", f.Name)
		}
		total += f.UncompressedSize64
		if total > maxArchiveBytes {
			return fmt.Errorf("the archive unpacks to more than %d GiB", maxArchiveBytes>>30)
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeEntry(p, rc, mode.Perm())
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func writeEntry(p string, r io.Reader, perm fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if perm == 0 {
		perm = 0o644
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm|0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(r, maxArchiveBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// adoptTree hands every file of an installed runner to the owner of the store
// (a root-run server must not leave files the service cannot replace).
func adoptTree(dir string) {
	_ = filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err == nil {
			fsowner.Adopted(p)
		}
		return nil
	})
}

// copyTree copies regular files and directories; links are refused, as in an
// archive.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil || rel == "." {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case info.IsDir():
			return os.MkdirAll(target, 0o755)
		case info.Mode().IsRegular():
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			defer f.Close()
			return writeEntry(target, f, info.Mode().Perm())
		}
		return fmt.Errorf("%s is a link or a device: a runner directory holds files and directories only", rel)
	})
}
