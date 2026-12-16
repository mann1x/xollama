package runners

import (
	"debug/elf"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ollama/ollama/internal/fsowner"
)

// InstallLlamaCpp installs a probed llama.cpp build as a runner: its
// llama-server and the shared libraries beside it, its licence and the
// manifest, staged in the store and installed through InstallDir, which
// verifies the copy like any other runner.
func (s *Store) InstallLlamaCpp(p Probe, m Manifest, license string, o InstallOptions) (Installed, error) {
	if err := fsowner.MkdirAll(s.root, 0o755); err != nil {
		return Installed{}, err
	}
	stage, err := os.MkdirTemp(s.root, ".stage-")
	if err != nil {
		return Installed{}, err
	}
	defer os.RemoveAll(stage)

	dir := filepath.Dir(p.Executable)
	exe := filepath.Base(p.Executable)
	if err := copyFile(p.Executable, filepath.Join(stage, exe), 0o755); err != nil {
		return Installed{}, err
	}
	if err := stageLibraries(dir, p.Libraries, stage); err != nil {
		return Installed{}, err
	}
	if license == "" {
		license = p.License
	}
	if err := copyFile(license, filepath.Join(stage, "LICENSE"), 0o644); err != nil {
		return Installed{}, fmt.Errorf("licence: %w", err)
	}
	sum, err := fileSHA256(filepath.Join(stage, exe))
	if err != nil {
		return Installed{}, err
	}
	m.Files = []File{{Platform: HostPlatform(), Path: exe, SHA256: sum}}
	if err := m.Validate(); err != nil {
		return Installed{}, err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Installed{}, err
	}
	if err := os.WriteFile(filepath.Join(stage, ManifestFile), append(data, '\n'), 0o644); err != nil {
		return Installed{}, err
	}
	return s.InstallDir(stage, o)
}

// stageLibraries copies each shared library once. A store holds no links, so
// on Linux a library reached through several names (libllama.so ->
// libllama.so.0 -> libllama.so.0.0.1) is written once, under the name the
// loader asks for (its SONAME); a backend GGML loads by file name keeps its
// own. Elsewhere every name is copied as a file.
func stageLibraries(dir string, names []string, stage string) error {
	written := map[string]bool{}
	for _, n := range names {
		src := filepath.Join(dir, n)
		real, err := filepath.EvalSymlinks(src)
		if err != nil {
			return err
		}
		if filepath.Dir(real) != filepath.Clean(dir) {
			real = src // a link out of the build: copy what it reaches, under its name
		}
		name := n
		if runtime.GOOS == "linux" {
			if so := soname(real); so != "" {
				name = so
			} else if real != src {
				// A link to a library with no SONAME: the target's own name
				// carries it.
				name = filepath.Base(real)
			}
		}
		if written[name] {
			continue
		}
		written[name] = true
		if err := copyFile(real, filepath.Join(stage, name), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func soname(path string) string {
	f, err := elf.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	names, err := f.DynString(elf.DT_SONAME)
	if err != nil || len(names) == 0 {
		return ""
	}
	return names[0]
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
