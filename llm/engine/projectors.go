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
//
// llama.cpp b13494 adds three more the owner slotted for opencoti c14 r33
// (2026-12-20, opencoti rows 57.152-57.154): Glimmer 1.5's projector
// (muse-glimmer-1.5, images and video, #35153; its text is the muse-glimmer
// architecture opencoti serves, so the projector is what tells it apart),
// DeepSeek V4.1's vision projector (deepseek41v) and NemoChonk's Pixtral
// mmproj, which resizes with OpenCV's bicubic (clip.vision.image_resize_algo
// bicubic_opencv, #35028) where opencoti still floors to the patch grid.
var projectorFeatures = map[string]string{
	"nemotron-embed":    "arch_nemotron_embed_v1",
	"glimmer-1.5":       "arch_glimmer15_v1",
	"deepseek41-vision": "arch_deepseek41_vision_v1",
	"nemochonk-vision":  "arch_nemochonk_vision_v1",
}

// ProjectorLayout names a projector layout with a row, "" for any other.
// str reads a string key and has says whether a key is present.
func ProjectorLayout(str func(string) string, has func(string) bool) string {
	kind := str("clip.projector_type")
	if kind == "" {
		kind = str("clip.vision.projector_type")
	}
	switch kind {
	case "muse-glimmer-1.5":
		return "glimmer-1.5"
	case "deepseek41v":
		return "deepseek41-vision"
	case "pixtral":
		if str("clip.vision.image_resize_algo") == "bicubic_opencv" {
			return "nemochonk-vision"
		}
		if has("clip.vision.preproc_image_size") && !has("clip.vision.image_resize_algo") {
			return "nemotron-embed"
		}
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
