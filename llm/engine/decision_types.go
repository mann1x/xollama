package engine

// GGUF decision types that stock llama.cpp scores before the pinned opencoti
// engine does, each with the pin feature that says the engine serves it.
//
// The pin's systemone_v1 says the engine has POST /v1/systemone, not that it
// knows every decision.type a GGUF can carry: llama.cpp adds types on its own
// schedule, and an engine that lacks one refuses the load by name ("unsupported
// decision model type"). While the pin does not declare a row's feature, a
// model of that type is served by stock llama-server (decisionEngine,
// server/decision_engine.go). Nothing changes here when the engine declares it.
var decisionTypeFeatures = map[string]string{
	// llama.cpp #33620 (b13263): NVIDIA Nemotron 3.5 Decision 8B, a
	// bidirectional mistral3 (community GGUFs, dbirks/NVIDIA-Nemotron-3.5-
	// Decision-8B-GGUF). c14 r30 refuses it by name; r31 serves it (opencoti
	// 1069/1070, mail #2936). Upstream's MLX name for it is nemotron-decision.
	"nvidia-nemotron-decision": "decision_nvidia_nemotron_v1",

	// The rest of stock's COMMON_DECISION_TYPE_NAMES (llama.cpp b13269) that
	// opencoti's tree lacked when the table was audited, 2026-12-18 (c14 r30
	// pinned, r31 in progress: openjev, lev, kev, nimble, laya, clef,
	// pplx-decider, lfm2-d1, lfm2-d1-omni and, from r31, the Nemotron row).
	// Each went to opencoti and was refused by name until this audit.
	"vllm-decision2":          "decision_vllm_decision2_v1",
	"vllm-d3":                 "decision_vllm_d3_v1",
	"granite-switch":          "decision_granite_switch_v1",
	"h2o-lightning":           "decision_h2o_lightning_v1",
	"openbmb-minicpm-ocr-jev": "decision_minicpm_ocr_jev_v1",
	"lfm3-d1":                 "decision_lfm3_d1_v1", // llama.cpp #31275; typed answers #33987 (b13448)
	"lfm3-d1-omni":            "decision_lfm3_d1_omni_v1",
	"cloudflare-clef-omni":    "decision_clef_omni_v1",
}

// DecisionTypeFeature is the pin feature that says the engine serves a
// decision type, "" for a type with no row.
func DecisionTypeFeature(decisionType string) string {
	return decisionTypeFeatures[decisionType]
}

// ServesDecisionType reports whether the pinned engine scores a GGUF of this
// decision type. A type with no row is the engine's to serve or refuse.
func ServesDecisionType(decisionType string) bool {
	f := decisionTypeFeatures[decisionType]
	if f == "" {
		return true
	}
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(f)
}
