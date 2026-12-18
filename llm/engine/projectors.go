package engine

// Projector layouts the pinned opencoti reads differently from stock
// llama.cpp, each with the pin feature that says the engine reads it.
//
// A layout that keeps a known projector type loads on opencoti with no error
// and gives other results: Nemotron-3(.5)-Embed (llama.cpp #30877, b12596) is
// a mistral3 model whose Pixtral mmproj sets clip.vision.preproc_image_size
// and no clip.vision.image_resize_algo, a sizing branch only stock has
// (opencoti mail #2995, the owner slotted it for c14 r32). While the pin does
// not declare a row's feature, such a model is served by stock llama-server
// and refused on opencoti by name.
var projectorFeatures = map[string]string{
	"nemotron-embed": "arch_nemotron_embed_v1",
}

// ProjectorLayout names a projector layout with a row, "" for any other.
// str reads a string key and has says whether a key is present.
func ProjectorLayout(str func(string) string, has func(string) bool) string {
	kind := str("clip.projector_type")
	if kind == "" {
		kind = str("clip.vision.projector_type")
	}
	if kind == "pixtral" && has("clip.vision.preproc_image_size") && !has("clip.vision.image_resize_algo") {
		return "nemotron-embed"
	}
	return ""
}

// ProjectorFeature is the pin feature that says the engine reads a layout.
func ProjectorFeature(layout string) string {
	return projectorFeatures[layout]
}

// ServesProjectorLayout reports whether the pinned engine reads a projector
// of this layout. "" and a layout with no row are the engine's.
func ServesProjectorLayout(layout string) bool {
	f := projectorFeatures[layout]
	if f == "" {
		return true
	}
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(f)
}
