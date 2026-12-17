package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// forkModel is a qwen4exp GGUF (an architecture opencoti serves) with one
// tensor of type 67, TernaryNet's t3_2, sized by layout.
func forkModel(t *testing.T) *Model {
	t.Helper()
	path, _ := createBinFile(t, gguftest.KV{"general.architecture": "qwen4exp"}, []*gguftest.Tensor{
		{Name: "a.weight", Type: gguf.TensorTypeF32, Shape: []uint64{8}},
		{Name: "z.weight", Type: gguf.TensorTypeF32, Shape: []uint64{512}},
	})
	// The writer sizes tensors by type, so z.weight is written as F32 and
	// its type id patched: name, n_dims (4), one dim (8), then the type.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.Index(data, []byte("z.weight")) + len("z.weight") + 4 + 8
	binary.LittleEndian.PutUint32(data[at:], 67)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	m := &Model{ModelPath: path, ShortName: "tq"}
	loadTestMetadata(t, m)
	return m
}

// withLlamaCppRunner installs a llama.cpp runner listing types.
func withLlamaCppRunner(t *testing.T, name string, types ...int) *runners.Store {
	t.Helper()
	dir := t.TempDir()
	bin := []byte("#!/bin/sh\n")
	sum := sha256.Sum256(bin)
	l := &runners.LlamaCpp{Flags: []string{"--model", "--port", "--ctx-size"}, CacheTypes: []runners.CacheType{{Name: "f16"}}}
	for _, id := range types {
		l.TensorTypes = append(l.TensorTypes, runners.TensorTypeID{ID: id})
	}
	m := runners.Manifest{
		Schema: runners.SchemaVersion, Name: name, Version: "1.0", Protocol: runners.ProtocolLlamaCpp,
		License:  runners.License{File: "LICENSE"},
		Files:    []runners.File{{Platform: runners.HostPlatform(), Path: "llama-server", SHA256: hex.EncodeToString(sum[:])}},
		Backends: []string{runners.BackendCUDA, runners.BackendCPU},
		LlamaCpp: l,
	}
	data, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, runners.ManifestFile), data, 0o644)
	os.WriteFile(filepath.Join(dir, "llama-server"), bin, 0o755)
	os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("MIT"), 0o644)
	st := runners.NewStore(t.TempDir())
	old := llm.CustomRunnerStore
	llm.CustomRunnerStore = func() *runners.Store { return st }
	t.Cleanup(func() { llm.CustomRunnerStore = old })
	if _, err := st.InstallDir(dir, runners.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestARunnerListingAModelsTensorTypesServesIt(t *testing.T) {
	m := forkModel(t)
	withLlamaCppRunner(t, "ternarynet", 60, 63, 64, 65, 66, 67, 68, 69)
	if got := launchXollama(m); got == nil || got.Engine != "ternarynet" {
		t.Fatalf("claimed by type: %+v, want the runner", got)
	}
	// A model's own engine wins.
	stated := &xollama.Config{Engine: xollama.EngineOpencoti}
	if got := runnerClaim(m, stated); got != stated {
		t.Fatalf("a stated engine was replaced: %+v", got)
	}
	// Off means off.
	t.Setenv(engine.EnvSelector, xollama.EngineLlamaCpp)
	if got := runnerClaim(m, nil); got != nil {
		t.Fatalf("XOLLAMA_ENGINE=llamacpp claimed: %+v", got)
	}
}

// Type ids collide between forks: a runner listing some of a model's types,
// or other ones, never takes it.
func TestARunnerListingOtherTypesDoesNotServeIt(t *testing.T) {
	m := forkModel(t)
	withLlamaCppRunner(t, "beellama", 142, 143, 144)
	if got := runnerClaim(m, nil); got != nil {
		t.Fatalf("claimed by a runner listing other types: %+v", got)
	}
	withLlamaCppRunner(t, "listsnone")
	if got := runnerClaim(m, nil); got != nil {
		t.Fatalf("claimed by a runner listing no types: %+v", got)
	}
}
