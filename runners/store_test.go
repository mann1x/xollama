package runners

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// fakeRunner writes a runner directory for this platform and returns it.
func fakeRunner(t *testing.T, name, version string, archs ...string) string {
	t.Helper()
	dir := t.TempDir()
	bin := []byte("#!/bin/sh\necho " + name + " " + version + "\n")
	sum := sha256.Sum256(bin)
	m := goodManifest()
	m.Name, m.Version, m.Architectures = name, version, archs
	m.Files = []File{{Platform: HostPlatform(), Path: "bin/" + name, SHA256: hex.EncodeToString(sum[:])}}
	data, _ := json.Marshal(m)
	write := func(p string, b []byte) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, p), b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(ManifestFile, data)
	write("bin/"+name, bin)
	write("LICENSE.md", []byte("licence"))
	return dir
}

func tarZst(t *testing.T, dir, prefix string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(dir, p)
		if rel == "." {
			return nil
		}
		info, _ := d.Info()
		h, _ := tar.FileInfoHeader(info, "")
		h.Name = prefix + filepath.ToSlash(rel)
		tw.WriteHeader(h)
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			tw.Write(b)
		}
		return nil
	})
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func TestInstallFromADirectoryAndList(t *testing.T) {
	s := NewStore(t.TempDir())
	if _, err := s.InstallDir(fakeRunner(t, "strata", "1.8.2"), InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InstallDir(fakeRunner(t, "strata", "1.10.0"), InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InstallDir(fakeRunner(t, "strata", "1.8.2"), InstallOptions{}); err == nil {
		t.Fatal("reinstalled without force")
	}
	vers, broken := s.Versions()
	if len(broken) != 0 || len(vers) != 2 || vers[0].Manifest.Version != "1.10.0" {
		t.Fatalf("versions %v broken %v", vers, broken)
	}
	a, err := s.Active("strata")
	if err != nil || a.Manifest.Version != "1.10.0" {
		t.Fatalf("active %v %v", a.Manifest.Version, err)
	}
	s.Update(func(r *Registry) error { r.Runners = map[string]Choice{"strata": {Active: "1.8.2"}}; return nil })
	if a, _ := s.Active("strata"); a.Manifest.Version != "1.8.2" {
		t.Fatalf("active after choice %s", a.Manifest.Version)
	}
	exe, err := a.Executable()
	if st, serr := os.Stat(exe); err != nil || serr != nil || st.Mode().Perm()&0o100 == 0 {
		t.Fatalf("executable %s: %v %v", exe, err, serr)
	}
}

func TestATamperedRunnerIsRefused(t *testing.T) {
	dir := fakeRunner(t, "strata", "1.8.2")
	os.WriteFile(filepath.Join(dir, "bin", "strata"), []byte("evil"), 0o755)
	if _, err := NewStore(t.TempDir()).InstallDir(dir, InstallOptions{}); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("err = %v", err)
	}
	dir = fakeRunner(t, "strata", "1.8.2")
	os.Remove(filepath.Join(dir, "LICENSE.md"))
	if _, err := NewStore(t.TempDir()).InstallDir(dir, InstallOptions{}); err == nil || !strings.Contains(err.Error(), "licence") {
		t.Fatalf("err = %v", err)
	}
}

// A manifest listing every platform names the same path for several of them
// (bin/<exe> on linux-amd64, linux-arm64 and darwin-arm64), each with its own
// sha256: only this platform's row is checked. Magnitude 0.3.31's archives
// were refused on linux-amd64 against the linux-arm64 row (2026-12-15).
func TestAnotherPlatformsRowAtTheSamePathIsNotChecked(t *testing.T) {
	other := "linux-arm64"
	if HostPlatform() == other {
		other = "linux-amd64"
	}
	addOther := func(dir string) {
		m, err := LoadManifest(dir)
		if err != nil {
			t.Fatal(err)
		}
		m.Files = append(m.Files, File{Platform: other, Path: m.Files[0].Path, SHA256: strings.Repeat("ab", 32)})
		data, _ := json.Marshal(m)
		if err := os.WriteFile(filepath.Join(dir, ManifestFile), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dir := fakeRunner(t, "strata", "1.8.5")
	addOther(dir)
	if _, err := NewStore(t.TempDir()).InstallDir(dir, InstallOptions{}); err != nil {
		t.Fatalf("install with another platform's row at the same path: %v", err)
	}
	dir = fakeRunner(t, "strata", "1.8.5")
	addOther(dir)
	os.WriteFile(filepath.Join(dir, "bin", "strata"), []byte("evil"), 0o755)
	if _, err := NewStore(t.TempDir()).InstallDir(dir, InstallOptions{}); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("a tampered host build: err = %v", err)
	}
}

func TestInstallFromArchives(t *testing.T) {
	s := NewStore(t.TempDir())
	src := fakeRunner(t, "strata", "1.8.2")
	p := filepath.Join(t.TempDir(), "r.tar.zst")
	os.WriteFile(p, tarZst(t, src, "runner-strata-1.8.2/"), 0o644)
	if _, err := s.InstallArchive(p, InstallOptions{}); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	src2 := fakeRunner(t, "zipped", "2.0")
	filepath.WalkDir(src2, func(path string, d os.DirEntry, err error) error {
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(src2, path)
		h := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate}
		h.SetMode(0o755)
		w, _ := zw.CreateHeader(h)
		b, _ := os.ReadFile(path)
		w.Write(b)
		return nil
	})
	zw.Close()
	zp := filepath.Join(t.TempDir(), "r.zip")
	os.WriteFile(zp, buf.Bytes(), 0o644)
	if _, err := s.InstallArchive(zp, InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if vers, _ := s.Versions(); len(vers) != 2 {
		t.Fatalf("versions %v", vers)
	}
}

func TestAnArchiveCannotWriteOutsideItsDirectory(t *testing.T) {
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "../escape", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
	tw.Write([]byte("x"))
	tw.Close()
	zw.Close()
	p := filepath.Join(t.TempDir(), "bad.tar.zst")
	os.WriteFile(p, buf.Bytes(), 0o644)
	if err := Unpack(p, t.TempDir()); err == nil {
		t.Fatal("unpacked ../escape")
	}

	buf.Reset()
	zw, _ = zstd.NewWriter(&buf)
	tw = tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "link", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink})
	tw.Close()
	zw.Close()
	os.WriteFile(p, buf.Bytes(), 0o644)
	if err := Unpack(p, t.TempDir()); err == nil {
		t.Fatal("unpacked a symlink")
	}
}

func TestClaimOrderBackendsAndRemove(t *testing.T) {
	s := NewStore(t.TempDir())
	s.InstallDir(fakeRunner(t, "alpha", "1.0", "minicpm5_moe"), InstallOptions{})
	s.InstallDir(fakeRunner(t, "beta", "1.0", "minicpm5_moe", "kolibri1"), InstallOptions{})

	if in, ok := s.Claimant("minicpm5_moe", []string{BackendCUDA}); !ok || in.Manifest.Name != "alpha" {
		t.Fatalf("claimant %v %v", in.Manifest.Name, ok)
	}
	s.Update(func(r *Registry) error { r.ClaimOrder = []string{"beta"}; return nil })
	if in, _ := s.Claimant("minicpm5_moe", []string{BackendCUDA}); in.Manifest.Name != "beta" {
		t.Fatalf("claim order ignored: %s", in.Manifest.Name)
	}
	s.Update(func(r *Registry) error {
		r.Runners = map[string]Choice{"beta": {Disabled: []string{BackendCUDA, BackendVulkan}}}
		return nil
	})
	if in, _ := s.Claimant("minicpm5_moe", []string{BackendCUDA}); in.Manifest.Name != "alpha" {
		t.Fatalf("disabled backend still claims: %s", in.Manifest.Name)
	}
	if _, ok := s.Claimant("kolibri1", []string{BackendCUDA}); ok {
		t.Fatal("a runner with every usable backend off claimed")
	}
	if _, ok := s.Claimant("qwen3", []string{BackendCUDA}); ok {
		t.Fatal("an unclaimed arch found a runner")
	}

	if _, err := s.Remove("opencoti", ""); err == nil {
		t.Fatal("removed a built-in")
	}
	if got, err := s.Remove("beta", ""); err != nil || !slices.Equal(got, []string{"1.0"}) {
		t.Fatalf("remove %v %v", got, err)
	}
	r, _ := s.LoadRegistry()
	if _, ok := r.Runners["beta"]; ok || slices.Contains(r.ClaimOrder, "beta") {
		t.Fatalf("registry kept beta: %+v", r)
	}
}

func TestResetStaysInTheStateDirectory(t *testing.T) {
	s := NewStore(t.TempDir())
	in, _ := s.InstallDir(fakeRunner(t, "strata", "1.0"), InstallOptions{})
	cache := filepath.Join(s.StateDir("strata"), "cache", "kernels")
	os.MkdirAll(cache, 0o755)
	os.WriteFile(filepath.Join(cache, "k.bin"), []byte("k"), 0o644)
	got, err := s.Reset(in)
	if err != nil || len(got) != 1 {
		t.Fatalf("reset %v %v", got, err)
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatal("cache survived")
	}
}

func TestInstallPublished(t *testing.T) {
	src := fakeRunner(t, "strata", "1.8.2", "kolibri1")
	archive := tarZst(t, src, "")
	asset := AssetName("strata", "1.8.2", HostPlatform())
	sum := sha256.Sum256(archive)
	mux := http.NewServeMux()
	// Two pages: the newest release is on the second, behind an xOllama one.
	var srvURL string
	mux.HandleFunc("/releases", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			fmt.Fprint(w, `[{"tag_name":"runner-strata-1.8.2"},{"tag_name":"runner-strata-1.7.0"},
				{"tag_name":"runner-strata-1.9.0-rc1","prerelease":true},
				{"tag_name":"runner-strata-2.0.0","draft":true}]`)
			return
		}
		w.Header().Set("Link", `<`+srvURL+`/releases?page=2>; rel="next", <`+srvURL+`/releases?page=2>; rel="last"`)
		fmt.Fprint(w, `[{"tag_name":"v0.40.21-xollama.4"}]`)
	})
	mux.HandleFunc("/dl/runner-strata-1.8.2/sha256sum.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), asset)
	})
	mux.HandleFunc("/dl/runner-strata-1.8.2/"+asset, func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL
	f := Feed{API: srv.URL + "/releases", Download: srv.URL + "/dl"}

	if v, err := f.Latest(context.Background(), "strata", false); err != nil || v != "1.8.2" {
		t.Fatalf("latest %q %v", v, err)
	}
	if v, _ := f.Latest(context.Background(), "strata", true); v != "1.9.0-rc1" {
		t.Fatalf("latest with prereleases %q", v)
	}
	s := NewStore(t.TempDir())
	// --prerelease reaches the choice of the newest (1.9.0-rc1 is published
	// with no archive here, so the fetch names it).
	if _, err := s.InstallPublished(context.Background(), f, "strata", "", InstallOptions{Prerelease: true}); err == nil || !strings.Contains(err.Error(), "1.9.0-rc1") {
		t.Fatalf("--prerelease: %v", err)
	}
	in, err := s.InstallPublished(context.Background(), f, "strata", "", InstallOptions{})
	if err != nil || in.Manifest.Version != "1.8.2" {
		t.Fatalf("install %v %v", in.Manifest.Version, err)
	}
	ents, _ := os.ReadDir(s.Root())
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".fetch") || strings.HasPrefix(e.Name(), ".unpack") {
			t.Fatalf("left %s behind", e.Name())
		}
	}

	mux.HandleFunc("/dl/runner-strata-1.7.0/sha256sum.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", strings.Repeat("0", 64), AssetName("strata", "1.7.0", HostPlatform()))
	})
	mux.HandleFunc("/dl/runner-strata-1.7.0/"+AssetName("strata", "1.7.0", HostPlatform()), func(w http.ResponseWriter, r *http.Request) {
		w.Write(archive)
	})
	if _, err := s.InstallPublished(context.Background(), f, "strata", "1.7.0", InstallOptions{}); err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("a bad sum installed: %v", err)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"1.10.0", "1.9.9", 1}, {"1.8.2", "1.8.2", 0}, {"1.9.0-rc1", "1.9.0", -1}, {"2", "1.99", 1}, {"1.8", "1.8.0", 0}} {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("Compare(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

// What runs is what was installed: a binary changed after install is refused
// at start, and a check that passed is not repeated for the same file.
func TestTheExecutableIsCheckedBeforeEveryStart(t *testing.T) {
	s := NewStore(t.TempDir())
	in, err := s.InstallDir(fakeRunner(t, "strata", "1.0"), InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	exe, err := in.VerifiedExecutable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho swapped\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := in.VerifiedExecutable(); err == nil || !strings.Contains(err.Error(), "changed since it was installed") {
		t.Fatalf("a swapped binary: %v", err)
	}
}

// A release that holds another runner is refused before anything installed
// is touched, --force or not.
func TestAMislabelledReleaseTouchesNothing(t *testing.T) {
	s := NewStore(t.TempDir())
	if _, err := s.InstallDir(fakeRunner(t, "strata", "1.0"), InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	archive := tarZst(t, fakeRunner(t, "strata", "1.0"), "")
	p := filepath.Join(t.TempDir(), "x.tar.zst")
	os.WriteFile(p, archive, 0o644)
	_, err := s.InstallArchive(p, InstallOptions{Force: true, want: &Manifest{Name: "other", Version: "2.0"}})
	if err == nil || !strings.Contains(err.Error(), "holds strata 1.0") {
		t.Fatalf("%v", err)
	}
	if _, err := s.Active("strata"); err != nil {
		t.Fatalf("the installed runner went: %v", err)
	}
	if _, err := s.InstallPublished(context.Background(), Feed{}, "strata", "../1", InstallOptions{}); err == nil || !strings.Contains(err.Error(), "not a version") {
		t.Fatalf("a bad version: %v", err)
	}
}

// The paths every request takes read memory: a change on disk that is not the
// store's own is seen after Refresh, one of the store's writes at once.
func TestTheStoreAnswersFromMemoryUntilItWrites(t *testing.T) {
	s := NewStore(t.TempDir())
	if !s.Empty() {
		t.Fatal("a new store is not empty")
	}
	if _, err := s.InstallDir(fakeRunner(t, "strata", "1.0"), InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if s.Empty() {
		t.Fatal("an install was not seen")
	}
	// By hand: removed behind the store's back.
	os.RemoveAll(filepath.Join(s.Root(), "strata"))
	if _, err := s.Active("strata"); err != nil {
		t.Fatalf("the snapshot was re-read without a write: %v", err)
	}
	s.Refresh()
	if !s.Empty() {
		t.Fatal("Refresh did not re-read the directory")
	}
}
