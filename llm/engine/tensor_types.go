package engine

// GGUF tensor types stock llama.cpp loads and the pinned opencoti engine does
// not, each with the pin feature that says the engine reads it.
//
// A type id opencoti uses for one of its own types reads a stock file wrongly
// rather than refusing it: opencoti's id 43 was TURBO2_0, a retired KV type,
// while llama.cpp's 43 is F8_E4M3 (bug-4537, opencoti mail #2991). While the
// pin does not declare a row's feature, a model with such tensors is served
// by stock llama-server (typeEngine, server/type_engine.go) and refused on
// opencoti by name (tensorTypeRefusal, llm/engine_tensor_types.go). Nothing
// changes here when the engine declares it.
var tensorTypeFeatures = map[int]string{
	// llama.cpp #27512 (b13085): OCP FP8 E4M3 weights. c14 r30 misreads them;
	// the owner put the fix in r31 (2026-12-18, mail #2993).
	43: "type_f8_e4m3_v1",
}

// TensorTypeFeature is the pin feature that says the engine reads a tensor
// type, "" for a type with no row.
func TensorTypeFeature(id int) string {
	return tensorTypeFeatures[id]
}

// ServesTensorType reports whether the pinned engine reads tensors of this
// GGUF type. A type with no row is the engine's to read or refuse.
func ServesTensorType(id int) bool {
	f := tensorTypeFeatures[id]
	if f == "" {
		return true
	}
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(f)
}

// UnservedTensorTypes lists the types among ids the pinned engine does not
// read, in the order given.
func UnservedTensorTypes(ids []int) []int {
	var out []int
	for _, id := range ids {
		if !ServesTensorType(id) {
			out = append(out, id)
		}
	}
	return out
}
