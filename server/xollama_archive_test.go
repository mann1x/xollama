package server

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/cmd/tweak"
	"github.com/ollama/ollama/internal/xarchive"
	"github.com/ollama/ollama/manifest"
	"github.com/ollama/ollama/types/model"
)

// archiveServer serves the archive routes and the blob routes, as
// GenerateRoutes does, on loopback, and points the CLI at it.
func archiveServer(t *testing.T) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s := &Server{}
	r := gin.New()
	r.POST("/api/blobs/:digest", s.CreateBlobHandler)
	r.HEAD("/api/blobs/:digest", s.HeadBlobHandler)
	r.POST(api.XollamaArchiveModelExportPath, s.ArchiveModelExportHandler)
	r.POST(api.XollamaArchiveModelImportPath, s.ArchiveModelImportHandler)
	r.POST(api.XollamaArchiveSystemExportPath, s.ArchiveSystemExportHandler)
	r.POST(api.XollamaArchiveSystemImportPath, s.ArchiveSystemImportHandler)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	t.Setenv("XOLLAMA_HOST", ts.URL)
	return s
}

// runArchive runs `xollama archive args...` with stdin.
func runArchive(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := tweak.ArchiveCommand(tweak.Options{})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	err := cmd.Execute()
	return out.String(), err
}

// A model pulled before upstream v0.40 has its manifest as a file under
// manifests/ and no blob of the manifest itself: the export asked for that
// blob and refused the model (v0.40.24-xollama.1 dry run, qwen2.5:1.5b of a
// gate store). The manifest goes as manifest.json; the import writes its blob.
func TestAModelFromBeforeTheV2StoreGoesThroughAnArchive(t *testing.T) {
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	s := archiveServer(t)
	_, digest := createBinFile(t, nil, nil)
	if w := createRequest(t, s.CreateHandler, api.CreateRequest{Name: "old", Files: map[string]string{"test.gguf": digest}, Template: "{{ .Prompt }}", Stream: &stream}); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	name := model.ParseName("old")
	data, err := manifest.ReadManifestData(name)
	if err != nil {
		t.Fatal(err)
	}
	// The store as v0.39 left it: the legacy file only.
	legacy, err := manifest.LegacyPathForName(name)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := manifest.V2PathForName(name)
	if err != nil {
		t.Fatal(err)
	}
	self, err := manifest.BlobsPath(fmt.Sprintf("sha256:%x", sha256.Sum256(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{v2, self} {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := manifest.ReadManifestData(name); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("the legacy manifest does not read back: %v", err)
	}

	zipPath := filepath.Join(t.TempDir(), "old.zip")
	if out, err := runArchive(t, "", "export", "model", "old", zipPath); err != nil {
		t.Fatal(err, out)
	}
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	if out, err := runArchive(t, "", "import", "model", zipPath, "new:v1"); err != nil {
		t.Fatal(err, out)
	}
	if got, err := manifest.ReadManifestData(model.ParseName("new:v1")); err != nil || !bytes.Equal(got, data) {
		t.Errorf("the imported manifest differs: %v", err)
	}
}

func TestAModelGoesThroughAnArchiveAndBackUnderAnotherName(t *testing.T) {
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	s := archiveServer(t)
	_, digest := createBinFile(t, nil, nil)
	if w := createRequest(t, s.CreateHandler, api.CreateRequest{Name: "src", Files: map[string]string{"test.gguf": digest}, Template: "{{ .Prompt }}", Stream: &stream}); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	src, err := manifest.ReadManifestData(model.ParseName("src"))
	if err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(t.TempDir(), "src.zip")
	if out, err := runArchive(t, "", "export", "model", "src", zipPath); err != nil {
		t.Fatal(err, out)
	}
	if _, err := runArchive(t, "", "export", "model", "src", zipPath); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("a second export over the file: want a refusal naming --force, got %v", err)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	meta, err := xarchive.ReadMeta(&zr.Reader)
	zr.Close()
	if err != nil || meta.Kind != xarchive.KindModel || meta.Model != "src:latest" || len(meta.Blobs) < 3 {
		t.Fatalf("meta %+v, %v", meta, err)
	}

	// Into a fresh store: every blob crosses, and the manifest is the same bytes.
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	if out, err := runArchive(t, "", "import", "model", zipPath, "copy:v1"); err != nil {
		t.Fatal(err, out)
	}
	got, err := manifest.ReadManifestData(model.ParseName("copy:v1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, src) {
		t.Errorf("the imported manifest differs:\n%s\n%s", got, src)
	}
	for _, b := range meta.Blobs {
		if p, _ := manifest.BlobsPath(b.Digest); func() bool { _, err := os.Stat(p); return err != nil }() {
			t.Errorf("blob %s not in the new store", b.Digest)
		}
	}
	if _, err := runArchive(t, "", "import", "model", zipPath, "copy:v1"); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("importing over an existing name: want a refusal naming --force, got %v", err)
	}
	if out, err := runArchive(t, "", "import", "model", zipPath, "copy:v1", "--force"); err != nil || !strings.Contains(out, "replaced") {
		t.Errorf("--force: %v %s", err, out)
	}
	// Under the name it was exported with.
	if _, err := runArchive(t, "", "import", "model", zipPath); err != nil {
		t.Fatal(err)
	}
	if _, err := manifest.ReadManifestData(model.ParseName("src")); err != nil {
		t.Errorf("no name given: want the archive's own: %v", err)
	}
}

func TestAModelImportNeedsEveryBlob(t *testing.T) {
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	s := &Server{}
	gin.SetMode(gin.TestMode)
	m := []byte(`{"schemaVersion":2,"mediaType":"application/vnd.docker.distribution.manifest.v2+json","config":{"mediaType":"application/vnd.docker.container.image.v1+json","digest":"sha256:` + strings.Repeat("a", 64) + `","size":2},"layers":[]}`)
	m = bytes.Replace(m, []byte(`"layers":[]`), []byte(`"layers":[{"mediaType":"application/vnd.ollama.image.model","digest":"sha256:`+strings.Repeat("b", 64)+`","size":3}]`), 1)
	w := createRequest(t, s.ArchiveModelImportHandler, api.ArchiveModelImportRequest{Model: "broken", Manifest: m})
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "missing") {
		t.Errorf("want a refusal naming the missing blob, got %d %s", w.Code, w.Body.String())
	}
	if _, err := manifest.ReadManifestData(model.ParseName("broken")); err == nil {
		t.Error("a manifest with missing blobs was stored")
	}
}

// systemHome lays out a server's ~/.ollama and runners.
func systemHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XOLLAMA_RUNNERS", "")
	dir := filepath.Join(home, ".ollama")
	for rel, data := range map[string]string{
		"xollama-settings.json":            `{"envs":{"OLLAMA_KEEP_ALIVE":"10m"}}` + "\n",
		"id_ed25519":                       "PRIVATE",
		"id_ed25519.pub":                   "PUBLIC",
		"xollama-cloud/0a1b/id_ed25519":    "CLOUD",
		"runners/demo/1.0/runner.json":     `{"name":"demo"}`,
		"runners/demo/1.0/bin/demo-engine": "ELF",
	} {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestTheSystemGoesThroughAnArchiveSealedAndBack(t *testing.T) {
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	archiveServer(t)
	systemHome(t)
	zipPath := filepath.Join(t.TempDir(), "sys.zip")
	if out, err := runArchive(t, "s3cret\n", "export", "system", zipPath, "--password-stdin"); err != nil || !strings.Contains(out, "sealed") {
		t.Fatal(err, out)
	}
	if fi, _ := os.Stat(zipPath); fi.Mode().Perm() != 0o600 {
		t.Errorf("a system archive is %v, want 0600", fi.Mode().Perm())
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, xarchive.SecretsPrefix) {
			t.Errorf("a sealed archive has a plain secret %s", f.Name)
		}
		if r, _ := f.Open(); r != nil {
			var b bytes.Buffer
			b.ReadFrom(r)
			r.Close()
			if bytes.Contains(b.Bytes(), []byte("PRIVATE")) || bytes.Contains(b.Bytes(), []byte("CLOUD")) {
				t.Errorf("%s carries a secret in the clear", f.Name)
			}
		}
	}
	zr.Close()

	// A new machine.
	dir := filepath.Join(t.TempDir(), ".ollama")
	t.Setenv("HOME", filepath.Dir(dir))
	t.Setenv("USERPROFILE", filepath.Dir(dir))
	if _, err := runArchive(t, "wrong\n", "import", "system", zipPath, "--password-stdin"); err == nil || !strings.Contains(err.Error(), "wrong password") {
		t.Errorf("a wrong password: want it named, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "xollama-settings.json")); err == nil {
		t.Error("a refused import wrote the settings")
	}
	out, err := runArchive(t, "s3cret\n", "import", "system", zipPath, "--password-stdin")
	if err != nil {
		t.Fatal(err, out)
	}
	for rel, want := range map[string]string{
		"id_ed25519":                       "PRIVATE",
		"id_ed25519.pub":                   "PUBLIC",
		"xollama-cloud/0a1b/id_ed25519":    "CLOUD",
		"runners/demo/1.0/bin/demo-engine": "ELF",
	} {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || string(got) != want {
			t.Errorf("%s: %q %v", rel, got, err)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "xollama-settings.json")); !strings.Contains(string(got), "OLLAMA_KEEP_ALIVE") {
		t.Errorf("settings not restored: %s", got)
	}
	if fi, err := os.Stat(filepath.Join(dir, "id_ed25519")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the private key: %v %v, want 0600", fi.Mode().Perm(), err)
	}
	if !strings.Contains(out, "Restart the server") {
		t.Errorf("restored secrets need a restart: %s", out)
	}
}

func TestAnUnsealedSystemArchiveHoldsItsSecretsAsFiles(t *testing.T) {
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	archiveServer(t)
	systemHome(t)
	zipPath := filepath.Join(t.TempDir(), "sys.zip")
	out, err := runArchive(t, "\n", "export", "system", zipPath, "--password-stdin")
	if err != nil || !strings.Contains(out, "NOT encrypted") {
		t.Fatal(err, out)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if xarchive.Find(&zr.Reader, xarchive.SecretsPrefix+"id_ed25519") == nil || xarchive.Find(&zr.Reader, xarchive.SealedEntry) != nil {
		t.Error("blank password: want the secrets as plain files, not sealed")
	}
}

func TestASystemArchiveRestoresOnlyKnownSecrets(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	xarchive.WriteJSON(zw, xarchive.MetaEntry, xarchive.Meta{Format: xarchive.Format, Kind: xarchive.KindSystem})
	xarchive.WriteBytes(zw, xarchive.SecretsPrefix+"config.json", []byte("x"), 0o600)
	xarchive.WriteBytes(zw, xarchive.SecretsPrefix+"../evil", []byte("x"), 0o600)
	zw.Close()
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	resp, _, err := restoreSystemArchive(zr, filepath.Join(dir, ".ollama"), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Secrets) != 0 || len(resp.Skipped) != 2 {
		t.Errorf("want both refused: %+v", resp)
	}
	if _, err := os.Stat(filepath.Join(dir, ".ollama", "config.json")); err == nil {
		t.Error("an unknown secret was written")
	}
}

func TestTheSystemArchiveIsLoopbackOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{}
	for _, h := range []gin.HandlerFunc{s.ArchiveSystemExportHandler, s.ArchiveSystemImportHandler} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}"))
		c.Request.RemoteAddr = "192.0.2.7:4000"
		h(c)
		if w.Code != http.StatusForbidden {
			t.Errorf("a remote peer: %d, want 403", w.Code)
		}
		w = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}"))
		c.Request.RemoteAddr = "127.0.0.1:4000"
		c.Request.Header.Set("X-Forwarded-For", "192.0.2.7")
		h(c)
		if w.Code != http.StatusForbidden {
			t.Errorf("through a proxy: %d, want 403", w.Code)
		}
	}
}
