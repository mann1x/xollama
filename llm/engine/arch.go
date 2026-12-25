package engine

// GGUF architectures that stock llama.cpp gained before the pinned opencoti
// engine did, each with the pin feature that says the engine serves it.
//
// opencoti is llamafile's llama.cpp plus its own patch chain, so a new
// architecture reaches stock llama-server first -- every upstream sync moves
// LLAMA_CPP_VERSION -- and opencoti only once it is ported. While the pin does
// not declare a row's feature, a model of that architecture is served by stock
// llama-server (archEngine, server/arch_engine.go). The engine claims the
// architecture by declaring the feature; nothing here changes when it does.
//
// A row with no feature records an architecture llama.cpp added that the
// pinned engine was checked to serve already.
//
// scripts/check-engine-archs.sh fails a move of LLAMA_CPP_VERSION that adds an
// architecture with no row here; keep one row per line, `"<arch>": "<feature>",`.
var archFeatures = map[string]string{
	// llama.cpp #31252 (b11963, 2026-10-27): LiquidAI LFM3-1.7B and
	// LFM3-VL-2B. opencoti serves it since c14.
	"lfm3": "arch_lfm3_v1",
	// llama.cpp b12111 (upstream v0.40.15) adds four; the c14 r9 engine had
	// none of them, opencoti serves all four since c14 r10.
	// #29433 (2026-10-29): Limite 1B.
	"limite": "arch_limite_v1",
	// #31306 (2026-11-02): Clover MoE.
	"clover_moe": "arch_clover_moe_v1",
	// #31134 (2026-11-03): Metis-1.6.
	"metis16": "arch_metis16_v1",
	// #31376 (2026-10-29): Mistral Large 4.
	"mistral-large4": "arch_mistral_large4_v1",
	// EmbeddingGemma 2 (embeddinggemma-2:270m), in llama.cpp since before
	// b11803, so older than this table and its sync check; every engine up to
	// c14 r10 refused it, opencoti serves it since c14 r11.
	"gemma-embedding2": "arch_gemma_embedding2_v1",
	// #30928 (b11803, 2026-10-21): Recursive's Flint 40B-A2.5B coding MoE
	// (FlintForCausalLM; ollama's library ships it as an NVFP4 GGUF). Came in
	// with the b11803 move, before this table's sync check existed, so it got
	// no row; c14 r22 does not have it (found 2026-12-02).
	"flint": "arch_flint_v1",
	// The audit that found Flint (2026-12-02): every other architecture stock
	// llama.cpp b12734 has, opencoti's c14 tree lacks and this table had no row
	// for. All are in llama.cpp at b11901 or earlier, before the sync check
	// (b11963), so no move ever diffed them; c14 r22 refused each one.
	"bailingmoe3":    "arch_bailingmoe3_v1",
	"beam":           "arch_beam_v1",
	"deepseek41":     "arch_deepseek41_v1",
	"dots3note":      "arch_dots3note_v1",
	"glm5-next":      "arch_glm5_next_v1",
	"granite_swa":    "arch_granite_swa_v1",
	"graniteswitch":  "arch_graniteswitch_v1",
	"hrm_text":       "arch_hrm_text_v1",
	"hy_v4":          "arch_hy_v4_v1",
	"k2-horizon":     "arch_k2_horizon_v1",
	"kimi-k3":        "arch_kimi_k3_v1",
	"kolibri1":       "arch_kolibri1_v1",
	"maion-coder":    "arch_maion_coder_v1",
	"maple":          "arch_maple_v1",
	"minimax-01":     "arch_minimax_01_v1",
	"minimax-m3":     "arch_minimax_m3_v1",
	"muse-glimmer":   "arch_muse_glimmer_v1",
	"muse-spark":     "arch_muse_spark_v1",
	"nanbeige":       "arch_nanbeige_v1",
	"pockettts":      "arch_pockettts_v1",
	"qwen3tts":       "arch_qwen3tts_v1",
	"qwen4exp":       "arch_qwen4exp_v1",
	"sensenova_u1":   "arch_sensenova_u1_v1",
	"spark2_5":       "arch_spark2_5_v1",
	"vllm-decision2": "arch_vllm_decision2_v1",
	// llama.cpp b12177 (upstream v0.40.16) adds two; the c14 r15 engine had
	// neither, opencoti serves both since c14 r16.
	// #31692 (2026-11-05): Ripple by ricursiveai, the model upstream's MLX
	// runner, renderer and parser also gained in v0.40.16 (#19592).
	"ricursive": "arch_ricursive_v1",
	// #31589 (2026-11-06): xing4_0.
	"xing4_0": "arch_xing4_0_v1",
	// llama.cpp b12257 (upstream v0.40.17) adds one; c14 r18 does not have it.
	// #31779 (2026-11-06): Kimi K3.1 Pro, text only.
	"kimi-k31": "arch_kimi_k31_v1",
	// llama.cpp b12651 (upstream v0.40.18) adds eight; c14 r20 has none.
	// #32217 (2026-11-15): Inkling 2, text and vision.
	"inkling2": "arch_inkling2_v1",
	// #32694 (2026-11-20): Inkling 2 Mini.
	"inkling2_loop": "arch_inkling2_loop_v1",
	// #32559 (2026-11-20): Domyn Edge 4B.
	"domynedge": "arch_domynedge_v1",
	// #32071 (2026-11-18): Zyphra Zaya1 8B.
	"zaya1": "arch_zaya1_v1",
	// #32413 (2026-11-17): Kokoro TTS (mtmd).
	"kokoro": "arch_kokoro_v1",
	// #32427 (2026-11-18): tiny-voca (mtmd).
	"tiny-voca": "arch_tiny_voca_v1",
	// #32020 (2026-11-15): Zonos3-mini TTS (mtmd).
	"zonos3": "arch_zonos3_v1",
	// #32491 (2026-11-21): kyutai Hibiki full-duplex speech (mtmd).
	"moshi": "arch_moshi_v1",
	// llama.cpp b12973 (upstream v0.40.21) adds five; c14 r24 has none.
	// Agreed with opencoti per the sync intake (2026-12-04, roadmap
	// 57.75-57.80): hy_v4_flash and minicpm5_moe in the next planned stint,
	// clef-omni with the Clef decision head, raon1 and ergo on the roadmap.
	// #32960 (2026-11-25): Hunyuan V4 Flash on the DSA iSWA cache.
	"hy_v4_flash": "arch_hy_v4_flash_v1",
	// #32176 (2026-11-26): RAON-1-mini-preview.
	"raon1": "arch_raon1_v1",
	// #32644 (2026-11-30): MiniCPM5 MoE.
	"minicpm5_moe": "arch_minicpm5_moe_v1",
	// #33354 (2026-12-01): clef-omni.
	"clef-omni": "arch_clef_omni_v1",
	// #33485 (2026-12-02): Amazon FMR / Ergo.
	"ergo": "arch_ergo_v1",
	// b13269 (v0.40.23 sync, 2026-12-17): Bienenelfe 1, and Cohere's ASR v2
	// (speech to text). Slots for both are the owner's call in the sync's
	// intake with opencoti (mails #2927/#2928).
	"bienenelfe1":   "arch_bienenelfe1_v1",
	"cohere_asr_v2": "arch_cohere_asr_v2_v1",
	// b13448 (v0.40.24 sync, 2026-12-18): Aion Instruct (#34205), Cloudflare
	// Clef 2 (#34533, already ported in opencoti's r31 tree) and Mistral
	// NemoChonk Nano and Flash (#35028, with built-in MTP #35052). The owner
	// put all three in c14 r31 (mails #2990/#2991/#2993).
	"aion":      "arch_aion_v1",
	"clef2":     "arch_clef2_v1",
	"nemochonk": "arch_nemochonk_v1",
	// b13665 (v0.40.26 sync, 2026-12-25): Quark, 165M hybrid models with
	// sliding-window attention and LFM2's short conv (#34041). The owner put it
	// on opencoti's roadmap, low (opencoti 57.181, mails #3271/#3273).
	"quark": "arch_quark_v1",
}

// ArchFeature is the pin feature that says the engine serves GGUF architecture
// arch, empty when the table names none.
func ArchFeature(arch string) string {
	return archFeatures[arch]
}

// ServesArch reports whether the engine this build ships serves GGUF
// architecture arch. An architecture the table does not gate is the engine's
// to serve or refuse.
func ServesArch(arch string) bool {
	f := archFeatures[arch]
	if f == "" {
		return true
	}
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(f)
}
