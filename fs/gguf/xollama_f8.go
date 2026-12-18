package gguf

import "slices"

// llama.cpp's OCP FP8 E4M3 weights (#27512, b13085): GGML_TYPE_F8_E4M3 is
// tensor type 43, one byte a weight in blocks of one, and a file of them says
// LLAMA_FTYPE_MOSTLY_F8_E4M3, 42. Upstream's tables do not know them, so a
// tensor of type 43 read as size 0 and the load was refused as a llama.cpp
// fork's type; stock llama.cpp serves these files. Read through the
// ternary-types hooks.
const (
	TensorTypeF8E4M3 TensorType = 43

	fileTypeF8E4M3 FileType = 42
)

// TensorTypes lists the distinct tensor types of the model, in ascending
// order.
func (m *Model) TensorTypes() []TensorType {
	var out []TensorType
	for _, t := range m.Tensors().Items() {
		if !slices.Contains(out, t.Type) {
			out = append(out, t.Type)
		}
	}
	slices.Sort(out)
	return out
}
