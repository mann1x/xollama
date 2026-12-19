package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"

	"github.com/ollama/ollama/version"
)

// `xollama archive` (docs/xollama/archive.mdx): one model, or the server's
// system state, as a zip (internal/xarchive).
const (
	// XollamaArchiveModelExportPath streams a model's archive.
	XollamaArchiveModelExportPath = "/api/xollama/archive/model/export"
	// XollamaArchiveModelImportPath names a manifest whose blobs were sent
	// with /api/blobs first.
	XollamaArchiveModelImportPath = "/api/xollama/archive/model/import"
	// XollamaArchiveSystemExportPath streams the server's system archive.
	// From the server's own machine only, like its settings.
	XollamaArchiveSystemExportPath = "/api/xollama/archive/system/export"
	// XollamaArchiveSystemImportPath takes a system archive as the body.
	// From the server's own machine only.
	XollamaArchiveSystemImportPath = "/api/xollama/archive/system/import"

	// ArchiveBytesHeader is the export's size before the zip's own headers,
	// for a progress bar; the stream may be a little longer.
	ArchiveBytesHeader = "X-Xollama-Archive-Bytes"
	// ArchivePasswordHeader carries the password of a system import's
	// sealed secrets.
	ArchivePasswordHeader = "X-Xollama-Archive-Password"
)

// ArchiveModelExportRequest names the model to export.
type ArchiveModelExportRequest struct {
	Model string `json:"model"`
}

// ArchiveModelImportRequest stores Manifest, the archive's raw named
// manifest, as Model. Every blob it reaches must be in the store already.
// Force replaces a model of that name. Manifest is the exact bytes (base64
// on the wire): its digest is the model's, and a JSON value would be
// re-encoded.
type ArchiveModelImportRequest struct {
	Model    string `json:"model"`
	Manifest []byte `json:"manifest"`
	Force    bool   `json:"force,omitempty"`
}

// ArchiveModelImportResponse is the stored model.
type ArchiveModelImportResponse struct {
	Model    string `json:"model"`
	Digest   string `json:"digest"`
	Replaced bool   `json:"replaced,omitempty"`
}

// ArchiveSystemExportRequest seals the secrets with Password; empty stores
// them as plain files.
type ArchiveSystemExportRequest struct {
	Password string `json:"password,omitempty"`
}

// ArchiveSystemImportResponse says what a system import restored.
type ArchiveSystemImportResponse struct {
	// Settings is the settings file restored; Backup where the old one went.
	Settings string `json:"settings,omitempty"`
	Backup   string `json:"backup,omitempty"`
	// Secrets are the secret files restored, by their path under ~/.ollama.
	Secrets []string `json:"secrets,omitempty"`
	// Runners is the number of runner files restored.
	Runners int `json:"runners,omitempty"`
	// AppliedEnv are the source server's environment variables written into
	// the settings file (ApplyEnv).
	AppliedEnv []string `json:"applied_env,omitempty"`
	// Skipped says, one line each, what was not restored and why.
	Skipped []string `json:"skipped,omitempty"`
	// Restart is true when something restored takes effect only after the
	// server restarts.
	Restart bool `json:"restart,omitempty"`
}

// archiveRequest sends body to path and returns the raw response for a
// status below 400.
func (c *Client) archiveRequest(ctx context.Context, path string, body io.Reader, size int64, contentType string, header http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base.JoinPath(path).String(), body)
	if err != nil {
		return nil, err
	}
	if size > 0 {
		req.ContentLength = size
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", fmt.Sprintf("ollama/%s (%s %s) Go/%s", version.Version, runtime.GOARCH, runtime.GOOS, runtime.Version()))
	c.setAPIKey(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		defer resp.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return nil, checkError(resp, data)
	}
	return resp, nil
}

// archiveExport posts req as JSON and returns the zip stream and its
// announced size (0 when unknown).
func (c *Client) archiveExport(ctx context.Context, path string, req any) (io.ReadCloser, int64, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.archiveRequest(ctx, path, bytes.NewReader(data), int64(len(data)), "application/json", nil)
	if err != nil {
		return nil, 0, err
	}
	n, _ := strconv.ParseInt(resp.Header.Get(ArchiveBytesHeader), 10, 64)
	return resp.Body, n, nil
}

// ArchiveModelExport streams a model's archive.
func (c *Client) ArchiveModelExport(ctx context.Context, req *ArchiveModelExportRequest) (io.ReadCloser, int64, error) {
	return c.archiveExport(ctx, XollamaArchiveModelExportPath, req)
}

// ArchiveModelImport stores the manifest of an archive whose blobs are sent.
func (c *Client) ArchiveModelImport(ctx context.Context, req *ArchiveModelImportRequest) (*ArchiveModelImportResponse, error) {
	var resp ArchiveModelImportResponse
	if err := c.do(ctx, http.MethodPost, XollamaArchiveModelImportPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ArchiveSystemExport streams the server's system archive.
func (c *Client) ArchiveSystemExport(ctx context.Context, req *ArchiveSystemExportRequest) (io.ReadCloser, int64, error) {
	return c.archiveExport(ctx, XollamaArchiveSystemExportPath, req)
}

// ArchiveSystemImport sends a system archive of size bytes. applyEnv also
// writes the source server's environment into the settings file.
func (c *Client) ArchiveSystemImport(ctx context.Context, body io.Reader, size int64, password string, applyEnv bool) (*ArchiveSystemImportResponse, error) {
	h := http.Header{}
	if password != "" {
		h.Set(ArchivePasswordHeader, password)
	}
	path := XollamaArchiveSystemImportPath
	if applyEnv {
		path += "?apply_env=1"
	}
	resp, err := c.archiveRequest(ctx, path, body, size, "application/zip", h)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out ArchiveSystemImportResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
