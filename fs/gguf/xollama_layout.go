package gguf

import "slices"

// Tensors of a type this reader does not know (`gguf-layout-size` hook).
//
// A llama.cpp fork adds weight types of its own: TernaryNet's qwen4 build
// numbers t3_2, p5_1, u27_1 and u81_1 66-68 and 64, its inkling build gives 61
// and 62 other meanings, and BeeLlama writes its Q6_0 as 144. No table here can
// name them all, and two forks disagree on one id, so a size read from a table
// would be wrong for one of them. The file itself says how many bytes each
// tensor takes: tensor data is laid out in offset order, so a tensor ends where
// the next one starts, or where the data ends. Upstream sizes such a tensor 0,
// which makes `create` refuse the file ("size overflows") before any engine is
// asked; sized by its layout, the file is stored, and the engine the model is
// run on decides whether it can load it.
//
// A known type keeps its computed size (off means off). The layout size
// includes the padding to the next tensor's alignment, a few bytes at most.

// layoutBytes is the size of tensor t from where the next tensor starts, or
// from the end of the file for the last one. ok is false when t's offset is
// not one of the file's own or the range leaves the file.
func layoutBytes(t TensorInfo, all []TensorInfo, dataStart, fileSize int64) (int64, bool) {
	if t.Offset > maxInt64() || dataStart < 0 || dataStart > fileSize {
		return 0, false
	}
	start := int64(t.Offset)
	end := fileSize - dataStart
	for _, o := range all {
		if o.Offset > t.Offset && o.Offset <= maxInt64() && int64(o.Offset) < end {
			end = int64(o.Offset)
		}
	}
	if end <= start {
		return 0, false
	}
	return end - start, true
}

// withLayoutBytes sets LayoutBytes on every tensor whose type has no size,
// in place, and returns the tensors.
func withLayoutBytes(tensors []TensorInfo, dataStart, fileSize int64) []TensorInfo {
	for i, t := range tensors {
		if t.Type.typeSize() != 0 && t.Type.blockSize() != 0 {
			continue
		}
		if n, ok := layoutBytes(t, tensors, dataStart, fileSize); ok {
			tensors[i].LayoutBytes = n
		}
	}
	return tensors
}

// UnknownTypes lists the type ids of a model's tensors this reader cannot
// size by type, in ascending order: the types only an engine that has them
// can load.
func (m *Model) UnknownTypes() []TensorType {
	var out []TensorType
	for _, t := range m.Tensors().Items() {
		if t.Type.typeSize() == 0 && !slices.Contains(out, t.Type) {
			out = append(out, t.Type)
		}
	}
	slices.Sort(out)
	return out
}
