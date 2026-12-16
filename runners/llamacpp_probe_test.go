//go:build !windows

package runners

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeBuild writes a llama.cpp build tree: <src>/LICENSE and
// <src>/build/bin/llama-server, a script answering --version, --help and
// --list-devices as BeeLlama v0.5.1 does, and a library beside it.
func fakeBuild(t *testing.T) string {
	t.Helper()
	src := t.TempDir()
	bin := filepath.Join(src, "build", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	help := `-c,    --ctx-size N                     size of the prompt context
                                        (env: LLAMA_ARG_CTX_SIZE)
-m,    --model FNAME                    model path
--port PORT                             port to listen
-ctk,  --cache-type-k TYPE              KV cache data type for K
                                        allowed values: f32, f16, bf16, q8_0, q4_0, q4_1, iq4_nl,
                                        q5_0, q5_1, q6_0, kvarn3, mystery9
                                        (env: LLAMA_ARG_CACHE_TYPE_K)
-ctv,  --cache-type-v TYPE              KV cache data type for V
                                        allowed values: f32, f16, bf16, q8_0, q4_0, q4_1, iq4_nl,
                                        q5_0, q5_1, q6_0, kvarn3, mystery9
--reasoning-loop-guard MODE             loop guard (env: LLAMA_ARG_REASONING_LOOP_GUARD)
`
	script := "#!/bin/sh\ncase \"$1\" in\n" +
		"--version) echo 'version: 0.5.1 (build 14025, commit 6e10ebe3a)'; echo 'built with GNU 12';;\n" +
		"--help) cat <<'EOF'\n" + help + "EOF\n;;\n" +
		"--list-devices) echo 'Available devices:'; echo '  CUDA0: NVIDIA GeForce RTX 3090 (24575 MiB, 23741 MiB free)';;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(bin, "llama-server"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"libggml-base.so": "lib", "libllama.so": "lib"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "LICENSE"), []byte("MIT"), 0o644); err != nil {
		t.Fatal(err)
	}
	return src
}

func TestABuildIsProbedFromItsBuildTree(t *testing.T) {
	src := fakeBuild(t)
	p, err := ProbeLlamaServer(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	if p.Semver != "0.5.1" || p.Build != "14025" || p.Commit != "6e10ebe3a" {
		t.Errorf("version %q %q %q", p.Semver, p.Build, p.Commit)
	}
	if !slices.Equal(p.Backends, []string{BackendCPU, BackendCUDA}) {
		t.Errorf("backends %v", p.Backends)
	}
	if !slices.Equal(p.Libraries, []string{"libggml-base.so", "libllama.so"}) {
		t.Errorf("libraries %v", p.Libraries)
	}
	if p.License != filepath.Join(src, "LICENSE") {
		t.Errorf("licence %q", p.License)
	}

	stock := ParseHelp("--load-mode MODE   how to load\n--ctx-size N  ctx\n-m,    --model FNAME   model\n--port PORT  port\n")
	m, err := LlamaCppManifest(p, &stock, LlamaCppChoices{Name: "beellama", CacheTypes: []CacheType{{Name: "mystery9", MilliBits: 9000}}})
	if err != nil {
		t.Fatal(err)
	}
	if m.Version != "0.5.1-b14025" || m.Protocol != ProtocolLlamaCpp {
		t.Errorf("version %q protocol %q", m.Version, m.Protocol)
	}
	byName := map[string]CacheType{}
	for _, c := range m.LlamaCpp.CacheTypes {
		byName[c.Name] = c
	}
	if byName["kvarn3"].MilliBits != 3375 || !byName["kvarn3"].FlashAttention || byName["q6_0"].MilliBits != 6500 || byName["mystery9"].MilliBits != 9000 {
		t.Errorf("cache types %+v", m.LlamaCpp.CacheTypes)
	}
	if !slices.Equal(m.LlamaCpp.Missing, []FlagArity{{Flag: "--load-mode", Value: true}}) {
		t.Errorf("missing %v", m.LlamaCpp.Missing)
	}
	if added := AddedFlags(p.Help, &stock); !slices.ContainsFunc(added, func(f FlagArity) bool { return f.Flag == "--reasoning-loop-guard" }) {
		t.Errorf("added %v", added)
	}
}

func TestABuildIsInstalledAsAVerifiedRunner(t *testing.T) {
	src := fakeBuild(t)
	p, err := ProbeLlamaServer(context.Background(), filepath.Join(src, "build", "bin", "llama-server"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := LlamaCppManifest(p, nil, LlamaCppChoices{Name: "beellama", Args: []string{"--reasoning-loop-guard", "off"}})
	if err != nil {
		t.Fatal(err)
	}
	st := NewStore(t.TempDir())
	in, err := st.InstallLlamaCpp(p, m, "", InstallOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"llama-server", "libllama.so", "libggml-base.so", "LICENSE", ManifestFile} {
		if _, err := os.Stat(filepath.Join(in.Dir, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := in.VerifiedExecutable(); err != nil {
		t.Errorf("the installed build fails its check: %v", err)
	}
	active, err := st.Active("beellama")
	if err != nil || active.Manifest.LlamaCpp == nil || !slices.Equal(active.Manifest.LlamaCpp.Args, []string{"--reasoning-loop-guard", "off"}) {
		t.Errorf("active %+v, %v", active.Manifest.LlamaCpp, err)
	}
}

func TestNotALlamaServerIsRefused(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "llama-server")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho 'hello'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ProbeLlamaServer(context.Background(), exe); err == nil || !strings.Contains(err.Error(), "version") {
		t.Errorf("err = %v", err)
	}
}
