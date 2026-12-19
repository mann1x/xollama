package tweak

import (
	"archive/zip"
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/format"
	"github.com/ollama/ollama/internal/xarchive"
	"github.com/ollama/ollama/progress"
)

// ArchiveCommand returns `xollama archive`: a model, or the server's system
// state, to and from a zip (docs/xollama/archive.mdx).
func ArchiveCommand(opts Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Export and import a model or the server's settings as a zip",
		Long: `Export and import a model or the server's system settings as a zip.

  xollama archive export model llama3:latest llama3.zip
  xollama archive import model llama3.zip                    under the name it was exported with
  xollama archive import model llama3.zip llama3-import:latest
  xollama archive export system systembackup.zip
  xollama archive import system systembackup.zip

A model archive holds the model's manifest and every blob it uses (weights,
projector, drafter, media components, xOllama settings). A system archive holds
the server's settings file, its OLLAMA_* and XOLLAMA_* environment, its secrets
(the ollama.com key, the API key's hash, the cloud accounts' keys), sealed with a
password when one is given, and its installed runners. The system archive is
made and restored only on the server's own machine.`,
		Args: cobra.NoArgs,
	}
	export := &cobra.Command{Use: "export", Short: "Write a model or the system settings to a zip", Args: cobra.NoArgs}
	imp := &cobra.Command{Use: "import", Short: "Restore a model or the system settings from a zip", Args: cobra.NoArgs}

	exportModel := &cobra.Command{
		Use:     "model MODEL FILE.zip",
		Short:   "Write a model and every blob it uses to a zip",
		Args:    cobra.ExactArgs(2),
		PreRunE: opts.Heartbeat,
		RunE:    func(cmd *cobra.Command, args []string) error { return runArchiveExportModel(cmd, args[0], args[1]) },
	}
	importModel := &cobra.Command{
		Use:     "model FILE.zip [NAME]",
		Short:   "Import a model archive, under its own name or NAME",
		Args:    cobra.RangeArgs(1, 2),
		PreRunE: opts.Heartbeat,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) == 2 {
				name = args[1]
			}
			return runArchiveImportModel(cmd, args[0], name)
		},
	}
	exportSystem := &cobra.Command{
		Use:     "system FILE.zip",
		Short:   "Write the server's settings, secrets and runners to a zip",
		Args:    cobra.ExactArgs(1),
		PreRunE: opts.Heartbeat,
		RunE:    func(cmd *cobra.Command, args []string) error { return runArchiveExportSystem(cmd, args[0]) },
	}
	importSystem := &cobra.Command{
		Use:     "system FILE.zip",
		Short:   "Restore the server's settings, secrets and runners from a zip",
		Args:    cobra.ExactArgs(1),
		PreRunE: opts.Heartbeat,
		RunE:    func(cmd *cobra.Command, args []string) error { return runArchiveImportSystem(cmd, args[0]) },
	}
	for _, c := range []*cobra.Command{exportModel, exportSystem} {
		c.Flags().Bool("force", false, "Overwrite FILE.zip if it exists")
	}
	importModel.Flags().Bool("force", false, "Replace a model of that name")
	for _, c := range []*cobra.Command{exportSystem, importSystem} {
		c.Flags().Bool("password-stdin", false, "Read the secrets' password from the first line of stdin instead of asking")
	}
	importSystem.Flags().Bool("apply-env", false, "Also write the source server's OLLAMA_*/XOLLAMA_* environment into the settings file")

	export.AddCommand(exportModel, exportSystem)
	imp.AddCommand(importModel, importSystem)
	cmd.AddCommand(export, imp)
	return cmd
}

// archiveOutput opens path for writing, refusing an existing file without
// force. The caller removes it if the export fails.
func archiveOutput(cmd *cobra.Command, path string, mode os.FileMode) (*os.File, error) {
	force, _ := cmd.Flags().GetBool("force")
	flag := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if !force {
		flag |= os.O_EXCL
	}
	f, err := os.OpenFile(path, flag, mode)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%s exists; pass --force to overwrite it", path)
	}
	return f, err
}

// countingWriter counts what passes through it into n.
type countingWriter struct {
	w io.Writer
	n *atomic.Int64
}

func (c countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n.Add(int64(n))
	return n, err
}

// countingReader counts what is read through it into n.
type countingReader struct {
	r io.Reader
	n *atomic.Int64
}

func (c countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n.Add(int64(n))
	return n, err
}

// saveArchive writes the export stream to path and checks the result is a
// whole zip: a stream that broke off has no central directory.
func saveArchive(cmd *cobra.Command, path string, mode os.FileMode, body io.ReadCloser, size int64, label string) (err error) {
	defer body.Close()
	out, err := archiveOutput(cmd, path, mode)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			out.Close()
			os.Remove(path)
		}
	}()
	p := progress.NewProgress(os.Stderr)
	defer p.StopAndClear()
	var n atomic.Int64
	done := make(chan struct{})
	var bar *progress.Bar
	if size > 0 {
		bar = progress.NewBar(label, size, 0)
		p.Add(label, bar)
		go tickBar(bar, &n, done)
	} else {
		p.Add(label, progress.NewSpinner(label))
	}
	_, err = io.Copy(countingWriter{out, &n}, body)
	close(done)
	if bar != nil {
		bar.Set(n.Load())
	}
	if err != nil {
		return fmt.Errorf("the export broke off after %s: %w", format.HumanBytes(n.Load()), err)
	}
	if err := out.Close(); err != nil {
		return err
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("the server's export is incomplete (%v); see the server log", err)
	}
	return zr.Close()
}

func tickBar(bar *progress.Bar, n *atomic.Int64, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		default:
		}
		bar.Set(n.Load())
		select {
		case <-done:
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func runArchiveExportModel(cmd *cobra.Command, name, path string) error {
	client, err := runnersClient(cmd, Options{})
	if err != nil {
		return err
	}
	body, size, err := client.ArchiveModelExport(cmd.Context(), &api.ArchiveModelExportRequest{Model: name})
	if err != nil {
		return err
	}
	if err := saveArchive(cmd, path, 0o644, body, size, "exporting "+name); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "exported %s to %s\n", name, path)
	return nil
}

func runArchiveImportModel(cmd *cobra.Command, path, name string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	meta, err := xarchive.ReadMeta(&zr.Reader)
	if err != nil {
		return err
	}
	if err := meta.Check(xarchive.KindModel); err != nil {
		return err
	}
	manifestData, err := xarchive.ReadEntry(&zr.Reader, xarchive.ManifestEntry)
	if err != nil {
		return err
	}
	if name == "" {
		name = meta.Model
	}
	client, err := runnersClient(cmd, Options{})
	if err != nil {
		return err
	}
	force, _ := cmd.Flags().GetBool("force")

	var total int64
	for _, b := range meta.Blobs {
		total += b.Size
	}
	p := progress.NewProgress(os.Stderr)
	defer p.StopAndClear()
	bar := progress.NewBar("importing "+name, max(total, 1), 0)
	p.Add("import", bar)
	var n atomic.Int64
	done := make(chan struct{})
	go tickBar(bar, &n, done)
	defer close(done)
	for _, b := range meta.Blobs {
		if ok, err := client.HeadBlob(cmd.Context(), b.Digest); err == nil && ok {
			n.Add(b.Size) // the store has it already
			continue
		}
		entry := xarchive.BlobsPrefix + strings.Replace(b.Digest, ":", "-", 1)
		f := xarchive.Find(&zr.Reader, entry)
		if f == nil {
			return fmt.Errorf("the archive lists %s but has no %s", b.Digest, entry)
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		err = client.CreateBlob(cmd.Context(), b.Digest, countingReader{r, &n})
		r.Close()
		if err != nil {
			return fmt.Errorf("sending %s: %w", b.Digest, err)
		}
	}
	bar.Set(n.Load())
	resp, err := client.ArchiveModelImport(cmd.Context(), &api.ArchiveModelImportRequest{Model: name, Manifest: manifestData, Force: force})
	if err != nil {
		return err
	}
	p.StopAndClear()
	verb := "imported"
	if resp.Replaced {
		verb = "replaced"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "%s %s from %s\n", verb, resp.Model, filepath.Base(path))
	return nil
}

// archivePassword asks for the secrets' password: from stdin with
// --password-stdin, else at the terminal (twice when confirm). Blank means
// none. Without a terminal and without the flag, there is none.
func archivePassword(cmd *cobra.Command, prompt string, confirm bool) (string, error) {
	if fromStdin, _ := cmd.Flags().GetBool("password-stdin"); fromStdin {
		line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", nil
	}
	read := func(p string) (string, error) {
		fmt.Fprint(os.Stderr, p)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	pw, err := read(prompt)
	if err != nil || pw == "" || !confirm {
		return pw, err
	}
	again, err := read("Repeat the password: ")
	if err != nil {
		return "", err
	}
	if again != pw {
		return "", errors.New("the passwords differ")
	}
	return pw, nil
}

func runArchiveExportSystem(cmd *cobra.Command, path string) error {
	pw, err := archivePassword(cmd, "Password for the secrets in the archive (blank: not encrypted): ", true)
	if err != nil {
		return err
	}
	client, err := runnersClient(cmd, Options{})
	if err != nil {
		return err
	}
	body, size, err := client.ArchiveSystemExport(cmd.Context(), &api.ArchiveSystemExportRequest{Password: pw})
	if err != nil {
		return err
	}
	if err := saveArchive(cmd, path, 0o600, body, size, "exporting the system settings"); err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "exported the server's system settings to %s\n", path)
	if pw == "" {
		fmt.Fprintln(w, "The secrets in it (the ollama.com key, the cloud accounts' keys) are NOT encrypted: keep the file private.")
	} else {
		fmt.Fprintln(w, "The secrets in it are sealed with the password; the rest is readable.")
	}
	return nil
}

func runArchiveImportSystem(cmd *cobra.Command, path string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	meta, err := xarchive.ReadMeta(&zr.Reader)
	zr.Close()
	if err != nil {
		return err
	}
	if err := meta.Check(xarchive.KindSystem); err != nil {
		return err
	}
	pw := ""
	if meta.Sealed {
		if pw, err = archivePassword(cmd, "Password of the archive's secrets: ", false); err != nil {
			return err
		}
		if pw == "" {
			return errors.New("the archive's secrets are sealed: give their password (at the prompt, or with --password-stdin)")
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	applyEnv, _ := cmd.Flags().GetBool("apply-env")
	client, err := runnersClient(cmd, Options{})
	if err != nil {
		return err
	}
	resp, err := client.ArchiveSystemImport(cmd.Context(), f, fi.Size(), pw, applyEnv)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	if resp.Settings != "" {
		fmt.Fprintf(w, "settings restored: %s\n", resp.Settings)
		if resp.Backup != "" {
			fmt.Fprintf(w, "  the previous settings are in %s\n", resp.Backup)
		}
	}
	for _, name := range resp.AppliedEnv {
		fmt.Fprintf(w, "environment applied: %s\n", name)
	}
	for _, s := range resp.Secrets {
		fmt.Fprintf(w, "secret restored: %s\n", s)
	}
	if resp.Runners > 0 {
		fmt.Fprintf(w, "runners restored: %d files\n", resp.Runners)
	}
	for _, s := range resp.Skipped {
		fmt.Fprintf(w, "not restored: %s\n", s)
	}
	if resp.Restart {
		fmt.Fprintln(w, "Restart the server for everything restored to take effect.")
	}
	return nil
}
