package gguf

import "testing"

// llama.cpp's F8_E4M3 is one byte a weight (GGML_TYPE_F8_E4M3 = 43, blocks of
// one), and a file of them is LLAMA_FTYPE_MOSTLY_F8_E4M3 = 42.
func TestAnF8E4M3TensorIsOneByteAWeight(t *testing.T) {
	info := TensorInfo{Name: "blk.0.ffn_up.weight", Shape: []uint64{4096, 14336}, Type: TensorTypeF8E4M3}
	got, ok := info.numBytes()
	if !ok || got != 4096*14336 {
		t.Fatalf("an F8_E4M3 tensor of %d weights takes %d bytes (ok=%v), want one a weight", 4096*14336, got, ok)
	}
	if TensorTypeF8E4M3.String() != "f8_e4m3" {
		t.Errorf("type 43 is named %q", TensorTypeF8E4M3.String())
	}
	if got := FileType(42).String(); got != "F8_E4M3" {
		t.Errorf("file type 42 is named %q", got)
	}
}
