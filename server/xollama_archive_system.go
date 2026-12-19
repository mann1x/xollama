package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/internal/fsowner"
	"github.com/ollama/ollama/internal/xarchive"
	"github.com/ollama/ollama/types/xollama"
	"github.com/ollama/ollama/version"
)

// `xollama archive` for the server's system state (docs/xollama/archive.mdx):
// its settings file, the OLLAMA_* / XOLLAMA_* environment it runs with, its
// secrets and its installed runners. Only from its own machine, never through
// a proxy, as the settings are: the archive holds the host's keys.

// archiveSecretFiles are the secrets a system archive carries, by their path
// under ~/.ollama: the ollama.com identity, the local API key's hash, and
// every cloud account's key (xollama-cloud/<id>/). Nothing else under
// ~/.ollama is restored from an archive's secrets.
var archiveSecretFiles = []string{"id_ed25519", "id_ed25519.pub", envconfig.ServerKeyFile}

const archiveCloudDir = "xollama-cloud"

// archiveSecretAllowed reports whether rel (slash-separated, under
// ~/.ollama) is a secret an import may write.
func archiveSecretAllowed(rel string) bool {
	return slices.Contains(archiveSecretFiles, rel) || strings.HasPrefix(rel, archiveCloudDir+"/")
}

// archiveEnvSecret is a variable whose value never goes into the archive's
// environment.json: the API key itself (its hash is a secret file).
func archiveEnvSecret(name string) bool { return name == "XOLLAMA_API_KEY" }

// ollamaDir is the server's ~/.ollama.
func ollamaDir() (string, error) {
	p, err := envconfig.SettingsPath()
	if err != nil {
		return "", err
	}
	return filepath.Dir(p), nil
}

// archiveEnvironment is the server's own OLLAMA_* and XOLLAMA_* variables,
// as its process has them (not the settings file's overrides).
func archiveEnvironment() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || archiveEnvSecret(k) || (!strings.HasPrefix(k, "OLLAMA_") && !strings.HasPrefix(k, "XOLLAMA_")) {
			continue
		}
		env[k] = v
	}
	return env
}

// archiveSecrets collects the secret files present, by slash path.
func archiveSecrets(dir string) (map[string]string, error) {
	out := map[string]string{}
	for _, rel := range archiveSecretFiles {
		p := filepath.Join(dir, rel)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			out[rel] = p
		}
	}
	cloud := filepath.Join(dir, archiveCloudDir)
	err := filepath.WalkDir(cloud, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == cloud {
				return fs.SkipAll
			}
			return err
		}
		if d.Type().IsRegular() {
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			out[filepath.ToSlash(rel)] = p
		}
		return nil
	})
	return out, err
}

// ArchiveSystemExportHandler streams the server's system archive.
func (s *Server) ArchiveSystemExportHandler(c *gin.Context) {
	if !loopbackPeer(c) || proxied(c.Request) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "the server's system archive is made only from its own machine, not through a proxy"})
		return
	}
	var req api.ArchiveSystemExportRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	dir, err := ollamaDir()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	secrets, err := archiveSecrets(dir)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	names := make([]string, 0, len(secrets))
	for rel := range secrets {
		names = append(names, rel)
	}
	sort.Strings(names)

	// The sealed secrets are an inner zip, sealed whole: kilobytes.
	var sealed []byte
	if req.Password != "" {
		var buf bytes.Buffer
		inner := zip.NewWriter(&buf)
		for _, rel := range names {
			if _, err := xarchive.WriteFile(inner, rel, secrets[rel]); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
		if err := inner.Close(); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if sealed, err = xarchive.Seal(buf.Bytes(), req.Password); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	runnersDir := envconfig.RunnersDir()
	_, runnersErr := os.Stat(runnersDir)
	meta := xarchive.Meta{
		Format: xarchive.Format, Kind: xarchive.KindSystem, Created: time.Now().UTC(),
		Xollama: version.Version, OS: runtime.GOOS, Arch: runtime.GOARCH,
		Sealed: sealed != nil, Secrets: names, Runners: runnersErr == nil,
	}
	settingsPath, _ := envconfig.SettingsPath()

	c.Header("Content-Type", "application/zip")
	c.Status(http.StatusOK)
	zw := zip.NewWriter(c.Writer)
	var nRunners int
	err = func() error {
		if err := xarchive.WriteJSON(zw, xarchive.MetaEntry, meta); err != nil {
			return err
		}
		if data, err := os.ReadFile(settingsPath); err == nil {
			if err := xarchive.WriteBytes(zw, xarchive.SettingsEntry, data, 0o600); err != nil {
				return err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := xarchive.WriteJSON(zw, xarchive.EnvironmentEntry, archiveEnvironment()); err != nil {
			return err
		}
		if sealed != nil {
			if err := xarchive.WriteBytes(zw, xarchive.SealedEntry, sealed, 0o600); err != nil {
				return err
			}
		} else {
			for _, rel := range names {
				if _, err := xarchive.WriteFile(zw, xarchive.SecretsPrefix+rel, secrets[rel]); err != nil {
					return err
				}
			}
		}
		n, err := xarchive.WriteTree(zw, xarchive.RunnersPrefix, runnersDir)
		nRunners = n
		if err != nil {
			return err
		}
		return zw.Close()
	}()
	if err != nil {
		slog.Error("archive: system export broke off", "error", err)
		return
	}
	slog.Info("archive: system exported", "secrets", len(names), "sealed", meta.Sealed, "runner_files", nRunners)
}

// ArchiveSystemImportHandler restores a system archive sent as the body.
func (s *Server) ArchiveSystemImportHandler(c *gin.Context) {
	if !loopbackPeer(c) || proxied(c.Request) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "a system archive is restored only from the server's own machine, not through a proxy"})
		return
	}
	dir, err := ollamaDir()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := fsowner.MkdirAll(dir, 0o755); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// The zip is read at random, so it lands on disk first: beside the
	// settings, not in a tmpfs /tmp (the runners can be large).
	tmp, err := fsowner.CreateTemp(dir, ".xollama-archive-*.zip")
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	size, err := io.Copy(tmp, c.Request.Body)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "reading the archive: " + err.Error()})
		return
	}
	zr, err := zip.NewReader(tmp, size)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "not a zip archive: " + err.Error()})
		return
	}
	resp, status, err := restoreSystemArchive(zr, dir, c.GetHeader(api.ArchivePasswordHeader), c.Query("apply_env") != "")
	if err != nil {
		c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// restoreSystemArchive checks everything before it writes anything: a wrong
// password or a settings file the server refuses changes nothing.
func restoreSystemArchive(zr *zip.Reader, dir, password string, applyEnv bool) (api.ArchiveSystemImportResponse, int, error) {
	var resp api.ArchiveSystemImportResponse
	meta, err := xarchive.ReadMeta(zr)
	if err != nil {
		return resp, http.StatusBadRequest, err
	}
	if err := meta.Check(xarchive.KindSystem); err != nil {
		return resp, http.StatusBadRequest, err
	}

	// The secrets, as rel path -> content.
	secrets := map[string][]byte{}
	var src *zip.Reader
	prefix := xarchive.SecretsPrefix
	if meta.Sealed {
		if password == "" {
			return resp, http.StatusBadRequest, errors.New("the archive's secrets are sealed: give their password")
		}
		data, err := xarchive.ReadEntry(zr, xarchive.SealedEntry)
		if err != nil {
			return resp, http.StatusBadRequest, err
		}
		plain, err := xarchive.Unseal(data, password)
		if err != nil {
			return resp, http.StatusBadRequest, err
		}
		if src, err = zip.NewReader(bytes.NewReader(plain), int64(len(plain))); err != nil {
			return resp, http.StatusBadRequest, fmt.Errorf("the unsealed secrets: %w", err)
		}
		prefix = ""
	} else {
		src = zr
	}
	for _, f := range src.File {
		if !strings.HasPrefix(f.Name, prefix) || strings.HasSuffix(f.Name, "/") {
			continue
		}
		rel := strings.TrimPrefix(f.Name, prefix)
		if _, err := xarchive.Target(dir, "", rel); err != nil || !archiveSecretAllowed(rel) {
			resp.Skipped = append(resp.Skipped, fmt.Sprintf("secret %q: not a file a system archive restores", rel))
			continue
		}
		data, err := xarchive.ReadEntry(src, f.Name)
		if err != nil {
			return resp, http.StatusBadRequest, err
		}
		secrets[rel] = data
	}

	// The settings, checked as the settings route checks them.
	var st envconfig.Settings
	hasSettings := xarchive.Find(zr, xarchive.SettingsEntry) != nil
	if hasSettings {
		data, err := xarchive.ReadEntry(zr, xarchive.SettingsEntry)
		if err != nil {
			return resp, http.StatusBadRequest, err
		}
		if err := json.Unmarshal(data, &st); err != nil {
			return resp, http.StatusBadRequest, fmt.Errorf("the archive's settings: %w", err)
		}
	}
	if applyEnv {
		if data, err := xarchive.ReadEntry(zr, xarchive.EnvironmentEntry); err == nil {
			var env map[string]string
			if err := json.Unmarshal(data, &env); err != nil {
				return resp, http.StatusBadRequest, fmt.Errorf("the archive's environment: %w", err)
			}
			for name, v := range env {
				if _, set := st.Envs[name]; set {
					continue // the settings file's override wins, as it did there
				}
				if err := envconfig.CheckOverride(name); err != nil {
					resp.Skipped = append(resp.Skipped, fmt.Sprintf("environment %s: %v", name, err))
					continue
				}
				if st.Envs == nil {
					st.Envs = map[string]string{}
				}
				st.Envs[name] = v
				resp.AppliedEnv = append(resp.AppliedEnv, name)
				hasSettings = true
			}
			sort.Strings(resp.AppliedEnv)
		}
	}
	if hasSettings {
		if err := checkArchiveSettings(st); err != nil {
			return resp, http.StatusBadRequest, fmt.Errorf("the archive's settings: %w", err)
		}
	}

	// Runners only where they were built for.
	restoreRunners := meta.Runners
	if restoreRunners && (meta.OS != runtime.GOOS || meta.Arch != runtime.GOARCH) {
		restoreRunners = false
		resp.Skipped = append(resp.Skipped, fmt.Sprintf("runners: the archive's are for %s/%s, this server is %s/%s; add them here with xollama runners add", meta.OS, meta.Arch, runtime.GOOS, runtime.GOARCH))
	}

	// Everything checks out: write.
	stamp := time.Now().Format("20060102-150405")
	if hasSettings {
		p, _ := envconfig.SettingsPath()
		if old, err := os.ReadFile(p); err == nil {
			resp.Backup = p + ".bak-" + stamp
			if err := fsowner.WriteFile(resp.Backup, old, 0o600); err != nil {
				return resp, http.StatusInternalServerError, err
			}
		}
		settingsWrite.Lock()
		err := writeSettings(st)
		settingsWrite.Unlock()
		if err != nil {
			return resp, http.StatusInternalServerError, err
		}
		envconfig.ReloadSettings()
		resp.Settings = p
		for name := range st.Envs {
			if envconfig.NeedsRestart(name) {
				resp.Restart = true
			}
		}
	}
	names := make([]string, 0, len(secrets))
	for rel := range secrets {
		names = append(names, rel)
	}
	sort.Strings(names)
	for _, rel := range names {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if old, err := os.ReadFile(p); err == nil {
			if bytes.Equal(old, secrets[rel]) {
				continue
			}
			if err := fsowner.WriteFile(p+".bak-"+stamp, old, 0o600); err != nil {
				return resp, http.StatusInternalServerError, err
			}
		}
		perm := os.FileMode(0o600)
		if strings.HasSuffix(rel, ".pub") {
			perm = 0o644
		}
		if err := fsowner.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return resp, http.StatusInternalServerError, err
		}
		if err := fsowner.WriteFile(p, secrets[rel], perm); err != nil {
			return resp, http.StatusInternalServerError, err
		}
		_ = os.Chmod(p, perm)
		resp.Secrets = append(resp.Secrets, rel)
		resp.Restart = true
	}
	if restoreRunners {
		n, err := xarchive.ExtractTree(zr, xarchive.RunnersPrefix, envconfig.RunnersDir())
		if err != nil {
			return resp, http.StatusInternalServerError, fmt.Errorf("restoring the runners: %w", err)
		}
		resp.Runners = n
		runnerStore().Refresh()
	}
	slog.Info("archive: system restored", "settings", resp.Settings != "", "secrets", len(resp.Secrets), "runner_files", resp.Runners, "skipped", len(resp.Skipped))
	return resp, http.StatusOK, nil
}

// checkArchiveSettings refuses settings the settings route would refuse.
func checkArchiveSettings(st envconfig.Settings) error {
	for name := range st.Envs {
		if err := envconfig.CheckOverride(name); err != nil {
			return err
		}
	}
	if raw, ok := st.Rest[settingsDefaults]; ok {
		var d xollama.Config
		if err := json.Unmarshal(raw, &d); err != nil {
			return fmt.Errorf("defaults: %w", err)
		}
		if err := d.ValidateDefaults(); err != nil {
			return err
		}
	}
	if raw, ok := st.Rest[settingsGPU]; ok {
		var g xollama.GPUSettings
		if err := json.Unmarshal(raw, &g); err != nil {
			return fmt.Errorf("gpu: %w", err)
		}
		if err := g.Validate(); err != nil {
			return err
		}
	}
	return nil
}
