// Package tweak implements `xollama tweak`, which edits the fork's own model
// configuration -- the xollama.json layer described in
// docs/features/model-config.md -- without writing a Modelfile by hand.
//
// The settings in that layer are the reason this exists. They cannot be
// PARAMETERs (api.FormatParams rejects any name it does not know, so a model
// carrying one would fail to create on stock ollama), so the only way to set
// one was a Modelfile with a XOLLAMA directive holding hand-written JSON, which
// means knowing the field names, the value sets, and the half-dozen rules about
// which settings need which other settings. This command knows all three.
//
// Everything in this package reads ONE table, fields below. A setting is added
// by adding a row: the wizard, the flags, the review, the consistency pass and
// the help text all derive from it, so they cannot disagree about what exists.
package tweak

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/types/xollama"
)

// kind is how a field's value is asked for and parsed.
type kind int

const (
	// kindTri is a *bool: on, off, or not stated. The third state is not a
	// formality -- "this model says nothing" leaves the environment variable
	// in charge, and "this model says off" overrides it.
	kindTri kind = iota
	// kindChoice is a closed set plus "not stated".
	kindChoice
	// kindOpenChoice suggests a set but accepts anything, because the set a
	// build accepts depends on the engine serving the load.
	kindOpenChoice
	kindInt
	kindFloat
	// kindDevices is a multi-select over the server's live devices, with any
	// typed selector accepted too.
	kindDevices
	// kindText is free text kept exactly as typed -- a prompt, a model name --
	// or `@path` to read it from a file, because a prompt is rarely one line.
	kindText
	// kindBlob is a media component: a file path, hashed and uploaded on
	// write, or the digest of a blob the server has (media.go).
	kindBlob
)

// field is one setting in the xollama.json layer.
type field struct {
	// name is the id everywhere: the flag (--dca), the prompt, the review row.
	name string
	// path is the JSON path it writes, for the review and for error messages
	// that have to match what someone would see in the file.
	path string
	// title is the one-line summary shown above the question.
	title string
	// help is the paragraph shown under it. It says what the setting does and
	// what happens if it is left alone, because the wizard's whole job is to
	// let someone answer without having read the schema.
	help string

	kind    kind
	choices func(*xollama.Config) []string
	// describe, when set, prints lines under the help that depend on the
	// config or the server -- the device list under the backend question.
	describe func(*xollama.Config) []string
	// unit is shown with numeric prompts ("tokens", "MiB").
	unit string
	// env is the environment variable this setting falls through to when the
	// model states nothing. It is shown beside "not set", because "not set" is
	// an answer with a consequence and the operator should be able to see what
	// that consequence is without reading the docs. Empty where there is no
	// such variable: kv.unified is derived from other settings rather than
	// read from anywhere, and draft.spec_type is inferred from the drafter's
	// own metadata.
	env string

	// head marks a field whose bare flag scopes the wizard to its whole group
	// rather than to itself: `--dca` asks the DCA questions, `--dca=on` sets
	// this one field and asks nothing.
	head bool
	// group is the set a head expands to, in order.
	group []string
	// with names fields that must be asked alongside this one whatever the
	// scope, because they are only meaningful as a pair.
	with []string

	// get renders the stated value, or "" when the field is not stated.
	get func(*xollama.Config) string
	// set applies a value; "" clears the field.
	set func(*xollama.Config, string) error

	// blocked reports why this setting cannot be stated given the rest of the
	// config, or "" when it can. It covers only what makes a setting
	// MEANINGLESS or unservable on its own terms -- an engine that has no such
	// flag, a parent switch that is off. Cross-field rules that make a
	// combination wrong are left to xollama.Config.Validate, which is the
	// single authority for them; duplicating those here is how the two would
	// drift.
	blocked func(*xollama.Config) string
	// note, when set, annotates one menu option: which driver is this
	// model's own, say.
	note func(*xollama.Config, string) string
	// modelOnly keeps a field out of the server's defaults although its
	// section may be defaulted: a drafter is one model's file.
	modelOnly bool
	// quiet skips a blocked field in the walk without saying so. It is for a
	// feature whose settings are only questions once it is switched on --
	// the council has 22, and a line per skipped question on every model
	// that is not a council would bury the questions that are asked. A flag
	// naming a quiet field still gets the reason.
	quiet bool
}

// tri renders a *bool for the review and the current-value line.
func tri(b *bool) string {
	switch {
	case b == nil:
		return ""
	case *b:
		return "on"
	default:
		return "off"
	}
}

// setTri parses on/off/yes/no/true/false/1/0, and treats the words that mean
// "let something else decide" as clearing the field. "auto" is one of them: on
// a tri-state there is no auto to state, there is only the absence of an
// opinion, which is what auto means to everything reading it.
func setTri(v string, dst **bool) error {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "":
		*dst = nil
	case "on", "yes", "true", "1", "enable", "enabled":
		t := true
		*dst = &t
	case "off", "no", "false", "0", "disable", "disabled":
		f := false
		*dst = &f
	case "auto", "unset", "clear", "default", "none":
		*dst = nil
	default:
		return fmt.Errorf("want on, off or unset (got %q)", v)
	}
	return nil
}

// choice parses a value against a closed set, with the same clearing words.
func choice(v string, valid []string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(v))
	switch s {
	case "", "unset", "clear", "default", "none":
		return "", nil
	}
	for _, c := range valid {
		if s == c {
			return c, nil
		}
	}
	return "", fmt.Errorf("want one of %s (got %q)", strings.Join(valid, ", "), v)
}

// open parses a value that is only suggested, not constrained.
func open(v string) string {
	s := strings.ToLower(strings.TrimSpace(v))
	switch s {
	case "unset", "clear", "default", "none":
		return ""
	}
	return s
}

func setInt(v string, dst *int) error {
	s := strings.TrimSpace(v)
	switch strings.ToLower(s) {
	case "", "unset", "clear", "default", "none", "auto", "0":
		*dst = 0
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("want a whole number or unset (got %q)", v)
	}
	if n < 0 {
		return fmt.Errorf("want a number that is not negative (got %q)", v)
	}
	*dst = n
	return nil
}

func setFloat(v string, dst *float64) error {
	s := strings.TrimSpace(v)
	switch strings.ToLower(s) {
	case "", "unset", "clear", "default", "none", "auto", "0":
		*dst = 0
		return nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("want a number or unset (got %q)", v)
	}
	if f < 0 {
		return fmt.Errorf("want a number that is not negative (got %q)", v)
	}
	*dst = f
	return nil
}

func showInt(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func showFloat(f float64) string {
	if f == 0 {
		return ""
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// The sub-structs are allocated on demand and pruned when they end up empty,
// so a config that states nothing marshals to nothing and clears the layer
// rather than leaving `"kv":{}` behind.
func kv(c *xollama.Config) *xollama.KV {
	if c.KV == nil {
		c.KV = &xollama.KV{}
	}
	return c.KV
}

func slots(c *xollama.Config) *xollama.Slots {
	if c.Slots == nil {
		c.Slots = &xollama.Slots{}
	}
	return c.Slots
}

func dca(c *xollama.Config) *xollama.DCA {
	if c.DCA == nil {
		c.DCA = &xollama.DCA{}
	}
	return c.DCA
}

func session(c *xollama.Config) *xollama.Session {
	if c.Session == nil {
		c.Session = &xollama.Session{}
	}
	return c.Session
}

func fit(c *xollama.Config) *xollama.Fit {
	if c.Fit == nil {
		c.Fit = &xollama.Fit{}
	}
	return c.Fit
}

func tuning(c *xollama.Config) *xollama.Tuning {
	if c.Tuning == nil {
		c.Tuning = &xollama.Tuning{}
	}
	return c.Tuning
}

func loop(c *xollama.Config) *xollama.Loop {
	if c.Loop == nil {
		c.Loop = &xollama.Loop{}
	}
	return c.Loop
}

func experts(c *xollama.Config) *xollama.Experts {
	if c.Experts == nil {
		c.Experts = &xollama.Experts{}
	}
	return c.Experts
}

// expertsCounted is the reason an experts detail cannot be stated: on a
// model pinned to llamacpp, or with no count to shape.
func expertsCounted(what string) func(*xollama.Config) string {
	return func(c *xollama.Config) string {
		if why := opencotiOnly(what)(c); why != "" {
			return why
		}
		if c.Experts == nil || (c.Experts.Count == 0 && c.Experts.Add == 0) {
			return what + " only shapes a changed expert count: set --experts or --experts-add first"
		}
		return ""
	}
}

func draft(c *xollama.Config) *xollama.Draft {
	if c.Draft == nil {
		c.Draft = &xollama.Draft{}
	}
	return c.Draft
}

// prune drops sub-structs that state nothing, so IsZero and the stored JSON
// agree with what the review printed.
func prune(c *xollama.Config) {
	if c.KV != nil && *c.KV == (xollama.KV{}) {
		c.KV = nil
	}
	if c.Slots != nil && c.Slots.Dynamic == nil && c.Slots.Max == 0 && c.Slots.Live == 0 && c.Slots.TPSFloor == 0 &&
		c.Slots.VRAMReserveMiB == 0 && c.Slots.SWASeqBudget == 0 {
		c.Slots = nil
	}
	if c.DCA != nil && c.DCA.Enabled == nil && c.DCA.ChunkSize == 0 {
		c.DCA = nil
	}
	if c.Session != nil && c.Session.Affinity == nil && c.Session.Pool == nil && c.Session.MaxPools == 0 && c.Session.ClientPools == 0 {
		c.Session = nil
	}
	if c.Draft.IsZero() {
		c.Draft = nil
	}
	if c.Notices.IsZero() {
		c.Notices = nil
	}
	if c.Fit.IsZero() {
		c.Fit = nil
	}
	if c.Tuning.IsZero() {
		c.Tuning = nil
	}
	if c.Loop.IsZero() {
		c.Loop = nil
	}
	if c.Experts.IsZero() {
		c.Experts = nil
	}
	if c.Placement.IsZero() {
		c.Placement = nil
	}
	if len(c.RunnerSettings) == 0 {
		c.RunnerSettings = nil
	}
	if c.Devices.IsZero() {
		c.Devices = nil
	}
	c.Council = c.Council.Prune()
	c.Media = c.Media.Prune()
}

// opencotiOnly is the reason a setting cannot be stated on a model that pins
// the stock engine. A model that states no engine is fine: the selector may
// still put opencoti under it, and refusing there would make every setting
// below unreachable without an engine pin.
func opencotiOnly(what string) func(*xollama.Config) string {
	return func(c *xollama.Config) string {
		if c.Engine == xollama.EngineLlamaCpp {
			return what + " needs the opencoti engine, and this model pins llamacpp"
		}
		return ""
	}
}

// moeCacheOn is the reason a MoE cache detail cannot be stated: on a model
// pinned to llamacpp, or with the cache stated off.
func moeCacheOn(what string) func(*xollama.Config) string {
	return func(c *xollama.Config) string {
		if why := opencotiOnly(what)(c); why != "" {
			return why
		}
		if c.Fit != nil && c.Fit.MoECache == xollama.MoECacheOff {
			return what + " has nothing to act on with moe-cache off"
		}
		return ""
	}
}

// offParent is the reason a setting cannot be stated while the switch it
// describes is off. Nil -- not stated -- is not off: the environment may still
// turn the feature on, and the number would then apply.
func offParent(name string, on func(*xollama.Config) *bool, what string) func(*xollama.Config) string {
	return func(c *xollama.Config) string {
		if b := on(c); b != nil && !*b {
			return what + ", and " + name + " is off"
		}
		return ""
	}
}

func dcaEnabled(c *xollama.Config) *bool {
	if c.DCA == nil {
		return nil
	}
	return c.DCA.Enabled
}

func slotsDynamic(c *xollama.Config) *bool {
	if c.Slots == nil {
		return nil
	}
	return c.Slots.Dynamic
}

func sessionPool(c *xollama.Config) *bool {
	if c.Session == nil {
		return nil
	}
	return c.Session.Pool
}

// cacheTypeChoices suggests the widths this build knows, narrowed by the
// engine the model pins. A model that pins nothing is offered both sets,
// because the selector decides at load time and either may be what runs.
func cacheTypeChoices(c *xollama.Config) []string {
	return llm.KnownCacheTypes(c.Engine != xollama.EngineLlamaCpp)
}

// fields is the table. Order is the order the wizard asks in, which is not
// arbitrary: engine comes first because it decides which later questions can be
// asked at all, and each group's switch comes before the numbers that only mean
// something once it is on.
var fields = []field{
	{
		name:  "engine",
		env:   "XOLLAMA_ENGINE",
		path:  "engine",
		title: "Engine — which inference engine this model needs",
		help: "Most models do not care, and leaving this unset is the normal answer: the\n" +
			"XOLLAMA_ENGINE selector then decides. Pin one only when the model genuinely\n" +
			"runs on one engine -- a gemma-4 drafter carrying masked_embd_* tensors is\n" +
			"rejected by stock llama.cpp's loader, so a model shipping one has to say so.\n" +
			"Pinning llamacpp also puts every opencoti-only setting below out of reach.\n" +
			"The name of a custom runner (xollama runners) runs the model on that runner.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return []string{xollama.EngineOpencoti, xollama.EngineLlamaCpp} },
		get:     func(c *xollama.Config) string { return c.Engine },
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, []string{xollama.EngineOpencoti, xollama.EngineLlamaCpp})
			if err != nil {
				// Not a built-in engine nor a clearing word: a custom
				// runner's name, checked when the model loads.
				name := strings.TrimSpace(v)
				if !xollama.IsCustomEngine(name) {
					return fmt.Errorf("%w, or a custom runner's name (xollama runners)", err)
				}
				s = name
			}
			c.Engine = s
			return nil
		},
	},
	{
		name:  "flash-attn",
		env:   "OLLAMA_FLASH_ATTENTION",
		path:  "flash_attention",
		title: "Flash attention — override the server's setting for this model",
		help: "The right answer is a property of the model and its cache, not of the machine:\n" +
			"some architectures give wrong answers with it, and some quantised cache types\n" +
			"need it. Unset leaves the server-wide OLLAMA_FLASH_ATTENTION in charge.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return []string{"on", "off", "auto"} },
		get:     func(c *xollama.Config) string { return c.FlashAttention },
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, []string{"on", "off", "auto"})
			if err != nil {
				return err
			}
			c.FlashAttention = s
			return nil
		},
	},
	{
		name:  "keep-alive",
		env:   "OLLAMA_KEEP_ALIVE",
		path:  "keep_alive",
		title: "Keep alive — how long the model stays loaded after its last request",
		help: "A duration (30m, 1h), a number of seconds, or forever (-1). It applies when a\n" +
			"request names no keep_alive, on every route, the media ones included. A model\n" +
			"kept forever still unloads with `xollama stop` or keep_alive 0, and the\n" +
			"scheduler can still evict it for another load. Unset leaves the server-wide\n" +
			"OLLAMA_KEEP_ALIVE in charge.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return []string{"5m", "30m", "1h", "forever"} },
		get:     func(c *xollama.Config) string { return c.KeepAlive },
		set: func(c *xollama.Config, v string) error {
			s, err := xollama.NormalizeKeepAlive(open(v))
			if err != nil {
				return err
			}
			c.KeepAlive = s
			return nil
		},
	},
	{
		name:  "think-default",
		path:  "think_default",
		title: "Default thinking level — what a request that names none, or sends true, gets",
		help: "true, false, or one of the renderer's levels (qwen3.8: low, medium, xhigh;\n" +
			"gpt-oss: low, medium, high). A request that names a level the renderer serves,\n" +
			"or false, keeps its own; an OpenAI reasoning_effort is such a level. It wins\n" +
			"over the model's PARAMETER think_default, the publisher's choice. The create\n" +
			"refuses a level the renderer does not serve. Unset leaves the parameter, then\n" +
			"the renderer's default (medium on qwen3.8), in charge.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return []string{"low", "medium", "high", "xhigh", "true", "false"} },
		get:     func(c *xollama.Config) string { return c.ThinkDefault },
		set: func(c *xollama.Config, v string) error {
			s, err := xollama.NormalizeThinkDefault(open(v))
			if err != nil {
				return err
			}
			c.ThinkDefault = s
			return nil
		},
	},
	{
		name:  "kv-k",
		env:   "XOLLAMA_K_CACHE_TYPE",
		path:  "kv.k",
		title: "KV cache type for keys",
		help: "Keys and values are separable because they are not equally sensitive:\n" +
			"quantising keys costs more quality than quantising values, so the usual recipe\n" +
			"is a wider type for K than for V. Upstream has one server-wide setting and\n" +
			"cannot express that. Unset falls through to the environment.\n" +
			"Anything may be typed here -- the list is what this build knows, not a limit.",
		kind:    kindOpenChoice,
		choices: cacheTypeChoices,
		with:    []string{"kv-v"},
		get:     func(c *xollama.Config) string { return orEmpty(c.KV != nil, func() string { return c.KV.K }) },
		set:     func(c *xollama.Config, v string) error { kv(c).K = open(v); return nil },
	},
	{
		name:    "kv-v",
		env:     "XOLLAMA_V_CACHE_TYPE",
		path:    "kv.v",
		title:   "KV cache type for values",
		help:    "The other half of the cache. Quantising values costs less quality than\nquantising keys, so this is the one to compress first.",
		kind:    kindOpenChoice,
		choices: cacheTypeChoices,
		with:    []string{"kv-k"},
		get:     func(c *xollama.Config) string { return orEmpty(c.KV != nil, func() string { return c.KV.V }) },
		set:     func(c *xollama.Config, v string) error { kv(c).V = open(v); return nil },
	},
	{
		name:  "kv-swa-k",
		env:   "XOLLAMA_K_CACHE_TYPE_SWA",
		path:  "kv.k_swa",
		title: "Ring cache type for keys (sliding-window models)",
		help: "Gemma-4 and its relatives keep a short-window ring alongside the global cache.\n" +
			"Compressing only the global half leaves most of the cost in place on those\n" +
			"models. The ring needs a KVarN base on both kv.k and kv.v, and both halves of\n" +
			"the ring must be set together -- the engine refuses anything else at startup.",
		kind:    kindOpenChoice,
		choices: cacheTypeChoices,
		with:    []string{"kv-swa-v"},
		blocked: opencotiOnly("a separate sliding-window ring cache"),
		get:     func(c *xollama.Config) string { return orEmpty(c.KV != nil, func() string { return c.KV.KSWA }) },
		set:     func(c *xollama.Config, v string) error { kv(c).KSWA = open(v); return nil },
	},
	{
		name:    "kv-swa-v",
		env:     "XOLLAMA_V_CACHE_TYPE_SWA",
		path:    "kv.v_swa",
		title:   "Ring cache type for values (sliding-window models)",
		help:    "The other half of the ring. Set with kv.k_swa or not at all.",
		kind:    kindOpenChoice,
		choices: cacheTypeChoices,
		with:    []string{"kv-swa-k"},
		blocked: opencotiOnly("a separate sliding-window ring cache"),
		get:     func(c *xollama.Config) string { return orEmpty(c.KV != nil, func() string { return c.KV.VSWA }) },
		set:     func(c *xollama.Config, v string) error { kv(c).VSWA = open(v); return nil },
	},
	{
		name:  "kv-unified",
		path:  "kv.unified",
		title: "Unified KV pool — one shared pool, or a fixed split per slot",
		help: "The total cell count is the same either way; what changes is who may use them.\n" +
			"A shared pool lets ONE long conversation use every cell, which is what a\n" +
			"single-user long-context model wants. A fixed split guarantees each slot its\n" +
			"share, which is what a model serving several short conversations wants.\n" +
			"Unset keeps the derivation: the server passes the shared pool exactly when it\n" +
			"has parked slots or a prefix pool to admit into. Saying off is refused while\n" +
			"dynamic slots or session pooling are on -- both are shares of these cells.",
		kind: kindTri,
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return tri(c.KV.Unified) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &kv(c).Unified) },
	},
	{
		name:  "kv-pool-cells",
		path:  "kv.pool_cells",
		title: "KV pool size — the cells every slot and session share, apart from num_ctx",
		help: "Upstream sizes the cache as num_ctx x the live slots, so the pool can only be a\n" +
			"multiple of num_ctx. This states it on its own: num_ctx stays the most one\n" +
			"conversation may hold, and the shared pool is this many cells (never less than\n" +
			"one num_ctx). The scheduler predicts memory from the same number. It needs the\n" +
			"opencoti engine and the shared pool (kv.unified not off). Unset keeps\n" +
			"num_ctx x the live slots.",
		kind: kindInt,
		unit: "cells",
		blocked: func(c *xollama.Config) string {
			if why := opencotiOnly("a KV pool sized apart from num_ctx")(c); why != "" {
				return why
			}
			if c.KV != nil && c.KV.Unified != nil && !*c.KV.Unified {
				return "kv.unified off splits the cells between the slots; there is no shared pool to size"
			}
			return ""
		},
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return showInt(c.KV.PoolCells) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &kv(c).PoolCells) },
	},
	{
		name:  "kv-residency",
		path:  "kv.residency_mode",
		title: "Rolling-KV residency tactic — for a cache that does not fit in VRAM",
		help: "auto (the engine's default) uses the position window when the cache overflows\n" +
			"VRAM and is eligible, and keeps it resident otherwise. window forces the window:\n" +
			"with kv.rolling_window off, that is the host tail read every token; with it on,\n" +
			"the rolling window. head is legacy: every cell on the device, the window disabled.",
		kind: kindChoice,
		choices: func(*xollama.Config) []string {
			return []string{xollama.ResidencyAuto, xollama.ResidencyHead, xollama.ResidencyWindow}
		},
		blocked: opencotiOnly("the rolling-KV residency tactic"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return c.KV.ResidencyMode })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, []string{xollama.ResidencyAuto, xollama.ResidencyHead, xollama.ResidencyWindow})
			if err != nil {
				return err
			}
			kv(c).ResidencyMode = s
			return nil
		},
	},
	{
		name:  "kv-rolling-window",
		path:  "kv.rolling_window",
		title: "KV rolling window — stream the overflow of the cache through VRAM",
		help: "on lets the engine size the window (a share of the KV budget, 64-512 MiB); a\n" +
			"number is the window in MiB; off keeps the classic host tail. It acts only when\n" +
			"the cache overflows VRAM, needs one stream (kv.unified on, or one slot) and a\n" +
			"CUDA or Vulkan GPU, and is the engine's default off. head residency disables it.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return []string{xollama.RollingOn, xollama.RollingOff} },
		blocked: func(c *xollama.Config) string {
			if why := opencotiOnly("the KV rolling window")(c); why != "" {
				return why
			}
			if c.KV != nil && c.KV.ResidencyMode == xollama.ResidencyHead {
				return "kv.residency_mode head keeps every cell on the device and disables the window"
			}
			return ""
		},
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return c.KV.RollingWindow })
		},
		set: func(c *xollama.Config, v string) error {
			v = strings.ToLower(strings.TrimSpace(v))
			if v == "unset" || v == "" {
				kv(c).RollingWindow = ""
				return nil
			}
			if !xollama.ValidRollingWindow(v) {
				return fmt.Errorf("want on, off or a size in MiB (got %q)", v)
			}
			kv(c).RollingWindow = v
			return nil
		},
	},
	{
		name:  "slots",
		env:   "XOLLAMA_DYNAMIC_SLOTS",
		path:  "slots.dynamic",
		title: "Dynamic slots — admit concurrency instead of reserving it",
		help: "Upstream reserves OLLAMA_NUM_PARALLEL slots' worth of KV when the model loads,\n" +
			"whether or not anyone uses them, and everything past that number queues. You\n" +
			"therefore have to guess: too low wastes the card, too high wastes the memory\n" +
			"the model itself needed. Dynamic slots remove the guess -- the cache becomes\n" +
			"one shared pool, slots are parked, and another is admitted only while there is\n" +
			"headroom. Unset leaves XOLLAMA_DYNAMIC_SLOTS in charge.",
		kind:  kindTri,
		head:  true,
		group: []string{"slots", "slots-max", "slots-live", "slots-tps-floor", "slots-vram-reserve", "slots-swa-budget"},
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return tri(c.Slots.Dynamic) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &slots(c).Dynamic) },
	},
	{
		name:    "slots-max",
		env:     "XOLLAMA_MAX_PARALLEL",
		path:    "slots.max",
		title:   "Slot ceiling — the most concurrent requests this model may serve",
		help:    "Unset leaves the engine to admit on headroom alone.",
		kind:    kindInt,
		unit:    "requests",
		blocked: offParent("slots.dynamic", slotsDynamic, "a ceiling describes how slots are admitted"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return showInt(c.Slots.Max) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &slots(c).Max) },
	},
	{
		name:  "slots-live",
		path:  "slots.live",
		title: "Live slots — the slots the model loads with, on opencoti",
		help: "Replaces OLLAMA_NUM_PARALLEL for this model when opencoti serves it; its slots\n" +
			"then grow up to the ceiling as requests arrive. Stock llama.cpp keeps the\n" +
			"server's count. Unset leaves OLLAMA_NUM_PARALLEL in charge.",
		kind: kindInt,
		unit: "slots",
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return showInt(c.Slots.Live) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &slots(c).Live) },
	},
	{
		name:  "slots-tps-floor",
		env:   "XOLLAMA_SLOTS_TPS_FLOOR",
		path:  "slots.tps_floor",
		title: "Decode-rate floor — per-slot tokens/s to protect",
		help: "Another slot is not admitted if the projected per-slot rate would fall below\n" +
			"this. Unset admits on memory headroom alone.",
		kind:    kindFloat,
		unit:    "tokens/s",
		blocked: offParent("slots.dynamic", slotsDynamic, "a rate floor describes how slots are admitted"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return showFloat(c.Slots.TPSFloor) })
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &slots(c).TPSFloor) },
	},
	{
		name:    "slots-vram-reserve",
		env:     "XOLLAMA_SLOTS_VRAM_RESERVE",
		path:    "slots.vram_reserve_mib",
		title:   "VRAM reserve — free memory that must remain before admitting a slot",
		help:    "Set this to stop a co-resident process being squeezed out. Unset reserves none.",
		kind:    kindInt,
		unit:    "MiB",
		blocked: offParent("slots.dynamic", slotsDynamic, "a memory reserve describes how slots are admitted"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return showInt(c.Slots.VRAMReserveMiB) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &slots(c).VRAMReserveMiB) },
	},
	{
		name:  "slots-swa-budget",
		env:   "XOLLAMA_SWA_SEQ_BUDGET",
		path:  "slots.swa_seq_budget",
		title: "Sliding-window sequence budget",
		help: "On a sliding-window model every sequence reserves a whole window up front,\n" +
			"used or not. This sizes the ring for that many sequences instead of for every\n" +
			"slot and pool the model could open. Unset is the safe answer. A budget below\n" +
			"the sequence count trades worst-case headroom for memory: a window is\n" +
			"reclaimable once its token leaves the sequence that owned it, so B windows\n" +
			"serve rather more than B short conversations -- but a sustained full-window\n" +
			"load against a smaller pool will run out. Worth setting where the sequence\n" +
			"count is large; at a ceiling of a few it saves little and risks something.",
		kind: kindInt,
		unit: "sequences",
		get: func(c *xollama.Config) string {
			return orEmpty(c.Slots != nil, func() string { return showInt(c.Slots.SWASeqBudget) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &slots(c).SWASeqBudget) },
	},
	{
		name:  "dca",
		env:   "XOLLAMA_DCA",
		path:  "dca.enabled",
		title: "DCA — serve this model past the context it was trained on",
		help: "Dual chunk attention routes the full-attention layers through chunked\n" +
			"positions so no query-key distance exceeds the window the model was trained\n" +
			"in. Without it, a request for more context than the model was trained on is\n" +
			"clamped back down, which is the right default. It needs an engine with the\n" +
			"chunked route and an architecture that has one; a load that asks for more\n" +
			"context than the model was trained on, on an architecture with no route, is\n" +
			"refused rather than served unprotected. Unset leaves XOLLAMA_DCA in charge.",
		kind:  kindTri,
		head:  true,
		group: []string{"dca", "dca-chunk"},
		get: func(c *xollama.Config) string {
			return orEmpty(c.DCA != nil, func() string { return tri(c.DCA.Enabled) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &dca(c).Enabled) },
	},
	{
		name:    "dca-chunk",
		env:     "XOLLAMA_DCA_CHUNK_SIZE",
		path:    "dca.chunk_size",
		title:   "DCA chunk length",
		help:    "Unset means auto, which is the model's own pretrain window and is almost\nalways the right answer.",
		kind:    kindInt,
		unit:    "tokens",
		blocked: offParent("dca.enabled", dcaEnabled, "a chunk length describes how the chunked route splits positions"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.DCA != nil, func() string { return showInt(c.DCA.ChunkSize) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &dca(c).ChunkSize) },
	},
	{
		name:  "session-affinity",
		env:   "XOLLAMA_SESSION_AFFINITY",
		path:  "session.affinity",
		title: "Session affinity — return a conversation to the slot holding its KV",
		help: "A model serving one long agent conversation wants this. A model answering\n" +
			"unrelated one-shot prompts does not, and pinning those to one slot would make\n" +
			"it worse. Unset leaves XOLLAMA_SESSION_AFFINITY in charge.",
		kind:  kindTri,
		head:  true,
		group: []string{"session-affinity", "session-pool", "session-max-pools"},
		get: func(c *xollama.Config) string {
			return orEmpty(c.Session != nil, func() string { return tri(c.Session.Affinity) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &session(c).Affinity) },
	},
	{
		name:  "session-pool",
		env:   "XOLLAMA_SESSION_POOL",
		path:  "session.pool",
		title: "Prefix pooling — share one copy of a common prefix between conversations",
		help: "A system prompt and its tool definitions are otherwise held once per\n" +
			"conversation. Pooling holds one physical copy. It needs session affinity: a\n" +
			"shared prefix has nothing to attach to without session identity.",
		kind: kindTri,
		get: func(c *xollama.Config) string {
			return orEmpty(c.Session != nil, func() string { return tri(c.Session.Pool) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &session(c).Pool) },
	},
	{
		name:  "session-max-pools",
		env:   "XOLLAMA_POLYKV_MAX_POOLS",
		path:  "session.max_pools",
		title: "How many distinct shared prefixes this model may hold at once",
		help: "Not free: each pool reserves a sequence id for the whole life of the runner,\n" +
			"and on a sliding-window model a reserved sequence costs its own window exactly\n" +
			"as a slot does. Size it by one prefix per distinct system prompt, not one per\n" +
			"conversation -- conversations sharing a prompt share the pool, which is the\n" +
			"point. Unset gets a small default.",
		kind:    kindInt,
		unit:    "pools",
		blocked: offParent("session.pool", sessionPool, "a count of prefixes sizes the pooling"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Session != nil, func() string { return showInt(c.Session.MaxPools) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &session(c).MaxPools) },
	},
	{
		name:  "session-client-pools",
		env:   "XOLLAMA_POLYKV_CLIENT_POOLS",
		path:  "session.client_pools",
		title: "Pool seats kept for a client's own PolyKV pools",
		help: "For a client that creates and manages its own pools through /api/engine\n" +
			"(Cerebriline's agents, for one) and attaches requests with placement.pool_id.\n" +
			"The engine has no seats unless someone asks, and refuses a create without one.\n" +
			"Each seat reserves a sequence id for the life of the runner. Independent of\n" +
			"session.pool, which is xollama's own automatic pooling.",
		kind: kindInt,
		unit: "pools",
		get: func(c *xollama.Config) string {
			return orEmpty(c.Session != nil, func() string { return showInt(c.Session.ClientPools) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &session(c).ClientPools) },
	},
	{
		name:  "spec-type",
		path:  "draft.spec_type",
		title: "Speculative decoding type for this model's drafter",
		help: "Overrides what would otherwise be inferred from the draft model's own\n" +
			"metadata. Unset means infer, which is what almost every model should do:\n" +
			"the driver is a property of the drafter, and one that does not match it\n" +
			"fails the load. The draft length is its own question (draft-tokens).",
		kind:     kindChoice,
		choices:  func(*xollama.Config) []string { return xollama.ValidSpecTypes() },
		describe: specTypeState,
		note:     specTypeNote,
		blocked:  noDrafter("a speculative decoding type"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Draft != nil, func() string { return c.Draft.SpecType })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidSpecTypes())
			if err != nil {
				return err
			}
			draft(c).SpecType = s
			return nil
		},
	},
	{
		name:  "mtp-policy",
		path:  "draft.auto_mtp_policy",
		title: "MTP auto policy — when a built-in MTP head drafts",
		help: "measured (the engine's default) drafts while the measured acceptance pays;\n" +
			"allocator and taper decide by memory; always drafts whatever it measures; off\n" +
			"never drafts, but the head stays loaded -- draft-tokens 0 is what leaves it\n" +
			"out of memory; adaptive (c14 engine) sets the depth from priced rounds and\n" +
			"counted acceptance. It applies only while the engine chooses the driver itself:\n" +
			"a draft-tokens number or a pinned type drafts at full depth regardless.",
		kind:     kindChoice,
		choices:  func(*xollama.Config) []string { return xollama.ValidAutoMTPPolicies() },
		describe: drafterState,
		blocked:  builtInOnly,
		get: func(c *xollama.Config) string {
			return orEmpty(c.Draft != nil, func() string { return c.Draft.AutoMTPPolicy })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidAutoMTPPolicies())
			if err != nil {
				return err
			}
			draft(c).AutoMTPPolicy = s
			return nil
		},
	},
	{
		name:  "fit",
		path:  "fit.enabled",
		title: "Automatic fit — the engine places layers and KV in the memory there is",
		help: "on is the engine's default: it sizes what goes on the GPU itself, with an\n" +
			"automatic margin. off places exactly what the launch asks and fails if it does\n" +
			"not fit -- for measurements, not for serving.",
		kind: kindTri,
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return tri(c.Fit.Enabled) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &fit(c).Enabled) },
	},
	{
		name:  "vram-target",
		path:  "fit.vram_target_mib",
		title: "VRAM target — the memory the fit and the rolling KV may use",
		help: "Unset is the engine's default: all free VRAM minus its compute reserve. A\n" +
			"figure caps the model's weights, KV and compute together, to leave room for\n" +
			"something else on the card.",
		kind:    kindInt,
		unit:    "MiB",
		blocked: opencotiOnly("the VRAM target"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return showInt(c.Fit.VRAMTargetMiB) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &fit(c).VRAMTargetMiB) },
	},
	{
		name:  "moe-strategy",
		path:  "fit.moe_strategy",
		title: "MoE strategy — what the fit gives the device first on a MoE model",
		help: "auto is the engine's default: experts on the GPU on a fast link, kv-gpu only\n" +
			"where KV reads from the host cross a slow one. experts-gpu keeps the experts on\n" +
			"the device; kv-gpu keeps the KV there. Needs a c14 engine.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidMoEStrategies() },
		blocked: opencotiOnly("the MoE strategy"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return c.Fit.MoEStrategy })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidMoEStrategies())
			if err != nil {
				return err
			}
			fit(c).MoEStrategy = s
			return nil
		},
	},
	{
		name:  "moe-cache",
		path:  "fit.moe_cache",
		title: "MoE cache — keep a MoE model's hot experts in VRAM when they do not all fit",
		help: "auto is the engine's default: with one GPU it measures at load whether the\n" +
			"cache pays and makes one only if it does. off never makes one. A size in MiB\n" +
			"is a fixed cache (the total over the GPUs, and the only way to have one on two\n" +
			"or more). With a cache the experts in RAM are pinned memory, not page cache.\n" +
			"`xollama ps` shows what the engine decided. Needs a c14 r19 engine.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return append(xollama.MoECacheChoices(), "2048") },
		blocked: opencotiOnly("the MoE cache"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return c.Fit.MoECache })
		},
		set: func(c *xollama.Config, v string) error {
			s := open(v)
			if s != "" && !xollama.ValidMoECache(s) {
				return fmt.Errorf("want auto, off, a size in MiB or unset (got %q)", v)
			}
			fit(c).MoECache = s
			return nil
		},
	},
	{
		name:  "moe-cache-cpu-share",
		path:  "fit.moe_cache_cpu_share",
		title: "MoE cache CPU share (advanced) — the misses the CPU computes once the cache is full",
		help: "Unset is the engine's default, and the right answer almost always: it measures\n" +
			"each GPU's link at load, uploads every miss on a fast one, and on a slow one\n" +
			"computes a miss on the CPU unless the expert is used often enough to pay its\n" +
			"upload. A share from 0 to 1 fixes it instead: 0 uploads every miss, 1 computes\n" +
			"every miss on the CPU.",
		kind:    kindFloat,
		quiet:   true,
		blocked: moeCacheOn("the MoE cache CPU share"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return showFloatPtr(c.Fit.MoECacheCPUShare) })
		},
		set: func(c *xollama.Config, v string) error {
			if err := setFloatPtr(v, &fit(c).MoECacheCPUShare); err != nil {
				return err
			}
			if p := c.Fit.MoECacheCPUShare; p != nil && *p > 1 {
				return fmt.Errorf("want a share from 0 to 1 (got %q)", v)
			}
			return nil
		},
	},
	{
		name:  "moe-cache-warm-start",
		path:  "fit.moe_cache_warm_start",
		title: "MoE cache warm start — remember the hot experts from one load to the next",
		help: "on is the engine's default: when the model unloads the engine saves which\n" +
			"experts were hot, and the next load uploads them at once. off neither reads\n" +
			"nor writes the profile. To start over without turning it off, use\n" +
			"--forget-moe-profile.",
		kind:    kindTri,
		quiet:   true,
		blocked: moeCacheOn("the MoE cache warm start"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Fit != nil, func() string { return tri(c.Fit.MoECacheWarmStart) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &fit(c).MoECacheWarmStart) },
	},
	{
		name:  "admission-poolless",
		path:  "kv.admission_poolless",
		title: "Admission gate — refuse a request the KV cannot hold",
		help: "enforced refuses with a 429 before any prefill; warn admits it anyway; off lets\n" +
			"it queue for a slot. Unset is the engine's default: enforced on\n" +
			"c13, and from c14 enforced only for a model with PolyKV pools.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidAdmissionPoolless() },
		blocked: opencotiOnly("the admission gate"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return c.KV.AdmissionPoolless })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidAdmissionPoolless())
			if err != nil {
				return err
			}
			kv(c).AdmissionPoolless = s
			return nil
		},
	},
	{
		name:    "recurrent-state-type",
		path:    "tuning.recurrent_state_type",
		title:   "Recurrent state type — the per-session state of a hybrid model",
		help:    "bf16 is half the memory of f32, and a prompt's logits then depend slightly on the batch size; f32 matches stock llama.cpp. Unset is the engine's default: bf16, or f32 on macOS with the state on the CPU.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidRecurrentStateTypes() },
		blocked: opencotiOnly("Recurrent state type"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.RecurrentStateType })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidRecurrentStateTypes())
			if err != nil {
				return err
			}
			tuning(c).RecurrentStateType = s
			return nil
		},
	},
	{
		name:    "fa-quant-prompt",
		path:    "tuning.fa_quant_prompt",
		title:   "Prompts over a quantized KV — how they read the cache on CUDA",
		help:    "convert keeps an f16 ring, about 1 GB at 262144 cells, for the fastest prompts; in-place has no ring and prompts 1-11% slower; auto is the engine's default.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidFAQuantPrompts() },
		blocked: opencotiOnly("Prompts over a quantized KV"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.FAQuantPrompt })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidFAQuantPrompts())
			if err != nil {
				return err
			}
			tuning(c).FAQuantPrompt = s
			return nil
		},
	},
	{
		name:    "admission-on-error",
		path:    "tuning.admission_on_error",
		title:   "Admission on a failed check — when the gate cannot check capacity",
		help:    "admit lets the request through and logs a warning (the engine's default); deny refuses it with a 503.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidAdmissionOnError() },
		blocked: opencotiOnly("Admission on a failed check"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.AdmissionOnError })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidAdmissionOnError())
			if err != nil {
				return err
			}
			tuning(c).AdmissionOnError = s
			return nil
		},
	},
	{
		name:    "draft-kvarn",
		path:    "tuning.draft_kvarn",
		title:   "Drafter KVarN width — the draft model's cache",
		help:    "off gives the drafter a plain cache of its stated type (the engine's default); inherit copies the target's width, measured slower; or a width.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidDraftKVarN() },
		blocked: opencotiOnly("Drafter KVarN width"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.DraftKVarN })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidDraftKVarN())
			if err != nil {
				return err
			}
			tuning(c).DraftKVarN = s
			return nil
		},
	},
	{
		name:    "draft-type-k",
		path:    "tuning.draft_type_k",
		title:   "Drafter cache type K — the draft model's keys",
		help:    "--cache-type-k-draft. A KVarN width needs the same width on draft-type-v.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return nil },
		blocked: opencotiOnly("Drafter cache type K"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.DraftTypeK })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).DraftTypeK = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "draft-type-v",
		path:    "tuning.draft_type_v",
		title:   "Drafter cache type V — the draft model's values",
		help:    "--cache-type-v-draft. A KVarN width needs the same width on draft-type-k.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return nil },
		blocked: opencotiOnly("Drafter cache type V"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.DraftTypeV })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).DraftTypeV = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "kv-tail-type-k",
		path:    "tuning.tail_type_k",
		title:   "Tail cache type K — keys spilled to the host",
		help:    "--cache-type-k-tail. Unset is the engine's default.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return nil },
		blocked: opencotiOnly("Tail cache type K"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.TailTypeK })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).TailTypeK = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "kv-tail-type-v",
		path:    "tuning.tail_type_v",
		title:   "Tail cache type V — values spilled to the host",
		help:    "--cache-type-v-tail. Unset is the engine's default.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return nil },
		blocked: opencotiOnly("Tail cache type V"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.TailTypeV })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).TailTypeV = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "kv-tail-tokens",
		path:    "tuning.kv_tail_tokens",
		title:   "KV precision tail — newest tokens kept exact beside a quantized cache",
		help:    "--kv-tail-tokens: 0 off, auto (1024 per attention group), N, N,M,... per group, or full=N,swa=M. Unset is off.",
		kind:    kindOpenChoice,
		choices: func(*xollama.Config) []string { return []string{"auto", "512", "1024", "2048", "0"} },
		blocked: opencotiOnly("KV precision tail"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.KVTailTokens })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).KVTailTokens = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "kv-tail-type",
		path:    "tuning.kv_tail_type",
		title:   "KV precision tail type",
		help:    "--kv-tail-type: f16 or bf16. Unset is the engine's (bf16, f16 on KVarN).",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidKVTailTypes() },
		blocked: opencotiOnly("KV precision tail type"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return c.Tuning.KVTailType })
		},
		set: func(c *xollama.Config, v string) error {
			tuning(c).KVTailType = strings.TrimSpace(v)
			return nil
		},
	},
	{
		name:    "kvarn-stage-window",
		path:    "tuning.stage_window",
		title:   "KVarN stage window — exact F16 window per sequence",
		help:    "Unset is automatic: every query row attends at least 128 exact tokens.",
		kind:    kindInt,
		unit:    "128-token groups",
		blocked: opencotiOnly("KVarN stage window"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return showInt(c.Tuning.StageWindow) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &tuning(c).StageWindow) },
	},
	{
		name:    "slot-initial-ctx",
		path:    "tuning.slot_initial_ctx",
		title:   "Initial slot size — cells a sequence starts with",
		help:    "Unset allocates all of them; a number starts there and grows on demand.",
		kind:    kindInt,
		unit:    "cells",
		blocked: opencotiOnly("Initial slot size"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return showInt(c.Tuning.SlotInitialCtx) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &tuning(c).SlotInitialCtx) },
	},
	{
		name:    "slot-shrink-idle-ms",
		path:    "tuning.slot_shrink_idle_ms",
		title:   "Slot shrink — after how long idle a grown slot shrinks back",
		help:    "Needs slot-initial-ctx. Unset never shrinks.",
		kind:    kindInt,
		unit:    "ms",
		blocked: opencotiOnly("Slot shrink"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Tuning != nil, func() string { return showInt(c.Tuning.SlotShrinkIdleMs) })
		},
		set: func(c *xollama.Config, v string) error { return setInt(v, &tuning(c).SlotShrinkIdleMs) },
	},
	{
		name:    "elastic-alloc-ttl",
		path:    "tuning.elastic_alloc_ttl",
		title:   "Session booking TTL — how long an idle session keeps its context",
		help:    "Seconds; the engine's default is 300. 0 books per request; -1 keeps it until the session is closed.",
		kind:    kindInt,
		unit:    "seconds",
		blocked: opencotiOnly("The session booking TTL"),
		get: func(c *xollama.Config) string {
			if c.Tuning == nil || c.Tuning.ElasticAllocTTL == nil {
				return ""
			}
			return strconv.Itoa(*c.Tuning.ElasticAllocTTL)
		},
		set: func(c *xollama.Config, v string) error {
			s := strings.TrimSpace(v)
			switch strings.ToLower(s) {
			case "", "unset", "clear", "default", "none":
				tuning(c).ElasticAllocTTL = nil
				return nil
			}
			n, err := strconv.Atoi(s)
			if err != nil {
				return fmt.Errorf("want seconds, 0, -1 or unset (got %q)", v)
			}
			tuning(c).ElasticAllocTTL = &n
			return nil
		},
	},
	{
		name:    "gpu-share-weight",
		path:    "tuning.gpu_share_weight",
		title:   "GPU share — compute weight against other engines on this GPU",
		help:    "A ratio; the engine's default is 1.0.",
		kind:    kindFloat,
		blocked: opencotiOnly("The GPU share"),
		get: func(c *xollama.Config) string {
			if c.Tuning == nil || c.Tuning.GPUShareWeight == 0 {
				return ""
			}
			return strconv.FormatFloat(c.Tuning.GPUShareWeight, 'f', -1, 64)
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &tuning(c).GPUShareWeight) },
	},
	{
		name:  "vulkan-matvec-tune",
		path:  "kv.vulkan_matvec_tune",
		title: "Vulkan mat-vec tuning — time the decode kernel on this GPU",
		help: "on times the decode mat-vec variants on the first decode steps and keeps the\n" +
			"pick beside the pipeline cache, for a longer first boot. off is the engine's\n" +
			"default: a fixed rule, nothing benchmarked. Vulkan only; needs a c14 engine.",
		kind:    kindTri,
		blocked: opencotiOnly("Vulkan mat-vec tuning"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.KV != nil, func() string { return tri(c.KV.VulkanMatvecTune) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &kv(c).VulkanMatvecTune) },
	},
	{
		name:  "loop-passes",
		path:  "loop.passes",
		title: "Loop passes — how many times a looped-core adapter runs the core layers",
		help: "Only for a model whose ADAPTER is a looped-core adapter (OmnimergeLoop,\n" +
			"Looped-Qwen3.8); a LoRA ignores it. 1..8: 1 is the base model, bit for bit,\n" +
			"and each pass past it costs decode speed and its own KV and recurrent state.\n" +
			"Unset is the adapter's own default (3). Taken at load: a change reloads.",
		kind:    kindInt,
		unit:    "passes",
		blocked: opencotiOnly("A looped-core adapter"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Loop != nil, func() string { return showInt(c.Loop.Passes) })
		},
		set: func(c *xollama.Config, v string) error {
			if err := setInt(v, &loop(c).Passes); err != nil {
				return err
			}
			if n := c.Loop.Passes; n < 0 || n > xollama.MaxLoopPasses {
				return fmt.Errorf("want 1..%d, or unset for the adapter's own (got %d)", xollama.MaxLoopPasses, n)
			}
			return nil
		},
	},
	{
		name:  "loop-cd-omega",
		path:  "loop.cd_omega",
		title: "LoopCD omega — how far the last pass is pushed past its reference",
		help: "LoopCD-Hidden for a looped-core adapter; 0 turns it off. Unset is the\n" +
			"engine's default: 0.15 at 3 passes or more, else 0.",
		kind:    kindFloat,
		blocked: opencotiOnly("A looped-core adapter"),
		get: func(c *xollama.Config) string {
			if c.Loop == nil || c.Loop.CDOmega == nil {
				return ""
			}
			return strconv.FormatFloat(*c.Loop.CDOmega, 'f', -1, 64)
		},
		set: func(c *xollama.Config, v string) error { return setFloatPtr(v, &loop(c).CDOmega) },
	},
	{
		name:  "loop-cd-ref",
		path:  "loop.cd_ref",
		title: "LoopCD reference pass for a looped-core adapter",
		help: "prev (the engine's default) compares with the pass before the last; first\n" +
			"with pass 0.",
		kind:    kindChoice,
		choices: func(*xollama.Config) []string { return xollama.ValidLoopCDRefs() },
		blocked: opencotiOnly("A looped-core adapter"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Loop != nil, func() string { return c.Loop.CDRef })
		},
		set: func(c *xollama.Config, v string) error {
			s, err := choice(v, xollama.ValidLoopCDRefs())
			if err != nil {
				return err
			}
			loop(c).CDRef = s
			return nil
		},
	},
	{
		name:  "experts",
		path:  "experts.count",
		title: "Routed experts per token — a MoE model's expert count",
		help: "Runs this many routed experts per token instead of the model's own top-K\n" +
			"(1..the model's expert count). More can lift quality at some decode speed,\n" +
			"fewer is faster and costs quality. Unset is the model's own routing, bit for\n" +
			"bit. Exclusive with --experts-add. MoE models only; needs an r31 engine.",
		kind:    kindInt,
		unit:    "experts",
		blocked: opencotiOnly("A changed expert count"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showInt(c.Experts.Count) })
		},
		set: func(c *xollama.Config, v string) error {
			if err := setInt(v, &experts(c).Count); err != nil {
				return err
			}
			if c.Experts.Count < 0 {
				return fmt.Errorf("want 1 or more, or unset for the model's own (got %d)", c.Experts.Count)
			}
			if c.Experts.Count > 0 {
				c.Experts.Add = 0
			}
			return nil
		},
	},
	{
		name:  "experts-add",
		path:  "experts.add",
		title: "Experts added on top of the model's own top-K",
		help: "The model's own count plus this many, within its expert count. Exclusive\n" +
			"with --experts. Unset adds none.",
		kind:    kindInt,
		unit:    "experts",
		blocked: opencotiOnly("A changed expert count"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showInt(c.Experts.Add) })
		},
		set: func(c *xollama.Config, v string) error {
			if err := setInt(v, &experts(c).Add); err != nil {
				return err
			}
			if c.Experts.Add < 0 {
				return fmt.Errorf("want 1 or more, or unset (got %d)", c.Experts.Add)
			}
			if c.Experts.Add > 0 {
				c.Experts.Count = 0
			}
			return nil
		},
	},
	{
		name:  "expert-norm",
		path:  "experts.norm",
		title: "How the kept experts' weights are normalized",
		help: "token is the model's own normalization over its native top-K; renorm sums the\n" +
			"kept weights to 1 (every engine before r31); global:ALPHA is renorm scaled by\n" +
			"ALPHA, 0 < ALPHA <= 4. Unset is the engine's choice: token, or renorm for a\n" +
			"model that softmaxes its selected weights (which refuses token).",
		kind:    kindText,
		quiet:   true,
		blocked: expertsCounted("Expert normalization"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return c.Experts.Norm })
		},
		set: func(c *xollama.Config, v string) error {
			if err := setText(v, &experts(c).Norm); err != nil {
				return err
			}
			if c.Experts.Norm == "" {
				return nil
			}
			return xollama.ParseExpertNorm(c.Experts.Norm)
		},
	},
	{
		name:  "expert-decay",
		path:  "experts.decay",
		title: "Fade the experts above the model's own count",
		help: "on (the engine's default) fades their weight linearly from 0.99 down to\n" +
			"--expert-decay-end; off runs them at full weight.",
		kind:    kindTri,
		quiet:   true,
		blocked: expertsCounted("The expert fade"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return tri(c.Experts.Decay) })
		},
		set: func(c *xollama.Config, v string) error { return setTri(v, &experts(c).Decay) },
	},
	{
		name:    "expert-decay-end",
		path:    "experts.decay_end",
		title:   "Where the expert fade ends",
		help:    "The weight of the last added expert, 0 < D < 0.99. Unset is the engine's 0.50.",
		kind:    kindFloat,
		quiet:   true,
		blocked: expertsCounted("The expert fade"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showFloat(c.Experts.DecayEnd) })
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &experts(c).DecayEnd) },
	},
	{
		name:  "expert-threshold",
		path:  "experts.threshold",
		title: "Adaptive expert count — keep the experts above this share",
		help: "0 < T <= 10: an expert is kept when its weight is above T times the weight at\n" +
			"rank N/2; T above 1 also prunes. Needs a count of 2 or more. Unset is a fixed\n" +
			"count.",
		kind:    kindFloat,
		quiet:   true,
		blocked: expertsCounted("An adaptive expert count"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showFloat(c.Experts.Threshold) })
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &experts(c).Threshold) },
	},
	{
		name:  "expert-layer-start",
		path:  "experts.layer_start",
		title: "First layer the changed expert count applies to",
		help: "A fraction in (0, 1) of the model's layers, or a layer index from 1. Unset is\n" +
			"the first layer.",
		kind:    kindFloat,
		quiet:   true,
		blocked: expertsCounted("An expert layer range"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showFloat(c.Experts.LayerStart) })
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &experts(c).LayerStart) },
	},
	{
		name:  "expert-layer-end",
		path:  "experts.layer_end",
		title: "Last layer the changed expert count applies to",
		help: "A fraction in (0, 1) of the model's layers, or a layer index from 1 (so 1 is\n" +
			"layer 1, not the whole model). Unset is the last layer.",
		kind:    kindFloat,
		quiet:   true,
		blocked: expertsCounted("An expert layer range"),
		get: func(c *xollama.Config) string {
			return orEmpty(c.Experts != nil, func() string { return showFloat(c.Experts.LayerEnd) })
		},
		set: func(c *xollama.Config, v string) error { return setFloat(v, &experts(c).LayerEnd) },
	},
	{
		name:  "cpu-tensors",
		path:  "placement.cpu_tensors",
		title: "Tensors kept in host memory — tensor-name patterns, comma separated",
		help: "Each pattern is a regular expression over tensor names; the matching tensors\n" +
			"stay in host memory (--override-tensor <pattern>=CPU) on stock llama.cpp and\n" +
			"llama.cpp runners, and the eviction estimate does not count them as VRAM.\n" +
			"T-Qwen4's per-layer table is per_layer_token_embd. opencoti places tensors\n" +
			"itself, so a load it serves refuses a placement. Unset keeps every tensor\n" +
			"where the engine puts it.",
		kind:      kindText,
		modelOnly: true,
		blocked: func(c *xollama.Config) string {
			if c.Engine == xollama.EngineOpencoti {
				return "opencoti places tensors itself"
			}
			return ""
		},
		get: func(c *xollama.Config) string {
			return orEmpty(c.Placement != nil, func() string { return strings.Join(c.Placement.CPUTensors, ",") })
		},
		set: func(c *xollama.Config, v string) error {
			c.Placement = nil
			if list := splitAnswer(v); len(list) > 0 {
				c.Placement = &xollama.Placement{CPUTensors: list}
			}
			return nil
		},
	},
	{
		name:  "runner-settings",
		path:  "runner_settings",
		title: "llama.cpp runner settings — NAME=VALUE, comma separated",
		help: "The settings the runner's operator approved when adding it (xollama runners\n" +
			"add --model-setting; `xollama runners` lists them): a bool, a whole number in\n" +
			"its range or one of its words, checked at load. Never a flag of the runner by\n" +
			"itself: a model is pulled and run unread. Only for a model whose engine is a\n" +
			"llama.cpp runner.",
		kind:      kindText,
		modelOnly: true,
		quiet:     true,
		blocked: func(c *xollama.Config) string {
			if !xollama.IsCustomEngine(c.Engine) {
				return "runner settings need the engine to be a llama.cpp runner"
			}
			return ""
		},
		get: func(c *xollama.Config) string {
			parts := make([]string, 0, len(c.RunnerSettings))
			for _, k := range c.SortedRunnerSettings() {
				parts = append(parts, k+"="+c.RunnerSettings[k])
			}
			return strings.Join(parts, ",")
		},
		set: func(c *xollama.Config, v string) error {
			c.RunnerSettings = nil
			for _, kv := range splitAnswer(v) {
				k, val, ok := strings.Cut(kv, "=")
				if !ok || strings.TrimSpace(k) == "" {
					return fmt.Errorf("runner setting %q: want NAME=VALUE", kv)
				}
				if c.RunnerSettings == nil {
					c.RunnerSettings = map[string]string{}
				}
				c.RunnerSettings[strings.TrimSpace(k)] = strings.TrimSpace(val)
			}
			return nil
		},
	},
}

// splitAnswer reads a comma-separated answer, case kept (tensor patterns and
// a runner's words are case-sensitive); "" and the clearing words give none.
func splitAnswer(v string) []string {
	if open(v) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// orEmpty keeps every get func a one-liner without a nil check per field; a
// sub-struct that is absent states nothing, which is "".
func orEmpty(present bool, f func() string) string {
	if !present {
		return ""
	}
	return f()
}

func fieldByName(name string) (field, bool) {
	for _, f := range fields {
		if f.name == name {
			return f, true
		}
	}
	return field{}, false
}

// scopeOf is what a bare flag asks about. A head expands to its group, so
// `--dca` asks the DCA questions; anything else asks itself and whatever it is
// only meaningful beside.
func scopeOf(name string) []string {
	f, ok := fieldByName(name)
	if !ok {
		return nil
	}
	if f.head {
		return f.group
	}
	out := []string{name}
	for _, w := range f.with {
		if !contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

func contains(s []string, v string) bool {
	for _, e := range s {
		if e == v {
			return true
		}
	}
	return false
}

// FallbackEnvVars returns the environment variables the settings fall through
// to, in table order and without repeats, so `xollama tweak --help` can list
// exactly the ones a model's own answers override.
//
// It takes the map rather than importing envconfig so that the names cannot be
// invented here: a variable this table names that envconfig does not declare is
// dropped, and one that envconfig renames stops being listed rather than being
// listed wrongly. TestEveryNamedFallbackIsARealEnvironmentVariable holds the
// other direction.
func FallbackEnvVars[V any](all map[string]V) []V {
	var out []V
	seen := map[string]bool{}
	for _, f := range fields {
		if f.env == "" || seen[f.env] {
			continue
		}
		seen[f.env] = true
		if v, ok := all[f.env]; ok {
			out = append(out, v)
		}
	}
	return out
}

// SettingRows renders a config as path/value pairs in table order, for a
// caller that wants to DISPLAY one -- `xollama show`.
//
// It is here rather than in the display code so that a setting appears in
// `show` the moment it appears in the table, in the same order and under the
// same name the wizard and the flags use. A model states few of these, so
// unstated settings are omitted entirely rather than listed as empty.
func SettingRows(cfg *xollama.Config) [][2]string {
	if cfg == nil {
		return nil
	}
	return statedFields(cfg)
}
