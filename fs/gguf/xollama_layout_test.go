package gguf

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type layoutTensor struct {
	name   string
	shape  []uint64
	typ    uint32
	offset uint64
}

// writeLayoutGGUF writes a version 3 GGUF with one string key and the given
// tensors, padded to 32 bytes, followed by dataLen bytes of tensor data.
func writeLayoutGGUF(t *testing.T, tensors []layoutTensor, dataLen int) string {
	t.Helper()
	var b bytes.Buffer
	w := func(v any) {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	str := func(s string) { w(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	w(uint32(3))
	w(uint64(len(tensors)))
	w(uint64(1))
	str("general.architecture")
	w(uint32(8))
	str("qwen4exp")
	for _, tn := range tensors {
		str(tn.name)
		w(uint32(len(tn.shape)))
		for _, d := range tn.shape {
			w(d)
		}
		w(tn.typ)
		w(tn.offset)
	}
	for b.Len()%32 != 0 {
		b.WriteByte(0)
	}
	b.Write(make([]byte, dataLen))
	p := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(p, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TernaryNet's qwen4 types are 64 (p5_1), 66 (u27_1) and 67 (t3_2); nothing
// in this reader sizes them, and upstream refused the whole file.
func forkTensors() []layoutTensor {
	return []layoutTensor{
		{"token_embd.weight", []uint64{4}, 0, 0},            // f32, 16 bytes, padded to 32
		{"blk.0.ffn_up_exps.weight", []uint64{128}, 66, 32}, // 80 bytes of a 128-block
		{"blk.0.ffn_gate_exps.weight", []uint64{512}, 67, 128},
		{"output.weight", []uint64{128}, 64, 256}, // the last one: to the end of the data
	}
}

func TestATensorOfAForkTypeIsSizedByWhereTheNextOneStarts(t *testing.T) {
	m, err := ReadModel(writeLayoutGGUF(t, forkTensors(), 296), 0)
	if err != nil {
		t.Fatalf("a fork's GGUF is refused: %v", err)
	}
	want := map[string]int64{
		"token_embd.weight":          16, // a known type keeps its computed size
		"blk.0.ffn_up_exps.weight":   96,
		"blk.0.ffn_gate_exps.weight": 128,
		"output.weight":              40,
	}
	for _, tn := range m.Tensors().Items() {
		if got := tn.NumBytes(); got != want[tn.Name] {
			t.Errorf("%s: %d bytes, want %d", tn.Name, got, want[tn.Name])
		}
	}
	if got := m.Tensors().Size(); got != 16+96+128+40 {
		t.Errorf("model size %d", got)
	}
	if got := m.UnknownTypes(); !slices.Equal(got, []TensorType{64, 66, 67}) {
		t.Errorf("unknown types %v, want [64 66 67]", got)
	}
}

func TestAForkTensorCanBeReadByName(t *testing.T) {
	f, err := Open(writeLayoutGGUF(t, forkTensors(), 296))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, r, err := f.TensorReader("blk.0.ffn_gate_exps.weight")
	if err != nil {
		t.Fatalf("reader: %v", err)
	}
	n, _ := io.Copy(io.Discard, r)
	if n != 128 {
		t.Errorf("read %d bytes, want 128", n)
	}
}

// A file cut short is still refused: the layout only sizes what is there.
func TestAForkTensorPastTheEndOfTheFileIsStillRefused(t *testing.T) {
	if _, err := ReadModel(writeLayoutGGUF(t, forkTensors(), 200), 0); err == nil {
		t.Fatal("a tensor that starts past the data was accepted")
	}
}

// Off means off: a file of known types reads exactly as upstream reads it.
func TestKnownTypesAreNotSizedByLayout(t *testing.T) {
	m, err := ReadModel(writeLayoutGGUF(t, []layoutTensor{
		{"a", []uint64{4}, 0, 0},
		{"b", []uint64{4}, 0, 64},
	}, 96), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tn := range m.Tensors().Items() {
		if tn.LayoutBytes != 0 || tn.NumBytes() != 16 {
			t.Errorf("%s: %d bytes, layout %d", tn.Name, tn.NumBytes(), tn.LayoutBytes)
		}
	}
	if len(m.UnknownTypes()) != 0 {
		t.Errorf("unknown types %v", m.UnknownTypes())
	}
}
