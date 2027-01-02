package envconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// xollama-hook: default-port — see docs/xollama/default-port.mdx
//
// DefaultPort is the port xollama listens on, and the one its own CLI dials
// when OLLAMA_HOST says nothing. Upstream uses 11434; xollama deliberately
// does not.
//
// The reason is the fork's own premise. Every claim this repo makes about the
// opencoti engine is an A/B against vanilla ollama, and an A/B needs both
// servers up on one machine at one time. Sharing 11434 makes that impossible:
// whichever starts second fails to bind, and the measurement becomes a
// before-and-after across a restart instead of a comparison.
//
// 22434 specifically: 11434 is registered to "ollama" in the IANA service-name
// registry, and the whole 22400-22499 block is unassigned, so this takes
// nothing from anyone. It is also 11434 doubled, which is the only mnemonic
// anybody needs.
//
// This does not weaken "off means off". That rule is about inference
// behaviour being byte-identical with XOLLAMA_ENGINE=llamacpp -- the port a
// server binds changes no token it produces, and being able to run the two
// side by side is what makes the comparison honest in the first place.
// OLLAMA_HOST overrides this exactly as it does upstream.
const DefaultPort = "22434"

// Host returns the scheme and host. Host can be configured via the OLLAMA_HOST environment variable.
// Default is scheme "http" and host "127.0.0.1:22434"
func Host() *url.URL {
	defaultPort := DefaultPort

	// The outer TrimSpace is upstream's and still matters: trimVar strips the
	// quotes, and a value like `" 1.2.3.4 "` has spaces left inside them.
	s := strings.TrimSpace(XollamaOnly("OLLAMA_HOST"))
	scheme, hostport, ok := strings.Cut(s, "://")
	switch {
	case !ok:
		scheme, hostport = "http", s
		if s == "ollama.com" {
			scheme, hostport = "https", "ollama.com:443"
		}
	case scheme == "http":
		defaultPort = "80"
	case scheme == "https":
		defaultPort = "443"
	}

	hostport, path, _ := strings.Cut(hostport, "/")
	host, port, err := net.SplitHostPort(hostport)
	if err != nil {
		host, port = "127.0.0.1", defaultPort
		if ip := net.ParseIP(strings.Trim(hostport, "[]")); ip != nil {
			host = ip.String()
		} else if hostport != "" {
			host = hostport
		}
	}

	if n, err := strconv.ParseInt(port, 10, 32); err != nil || n > 65535 || n < 0 {
		slog.Warn("invalid port, using default", "port", port, "default", defaultPort)
		port = defaultPort
	}

	return &url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(host, port),
		Path:   path,
	}
}

// ConnectableHost returns Host() with unspecified bind addresses (0.0.0.0, ::)
// replaced by the corresponding loopback address (127.0.0.1, ::1).
// Unspecified addresses are valid for binding a server socket but not for
// connecting as a client, which fails on Windows.
func ConnectableHost() *url.URL {
	u := Host()
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return u
	}

	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		if ip.To4() != nil {
			host = "127.0.0.1"
		} else {
			host = "::1"
		}
		u.Host = net.JoinHostPort(host, port)
	}

	return u
}

// AllowedOrigins returns a list of allowed origins. AllowedOrigins can be configured via the OLLAMA_ORIGINS environment variable.
func AllowedOrigins() (origins []string) {
	if s := Var("OLLAMA_ORIGINS"); s != "" {
		origins = strings.Split(s, ",")
	}

	for _, origin := range []string{"localhost", "127.0.0.1", "0.0.0.0"} {
		origins = append(origins,
			fmt.Sprintf("http://%s", origin),
			fmt.Sprintf("https://%s", origin),
			fmt.Sprintf("http://%s", net.JoinHostPort(origin, "*")),
			fmt.Sprintf("https://%s", net.JoinHostPort(origin, "*")),
		)
	}

	origins = append(origins,
		"app://*",
		"file://*",
		"tauri://*",
		"vscode-webview://*",
		"vscode-file://*",
	)

	return origins
}

// Models returns the path to the models directory. Models directory can be configured via the OLLAMA_MODELS environment variable.
// Default is $HOME/.ollama/models
func Models() string {
	if s := Var("OLLAMA_MODELS"); s != "" {
		return s
	}

	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	return filepath.Join(home, ".ollama", "models")
}

// KeepAlive returns the duration that models stay loaded in memory. KeepAlive can be configured via the OLLAMA_KEEP_ALIVE environment variable.
// Negative values are treated as infinite. Zero is treated as no keep alive.
// Default is 5 minutes.
func KeepAlive() (keepAlive time.Duration) {
	keepAlive = 5 * time.Minute
	if s := Var("OLLAMA_KEEP_ALIVE"); s != "" {
		if d, err := time.ParseDuration(s); err == nil {
			keepAlive = d
		} else if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			keepAlive = time.Duration(n) * time.Second
		}
	}

	if keepAlive < 0 {
		return time.Duration(math.MaxInt64)
	}

	return keepAlive
}

// LoadTimeout returns the duration for stall detection during model loads. LoadTimeout can be configured via the OLLAMA_LOAD_TIMEOUT environment variable.
// Zero or Negative values are treated as infinite.
// Default is 5 minutes.
func LoadTimeout() (loadTimeout time.Duration) {
	loadTimeout = 5 * time.Minute
	if s := Var("OLLAMA_LOAD_TIMEOUT"); s != "" {
		if d, err := time.ParseDuration(s); err == nil {
			loadTimeout = d
		} else if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			loadTimeout = time.Duration(n) * time.Second
		}
	}

	if loadTimeout <= 0 {
		return time.Duration(math.MaxInt64)
	}

	return loadTimeout
}

func Remotes() []string {
	var r []string
	raw := strings.TrimSpace(Var("OLLAMA_REMOTES"))
	if raw == "" {
		r = []string{"ollama.com"}
	} else {
		r = strings.Split(raw, ",")
	}
	return r
}

func BoolWithDefault(k string) func(defaultValue bool) bool {
	return func(defaultValue bool) bool {
		if s := Var(k); s != "" {
			b, err := strconv.ParseBool(s)
			if err != nil {
				return true
			}

			return b
		}

		return defaultValue
	}
}

func Bool(k string) func() bool {
	withDefault := BoolWithDefault(k)
	return func() bool {
		return withDefault(false)
	}
}

// LogLevel returns the log level for the application.
// Values are 0 or false INFO (Default), 1 or true DEBUG, 2 TRACE
func LogLevel() slog.Level {
	level := slog.LevelInfo
	if s := Var("OLLAMA_DEBUG"); s != "" {
		if b, _ := strconv.ParseBool(s); b {
			level = slog.LevelDebug
		} else if i, _ := strconv.ParseInt(s, 10, 64); i != 0 {
			level = slog.Level(i * -4)
		}
	}

	return level
}

var (
	// FlashAttention enables the experimental flash attention feature.
	FlashAttention = BoolWithDefault("OLLAMA_FLASH_ATTENTION")
	// GoTemplate enables Modelfile TEMPLATE rendering when a model has one.
	GoTemplate = BoolWithDefault("OLLAMA_GO_TEMPLATE")
	// DebugLogRequests logs inference requests to disk for replay/debugging.
	DebugLogRequests = Bool("OLLAMA_DEBUG_LOG_REQUESTS")
	// KvCacheType is the quantization type for the K/V cache.
	KvCacheType = String("OLLAMA_KV_CACHE_TYPE")
	// KvCacheDir selects the MLX persistent conversation-cache directory.
	KvCacheDir = String("OLLAMA_KV_CACHE_DIR")
	// KvCacheDiskSize sets bytes or a percentage of total disk capacity; zero disables persistence.
	KvCacheDiskSize = String("OLLAMA_KV_CACHE_DISK_SIZE")
	// KvCacheDiskTTL bounds how long an unused disk checkpoint is retained.
	KvCacheDiskTTL = String("OLLAMA_KV_CACHE_DISK_TTL")
	// KvCachePolicy selects balanced, lean or warm idle-memory retention.
	KvCachePolicy = String("OLLAMA_KV_CACHE_POLICY")
	// NoHistory disables readline history.
	NoHistory = Bool("OLLAMA_NOHISTORY")
	// NoPrune disables automatic model-blob and KV-cache cleanup.
	NoPrune = Bool("OLLAMA_NOPRUNE")
	// SchedSpread allows scheduling models across all GPUs.
	SchedSpread = Bool("OLLAMA_SCHED_SPREAD")
	// ContextLength sets the default context length
	ContextLength = Uint("OLLAMA_CONTEXT_LENGTH", 0)
	// Auth enables authentication between the Ollama client and server
	UseAuth = Bool("OLLAMA_AUTH")
	// EnableVulkan controls Vulkan backend discovery.
	EnableVulkan = BoolWithDefault("OLLAMA_VULKAN")
	// EnableIntegratedGPU controls whether integrated GPUs may be selected.
	EnableIntegratedGPU = BoolWithDefault("OLLAMA_IGPU_ENABLE")
	// NoCloudEnv checks the OLLAMA_NO_CLOUD environment variable.
	NoCloudEnv = Bool("OLLAMA_NO_CLOUD")
	// CreateRemote forces model creation through the server API even when the server is local.
	CreateRemote = Bool("OLLAMA_CREATE_REMOTE")
)

func String(s string) func() string {
	return func() string {
		return Var(s)
	}
}

var (
	// Engine selects the inference engine for GGML loads: "auto" (the
	// default), "opencoti" or "llamacpp". It has no OLLAMA_ equivalent --
	// upstream has one engine -- so it lives only in the xollama namespace.
	// See docs/features/engine-opencoti-llamafile.md.
	Engine = String("XOLLAMA_ENGINE")
	// EnginePath pins an exact opencoti-llamafile artifact instead of
	// searching the install directories. A path that does not exist is an
	// error rather than a reason to keep looking.
	EnginePath = String("XOLLAMA_ENGINE_PATH")
	// EngineFallback opts in to retrying a failed opencoti load on stock
	// llama.cpp. Off by default: a silent downgrade hides that the engine
	// could not serve the model at all.
	EngineFallback = Bool("XOLLAMA_ENGINE_FALLBACK")
	// EngineArgs are extra llama-server arguments, appended verbatim to the
	// end of the engine command line. The escape hatch for engine flags with
	// no LLAMA_ARG_* twin -- `--override-kv` above all. Operator-side only:
	// this is never read from a model, because a model that could append to
	// llama-server's argv could act on the machine that pulled it. Flags the
	// scheduler's memory accounting and process handling depend on are refused
	// by name rather than silently allowed to break it; see llm/engine_args.go.
	EngineArgs = String("XOLLAMA_ENGINE_ARGS")
	// SessionAffinity asks the engine to send a conversation back to the slot
	// that already holds its KV, instead of letting the engine choose a slot
	// by its own heuristics. On by default -- returning to your own cache is
	// what a caller already expects when it sets cache_prompt.
	//
	// Only the opencoti engine has session affinity; on stock llama.cpp the
	// setting is inert and nothing is sent, so the off path stays upstream's.
	// A model's xollama.json overrides this for that model.
	SessionAffinity = func() bool { return BoolWithDefault("XOLLAMA_SESSION_AFFINITY")(true) }
	// CouncilHosts are the servers a council role may be served on
	// (council.<role>.host), as host names or host:port, comma separated; "*"
	// allows any. Empty allows none. Operator-side only: a council model can be
	// pulled, and the host it names receives every conversation it serves.
	CouncilHosts = String("XOLLAMA_COUNCIL_HOSTS")
	// MediaDefaults names the server's default media model per kind, as
	// kind=model pairs, comma separated: image (generation and edit),
	// image_generation, image_edit, transcription (stt), speech (tts), video.
	// A media request that names no model gets it, and /v1/models marks it,
	// so a client choosing among several models of a kind has the operator's
	// answer instead of a guess.
	MediaDefaults = String("XOLLAMA_MEDIA_DEFAULTS")
	// MediaHosts are the private hosts the engine may load a URL from (an
	// image to edit, a chat image), comma separated: a name, name:port,
	// address, address:port or CIDR; "*" allows every private address.
	// Empty allows none: since opencoti c15 the engine loads public URLs only,
	// and on Linux an engine without a GPU loads none at all.
	MediaHosts = String("XOLLAMA_MEDIA_HOSTS")
	// PreloadModels are loaded when the server starts, comma separated, text
	// and media models alike (preload hook, server/xollama_preload.go). How
	// long each stays is its own keep_alive, never this list's.
	PreloadModels = String("XOLLAMA_PRELOAD_MODELS")
	// MaxLoadedImageModels, MaxLoadedSpeechModels,
	// MaxLoadedTranscriptionModels, MaxLoadedVideoModels and
	// MaxLoadedSFXModels cap the media
	// engines of each kind, apart from OLLAMA_MAX_LOADED_MODELS: at the cap a
	// load unloads an engine of its own kind. Unset is one; 0 puts the kind
	// back in the OLLAMA_MAX_LOADED_MODELS pool.
	MaxLoadedImageModels         = Uint("XOLLAMA_MAX_LOADED_IMAGE_MODELS", 1)
	MaxLoadedSpeechModels        = Uint("XOLLAMA_MAX_LOADED_SPEECH_MODELS", 1)
	MaxLoadedTranscriptionModels = Uint("XOLLAMA_MAX_LOADED_TRANSCRIPTION_MODELS", 1)
	MaxLoadedVideoModels         = Uint("XOLLAMA_MAX_LOADED_VIDEO_MODELS", 1)
	MaxLoadedSFXModels           = Uint("XOLLAMA_MAX_LOADED_SFX_MODELS", 1)
	// MaxLoadedDecisionModels is the same cap for decision models, read only
	// off XOLLAMA_ENGINE=llamacpp.
	MaxLoadedDecisionModels = Uint("XOLLAMA_MAX_LOADED_DECISION_MODELS", 1)
	// SessionPool opts in to sharing one physical copy of a common prefix --
	// a system prompt and tool definitions -- between the conversations of a
	// model, instead of one copy each. Off by default: it changes how KV is
	// allocated, and a server-wide default is the wrong place to decide that.
	SessionPool = Bool("XOLLAMA_SESSION_POOL")
	// KCacheType and VCacheType set the KV cache types separately, which
	// OLLAMA_KV_CACHE_TYPE cannot: it is one string written into both halves.
	// Either one that is set overrides it for that half only, so
	// OLLAMA_KV_CACHE_TYPE stays the server default and these are the
	// exception.
	//
	// Keys and values are not equally sensitive to quantisation -- keys cost
	// more quality -- so a wider K than V is the usual recipe and upstream has
	// no way to write it down.
	KCacheType = String("XOLLAMA_K_CACHE_TYPE")
	VCacheType = String("XOLLAMA_V_CACHE_TYPE")
	// KCacheTypeSWA and VCacheTypeSWA set the types for the short-window half
	// of a sliding-window model, which is a separate cache from the global one
	// and is most of the cost on those models. They need an engine that has
	// that flag; stock llama.cpp does not, and a load asking for one there is
	// refused rather than started without it.
	// UpdateFeed redirects where the desktop app looks for updates, for a
	// private mirror or a test. Empty means the fork's own GitHub releases;
	// see app/updater/fork.go. Never upstream's endpoint -- a fork that
	// follows ollama.com updates itself into stock ollama.
	UpdateFeed = String("XOLLAMA_UPDATE_FEED")
	// UpdatePrerelease lets the app take a release marked pre-release. The
	// release job publishes every release that way, so the default of false
	// means "update when a build is promoted", not "update when CI finishes".
	UpdatePrerelease = Bool("XOLLAMA_UPDATE_PRERELEASE")

	KCacheTypeSWA = String("XOLLAMA_K_CACHE_TYPE_SWA")
	VCacheTypeSWA = String("XOLLAMA_V_CACHE_TYPE_SWA")
	// DynamicSlots lets the number of concurrent requests grow with demand
	// instead of being reserved up front. On by default: reserving
	// OLLAMA_NUM_PARALLEL slots' worth of KV whether or not anyone uses them
	// is the thing this exists to stop, and a default that has to be switched
	// on is a default nobody finds.
	//
	// Needs an engine that can park and admit slots; on stock llama.cpp it is
	// inert and nothing is passed.
	DynamicSlots = func() bool { return BoolWithDefault("XOLLAMA_DYNAMIC_SLOTS")(true) }
	// Parallel is how many slots a load on the opencoti engine starts with and
	// never drops below. It replaces OLLAMA_NUM_PARALLEL there: that variable
	// is shared with any stock ollama on the machine, sized for an engine that
	// reserves a KV copy per slot, and would decide opencoti's floor by
	// accident. Zero means one. On stock llama.cpp OLLAMA_NUM_PARALLEL stays
	// in force, as upstream has it. A model's slots.live wins over both.
	Parallel = Uint("XOLLAMA_PARALLEL", 0)
	// MaxParallel caps how far the number of live slots may grow. Zero picks
	// defaultMaxParallel (llm/engine_launch.go), never below Parallel; equal to
	// Parallel makes the slots static.
	MaxParallel = Uint("XOLLAMA_MAX_PARALLEL", 0)
	// SlotsTPSFloor is the per-slot decode rate to protect: another slot is not
	// admitted if the projected rate would fall below it. Zero leaves the
	// engine admitting on memory headroom alone.
	SlotsTPSFloor = String("XOLLAMA_SLOTS_TPS_FLOOR")
	// SlotsVRAMReserve is the free VRAM in MiB that must remain before another
	// slot is admitted, so a co-resident process is not squeezed out.
	SlotsVRAMReserve = Uint("XOLLAMA_SLOTS_VRAM_RESERVE", 0)
	// DCA lets a model be served past the context length it was trained on, by
	// routing the full-attention layers through chunked positions so no
	// query-key distance exceeds the trained window.
	//
	// Off by default, and it has to be. Most architectures have no chunked
	// route at all, and even on the ones that do it is a quality trade that
	// nobody should be opted into by upgrading.
	//
	// Needs an engine with the route; on stock llama.cpp a load that asks for
	// it is refused rather than started without it.
	DCA = Bool("XOLLAMA_DCA")
	// DCAChunkSize is the chunk length in tokens. Zero means auto, which is the
	// model's own pretrain window and is almost always the right answer.
	DCAChunkSize = Uint("XOLLAMA_DCA_CHUNK_SIZE", 0)
	// PolyKVMaxPools is how many shared prefix pools a model may hold at once.
	// Zero leaves it to the model, which gets a small default when it asks for
	// pooling and names no number.
	//
	// Each pool reserves a sequence id for the life of the runner, and on a
	// sliding-window model that costs a window exactly as a slot does, so this
	// is sized by distinct system prompts rather than by conversations.
	PolyKVMaxPools = Uint("XOLLAMA_POLYKV_MAX_POOLS", 0)
	// PolyKVClientPools is how many pool seats a model keeps for a client's
	// own pools when its config names none (session.client_pools).
	PolyKVClientPools = Uint("XOLLAMA_POLYKV_CLIENT_POOLS", 0)
	// SWASeqBudget sizes a sliding-window model's short cache for this many
	// sequences instead of for every slot and pool it could open.
	//
	// Zero, the default, reserves one window per sequence, which is the safe
	// answer. It is worth setting only where the sequence count is large: at a
	// ceiling of a few it saves little and risks running the pool out under
	// sustained full-window load.
	SWASeqBudget = Uint("XOLLAMA_SWA_SEQ_BUDGET", 0)

	LLMLibrary = String("OLLAMA_LLM_LIBRARY")
	Editor     = String("OLLAMA_EDITOR")

	CudaVisibleDevices    = String("CUDA_VISIBLE_DEVICES")
	HipVisibleDevices     = String("HIP_VISIBLE_DEVICES")
	RocrVisibleDevices    = String("ROCR_VISIBLE_DEVICES")
	VkVisibleDevices      = String("GGML_VK_VISIBLE_DEVICES")
	GpuDeviceOrdinal      = String("GPU_DEVICE_ORDINAL")
	HsaOverrideGfxVersion = String("HSA_OVERRIDE_GFX_VERSION")
)

func Uint(key string, defaultValue uint) func() uint {
	return func() uint {
		if s := Var(key); s != "" {
			if n, err := strconv.ParseUint(s, 10, 64); err != nil {
				slog.Warn("invalid environment variable, using default", "key", key, "value", s, "default", defaultValue)
			} else {
				return uint(n)
			}
		}

		return defaultValue
	}
}

var (
	// NumParallel sets the number of parallel model requests. Zero selects the backend default. NumParallel can be configured via the OLLAMA_NUM_PARALLEL environment variable.
	NumParallel = Uint("OLLAMA_NUM_PARALLEL", 0)
	// MaxRunners sets the maximum number of loaded models. MaxRunners can be configured via the OLLAMA_MAX_LOADED_MODELS environment variable.
	MaxRunners = Uint("OLLAMA_MAX_LOADED_MODELS", 0)
	// MaxQueue sets the maximum number of queued requests. MaxQueue can be configured via the OLLAMA_MAX_QUEUE environment variable.
	MaxQueue = Uint("OLLAMA_MAX_QUEUE", 512)
	// MaxTransferStreams caps the number of simultaneous body-bearing
	// transfers during safetensors model pulls/pushes, keeping slower
	// networks from being saturated. Tune higher for fast networks. Has
	// no effect on GGUF transfers, which use the legacy upload/download
	// paths.
	MaxTransferStreams = Uint("OLLAMA_MAX_TRANSFER_STREAMS", 4)
)

func Uint64(key string, defaultValue uint64) func() uint64 {
	return func() uint64 {
		if s := Var(key); s != "" {
			if n, err := strconv.ParseUint(s, 10, 64); err != nil {
				slog.Warn("invalid environment variable, using default", "key", key, "value", s, "default", defaultValue)
			} else {
				return n
			}
		}

		return defaultValue
	}
}

// Set aside VRAM per GPU
var GpuOverhead = Uint64("OLLAMA_GPU_OVERHEAD", 0)

type EnvVar struct {
	Name        string
	Value       any
	Description string
}

func AsMap() map[string]EnvVar {
	ret := map[string]EnvVar{
		"XOLLAMA_ENGINE":              {"XOLLAMA_ENGINE", Engine(), "Inference engine for GGML loads: auto (default), opencoti, or llamacpp"},
		"XOLLAMA_ENGINE_PATH":         {"XOLLAMA_ENGINE_PATH", EnginePath(), "Path to an opencoti-llamafile artifact, overriding the search"},
		"XOLLAMA_ENGINE_FALLBACK":     {"XOLLAMA_ENGINE_FALLBACK", EngineFallback(), "Retry a failed opencoti load on stock llama.cpp (default false: fail instead of downgrading silently)"},
		"XOLLAMA_ENGINE_ARGS":         {"XOLLAMA_ENGINE_ARGS", EngineArgs(), "Extra llama-server arguments appended to the engine command line, for flags with no env twin"},
		"XOLLAMA_SESSION_AFFINITY":    {"XOLLAMA_SESSION_AFFINITY", SessionAffinity(), "Return a conversation to the slot holding its KV, on the opencoti engine (default true)"},
		"XOLLAMA_SESSION_POOL":        {"XOLLAMA_SESSION_POOL", SessionPool(), "Share one copy of a common prefix between conversations, on the opencoti engine (default false)"},
		"XOLLAMA_COUNCIL_HOSTS":       {"XOLLAMA_COUNCIL_HOSTS", CouncilHosts(), "Servers a council role may run on (council.<role>.host): host or host:port, comma separated, * for any (default none)"},
		"XOLLAMA_MEDIA_DEFAULTS":      {"XOLLAMA_MEDIA_DEFAULTS", MediaDefaults(), "Default media model per kind: kind=model, comma separated (image, image_generation, image_edit, transcription, speech, video)"},
		"XOLLAMA_K_CACHE_TYPE":        {"XOLLAMA_K_CACHE_TYPE", KCacheType(), "KV cache type for keys, overriding OLLAMA_KV_CACHE_TYPE for that half"},
		"XOLLAMA_V_CACHE_TYPE":        {"XOLLAMA_V_CACHE_TYPE", VCacheType(), "KV cache type for values, overriding OLLAMA_KV_CACHE_TYPE for that half"},
		"XOLLAMA_UPDATE_FEED":         {"XOLLAMA_UPDATE_FEED", UpdateFeed(), "Where the desktop app looks for updates (default: this fork's GitHub releases)"},
		"XOLLAMA_UPDATE_PRERELEASE":   {"XOLLAMA_UPDATE_PRERELEASE", UpdatePrerelease(), "Accept a release marked pre-release (default false: update only on a promoted build)"},
		"XOLLAMA_K_CACHE_TYPE_SWA":    {"XOLLAMA_K_CACHE_TYPE_SWA", KCacheTypeSWA(), "KV cache type for keys in a sliding-window model's short-window cache (needs an engine with a separate ring)"},
		"XOLLAMA_V_CACHE_TYPE_SWA":    {"XOLLAMA_V_CACHE_TYPE_SWA", VCacheTypeSWA(), "KV cache type for values in a sliding-window model's short-window cache"},
		"XOLLAMA_DYNAMIC_SLOTS":       {"XOLLAMA_DYNAMIC_SLOTS", DynamicSlots(), "Grow the number of concurrent requests with demand instead of reserving them (default true)"},
		"XOLLAMA_MAX_PARALLEL":        {"XOLLAMA_MAX_PARALLEL", MaxParallel(), "Ceiling on concurrent requests when slots are dynamic (default: derived)"},
		"XOLLAMA_PARALLEL":            {"XOLLAMA_PARALLEL", Parallel(), "Concurrent requests always live on the opencoti engine, replacing OLLAMA_NUM_PARALLEL there (default 1)"},
		"XOLLAMA_SLOTS_TPS_FLOOR":     {"XOLLAMA_SLOTS_TPS_FLOOR", SlotsTPSFloor(), "Per-slot decode rate to protect before admitting another slot"},
		"XOLLAMA_SLOTS_VRAM_RESERVE":  {"XOLLAMA_SLOTS_VRAM_RESERVE", SlotsVRAMReserve(), "Free VRAM in MiB to keep before admitting another slot"},
		"XOLLAMA_DCA":                 {"XOLLAMA_DCA", DCA(), "Serve a model past its trained context with dual chunk attention (needs a supported engine and architecture)"},
		"XOLLAMA_DCA_CHUNK_SIZE":      {"XOLLAMA_DCA_CHUNK_SIZE", DCAChunkSize(), "DCA chunk length in tokens (0 = the model's own pretrain window)"},
		"XOLLAMA_POLYKV_MAX_POOLS":    {"XOLLAMA_POLYKV_MAX_POOLS", PolyKVMaxPools(), "Shared prefix pools a model may hold at once (0 = the model decides)"},
		"XOLLAMA_POLYKV_CLIENT_POOLS": {"XOLLAMA_POLYKV_CLIENT_POOLS", PolyKVClientPools(), "Pool seats a model keeps for a client's own PolyKV pools (0 = none unless the model says)"},
		// Masked: serve logs these values, and the key must never reach a log.
		"XOLLAMA_API_KEY":             {"XOLLAMA_API_KEY", maskedKey(APIKeyEnv()), "Local API key: the server requires it on every endpoint; clients send it (see docs/xollama/api-key.mdx)"},
		"XOLLAMA_SWA_SEQ_BUDGET":      {"XOLLAMA_SWA_SEQ_BUDGET", SWASeqBudget(), "Size a sliding-window model's short cache for this many sequences (0 = one per sequence)"},
		"OLLAMA_DEBUG":                {"OLLAMA_DEBUG", LogLevel(), "Show additional debug information (e.g. XOLLAMA_DEBUG=1)"},
		"OLLAMA_DEBUG_LOG_REQUESTS":   {"OLLAMA_DEBUG_LOG_REQUESTS", DebugLogRequests(), "Log inference request bodies and replay curl commands to a temp directory"},
		"OLLAMA_GO_TEMPLATE":          {"OLLAMA_GO_TEMPLATE", GoTemplate(true), "Enable Modelfile TEMPLATE based rendering when available"},
		"OLLAMA_FLASH_ATTENTION":      {"OLLAMA_FLASH_ATTENTION", FlashAttention(false), "Enabled flash attention"},
		"OLLAMA_KV_CACHE_TYPE":        {"OLLAMA_KV_CACHE_TYPE", KvCacheType(), "Quantization type for the K/V cache (default: f16)"},
		"OLLAMA_KV_CACHE_DISK_TTL":    {"OLLAMA_KV_CACHE_DISK_TTL", KvCacheDiskTTL(), "MLX conversation disk-cache expiration (default: 24h)"},
		"OLLAMA_KV_CACHE_DIR":         {"OLLAMA_KV_CACHE_DIR", KvCacheDir(), "MLX conversation cache directory (default: OS user cache directory)"},
		"OLLAMA_KV_CACHE_DISK_SIZE":   {"OLLAMA_KV_CACHE_DISK_SIZE", KvCacheDiskSize(), "MLX conversation disk-cache limit in bytes or percent of total disk size, e.g. 20GiB or 10% (default: 10%; 0 disables)"},
		"OLLAMA_KV_CACHE_POLICY":      {"OLLAMA_KV_CACHE_POLICY", KvCachePolicy(), "MLX idle cache retention: balanced (default), lean or warm"},
		"OLLAMA_GPU_OVERHEAD":         {"OLLAMA_GPU_OVERHEAD", GpuOverhead(), "Reserve a portion of VRAM per GPU (bytes)"},
		"OLLAMA_IGPU_ENABLE":          {"OLLAMA_IGPU_ENABLE", String("OLLAMA_IGPU_ENABLE")(), "Enable integrated GPUs"},
		"LLAMA_ARG_FIT":               {"LLAMA_ARG_FIT", String("LLAMA_ARG_FIT")(), "Enable llama.cpp automatic fit of unset memory options (default \"on\")"},
		"LLAMA_ARG_FIT_TARGET":        {"LLAMA_ARG_FIT_TARGET", String("LLAMA_ARG_FIT_TARGET")(), "Target free VRAM margin per device for llama.cpp fit (MiB)"},
		"OLLAMA_HOST":                 {"XOLLAMA_HOST", Host(), "IP Address for the xollama server (default 127.0.0.1:22434; OLLAMA_HOST is not read)"},
		"OLLAMA_KEEP_ALIVE":           {"OLLAMA_KEEP_ALIVE", KeepAlive(), "The duration that models stay loaded in memory (default \"5m\")"},
		"OLLAMA_LLM_LIBRARY":          {"OLLAMA_LLM_LIBRARY", LLMLibrary(), "Set LLM library to bypass autodetection"},
		"OLLAMA_LOAD_TIMEOUT":         {"OLLAMA_LOAD_TIMEOUT", LoadTimeout(), "How long to allow model loads to stall before giving up (default \"5m\")"},
		"OLLAMA_MAX_LOADED_MODELS":    {"OLLAMA_MAX_LOADED_MODELS", MaxRunners(), "Maximum number of loaded models per GPU"},
		"OLLAMA_MAX_TRANSFER_STREAMS": {"OLLAMA_MAX_TRANSFER_STREAMS", MaxTransferStreams(), "Maximum parallel transfer streams for safetensors model pulls/pushes (default 4)"},
		"OLLAMA_MAX_QUEUE":            {"OLLAMA_MAX_QUEUE", MaxQueue(), "Maximum number of queued requests"},
		"OLLAMA_MODELS":               {"OLLAMA_MODELS", Models(), "The path to the models directory"},
		"OLLAMA_NO_CLOUD":             {"OLLAMA_NO_CLOUD", NoCloud(), "Disable Ollama cloud features (remote inference and web search)"},
		"OLLAMA_NOHISTORY":            {"OLLAMA_NOHISTORY", NoHistory(), "Do not preserve readline history"},
		"OLLAMA_NOPRUNE":              {"OLLAMA_NOPRUNE", NoPrune(), "Skip automatic model-blob and KV-cache cleanup"},
		"OLLAMA_NUM_PARALLEL":         {"OLLAMA_NUM_PARALLEL", NumParallel(), "Maximum number of parallel requests (0 selects the backend default)"},
		"OLLAMA_ORIGINS":              {"OLLAMA_ORIGINS", AllowedOrigins(), "A comma separated list of allowed origins"},
		"OLLAMA_SCHED_SPREAD":         {"OLLAMA_SCHED_SPREAD", SchedSpread(), "Always schedule model across all GPUs"},
		"OLLAMA_CONTEXT_LENGTH":       {"OLLAMA_CONTEXT_LENGTH", ContextLength(), "Context length to use unless otherwise specified (default: 4k/32k/256k based on VRAM)"},
		"OLLAMA_CREATE_REMOTE":        {"OLLAMA_CREATE_REMOTE", CreateRemote(), "Force model creation through the server API even when the server is local"},
		"OLLAMA_EDITOR":               {"OLLAMA_EDITOR", Editor(), "Path to editor for interactive prompt editing (Ctrl+G)"},
		"OLLAMA_REMOTES":              {"OLLAMA_REMOTES", Remotes(), "Allowed hosts for remote models (default \"ollama.com\")"},

		// Informational
		"HTTP_PROXY":  {"HTTP_PROXY", String("HTTP_PROXY")(), "HTTP proxy"},
		"HTTPS_PROXY": {"HTTPS_PROXY", String("HTTPS_PROXY")(), "HTTPS proxy"},
		"NO_PROXY":    {"NO_PROXY", String("NO_PROXY")(), "No proxy"},
	}

	if runtime.GOOS != "windows" {
		// Windows environment variables are case-insensitive so there's no need to duplicate them
		ret["http_proxy"] = EnvVar{"http_proxy", String("http_proxy")(), "HTTP proxy"}
		ret["https_proxy"] = EnvVar{"https_proxy", String("https_proxy")(), "HTTPS proxy"}
		ret["no_proxy"] = EnvVar{"no_proxy", String("no_proxy")(), "No proxy"}
	}

	if runtime.GOOS != "darwin" {
		ret["CUDA_VISIBLE_DEVICES"] = EnvVar{"CUDA_VISIBLE_DEVICES", CudaVisibleDevices(), "Set which NVIDIA devices are visible"}
		ret["HIP_VISIBLE_DEVICES"] = EnvVar{"HIP_VISIBLE_DEVICES", HipVisibleDevices(), "Set which AMD devices are visible by numeric ID"}
		ret["ROCR_VISIBLE_DEVICES"] = EnvVar{"ROCR_VISIBLE_DEVICES", RocrVisibleDevices(), "Set which AMD devices are visible by UUID or numeric ID"}
		ret["GGML_VK_VISIBLE_DEVICES"] = EnvVar{"GGML_VK_VISIBLE_DEVICES", VkVisibleDevices(), "Set which Vulkan devices are visible by numeric ID"}
		ret["GPU_DEVICE_ORDINAL"] = EnvVar{"GPU_DEVICE_ORDINAL", GpuDeviceOrdinal(), "Set which AMD devices are visible by numeric ID"}
		ret["HSA_OVERRIDE_GFX_VERSION"] = EnvVar{"HSA_OVERRIDE_GFX_VERSION", HsaOverrideGfxVersion(), "Override the gfx used for all detected AMD GPUs"}
		ret["OLLAMA_VULKAN"] = EnvVar{"OLLAMA_VULKAN", EnableVulkan(true), "Enable Vulkan support"}
	}

	// Show the xollama spelling of every OLLAMA_ variable. Both are read --
	// Var prefers XOLLAMA_ and falls back to the original -- but the help
	// output should name the fork's own variable, not send a reader to a stock
	// ollama's. Keys belonging to other vendors are left alone; see XollamaKey.
	//
	// The map KEY stays the original: callers index it by that (cmd/cmd.go
	// builds the per-command help lists, discover/runner.go warns on overridden
	// device lists), and it is also the name that actually reaches a child
	// llama-server process.
	for k, v := range ret {
		if x := XollamaKey(k); x != "" {
			v.Name = x
			ret[k] = v
		}
	}

	// xollama-hook: media — set apart so the names' length leaves the rows above aligned
	ret["XOLLAMA_MAX_LOADED_IMAGE_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_IMAGE_MODELS", MaxLoadedImageModels(), "Image engines loaded at once (default 1; 0 shares OLLAMA_MAX_LOADED_MODELS)"}
	ret["XOLLAMA_MAX_LOADED_SPEECH_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_SPEECH_MODELS", MaxLoadedSpeechModels(), "Text-to-speech engines loaded at once (default 1; 0 shares OLLAMA_MAX_LOADED_MODELS)"}
	ret["XOLLAMA_MAX_LOADED_TRANSCRIPTION_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_TRANSCRIPTION_MODELS", MaxLoadedTranscriptionModels(), "Speech-to-text engines loaded at once (default 1; 0 shares OLLAMA_MAX_LOADED_MODELS)"}
	ret["XOLLAMA_MAX_LOADED_VIDEO_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_VIDEO_MODELS", MaxLoadedVideoModels(), "Video engines loaded at once (default 1; 0 shares OLLAMA_MAX_LOADED_MODELS)"}
	ret["XOLLAMA_MAX_LOADED_SFX_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_SFX_MODELS", MaxLoadedSFXModels(), "Sound-effects engines loaded at once (default 1; 0 shares OLLAMA_MAX_LOADED_MODELS)"}
	ret["XOLLAMA_MEDIA_HOSTS"] = EnvVar{"XOLLAMA_MEDIA_HOSTS", MediaHosts(), "Private hosts the engine may load a media URL from: name, name:port, address or CIDR, comma separated; * for every private address (default none)"}
	ret["XOLLAMA_MAX_LOADED_DECISION_MODELS"] = EnvVar{"XOLLAMA_MAX_LOADED_DECISION_MODELS", MaxLoadedDecisionModels(), "Decision models loaded at once (default 1; 0, or XOLLAMA_ENGINE=llamacpp, shares OLLAMA_MAX_LOADED_MODELS)"}
	// xollama-hook: preload
	ret["XOLLAMA_PRELOAD_MODELS"] = EnvVar{"XOLLAMA_PRELOAD_MODELS", PreloadModels(), "Models loaded when the server starts, comma separated; each stays loaded for its own keep_alive (xollama tweak model --keep-alive)"}
	// xollama-hook: runners
	ret["XOLLAMA_RUNNERS"] = EnvVar{"XOLLAMA_RUNNERS", RunnersDir(), "Where custom runners are installed (default ~/.ollama/runners of the server's account); see xollama runners"}
	ret["XOLLAMA_RUNNERS_REPO"] = EnvVar{"XOLLAMA_RUNNERS_REPO", Var("XOLLAMA_RUNNERS_REPO"), "GitHub repository (owner/name) xollama runners add downloads runner releases from (default mann1x/xollama)"}
	return ret
}

func Values() map[string]string {
	vals := make(map[string]string)
	for k, v := range AsMap() {
		vals[k] = fmt.Sprintf("%v", v.Value)
	}
	return vals
}

// Prefix is xollama's environment namespace.
//
// Every OLLAMA_ variable this fork reads can also be set with this prefix, and
// that value wins. The OLLAMA_ spelling keeps working unchanged, which matters
// because it is what a stock ollama install and ollama's own docs use.
//
// The namespace also makes the two installations separable. A single shell can
// export OLLAMA_HOST for a stock ollama and XOLLAMA_HOST for this one, and each
// reads its own.
const Prefix = "XOLLAMA_"

// XollamaKey returns the XOLLAMA_ variable that overrides key, or "" when key
// has no xollama spelling.
//
// The OLLAMA_ prefix is replaced rather than stacked, so OLLAMA_HOST is
// overridden by XOLLAMA_HOST and not XOLLAMA_OLLAMA_HOST.
//
// Only OLLAMA_ keys map. Everything else in AsMap belongs to somebody else and
// is read by them under exactly that name: LLAMA_ARG_FIT and
// LLAMA_ARG_FIT_TARGET by llama-server, HSA_OVERRIDE_GFX_VERSION by the ROCm
// runtime, CUDA_VISIBLE_DEVICES and friends by the GPU drivers in every process
// of the tree, HTTP_PROXY by Go's own transport. An XOLLAMA_ spelling of those
// would be honoured on this side of the process boundary and ignored on the
// other, which is worse than not offering it -- so they keep their one real
// name, and the help output shows that name.
func XollamaKey(key string) string {
	rest, ok := strings.CutPrefix(key, "OLLAMA_")
	if !ok {
		return ""
	}
	return Prefix + rest
}

// xollama-hook: host-namespace — see docs/xollama/default-port.mdx
//
// XollamaOnly returns the XOLLAMA_ spelling of key and never the OLLAMA_ one.
//
// It is used for exactly one variable, and the exception is the point. Every
// other OLLAMA_ setting is something two installations can share without
// harm -- flash attention, cache type, keep-alive, model directory. OLLAMA_HOST
// is not a setting; it is a claim on a socket, and it is set precisely by
// people who already run a stock ollama. Inheriting it would hand xollama the
// one address on the machine guaranteed to be taken, which is the collision
// the separate default exists to prevent.
//
// So the listen address is namespaced exclusively: XOLLAMA_HOST steers it,
// OLLAMA_HOST does not, and with neither set it is DefaultPort on loopback.
func XollamaOnly(key string) string {
	if x := XollamaKey(key); x != "" {
		// xollama-hook: system-settings — the tweak file's value wins
		if v, ok := overrideOnly(x); ok && v != "" {
			return v
		}
		return trimVar(os.Getenv(x))
	}
	return ""
}

// xollama-hook: env-namespace
//
// Var returns an environment variable stripped of leading and trailing quotes
// or spaces, preferring the XOLLAMA_ spelling when it is set to a non-empty
// value.
//
// Empty counts as unset on both spellings, matching how every caller here
// already treats "" -- Bool, Uint and friends fall through to their default.
// So XOLLAMA_FLASH_ATTENTION="" does not mask OLLAMA_FLASH_ATTENTION=1; unset
// the latter instead.
func Var(key string) string {
	// xollama-hook: system-settings — the tweak file's value wins over the
	// environment (plans/system-settings.md)
	if v, ok := override(key); ok && v != "" {
		return v
	}
	if x := XollamaKey(key); x != "" {
		if v := trimVar(os.Getenv(x)); v != "" {
			return v
		}
	}
	return trimVar(os.Getenv(key))
}

func trimVar(s string) string {
	return strings.Trim(strings.TrimSpace(s), "\"'")
}

// serverConfigData holds the parsed fields from ~/.ollama/server.json.
type serverConfigData struct {
	DisableOllamaCloud bool `json:"disable_ollama_cloud,omitempty"`
}

var (
	serverCfgMu     sync.RWMutex
	serverCfgLoaded bool
	serverCfg       serverConfigData
)

func loadServerConfig() {
	serverCfgMu.RLock()
	if serverCfgLoaded {
		serverCfgMu.RUnlock()
		return
	}
	serverCfgMu.RUnlock()

	cfg := serverConfigData{}
	home, err := os.UserHomeDir()
	if err == nil {
		path := filepath.Join(home, ".ollama", "server.json")
		data, err := os.ReadFile(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				slog.Debug("envconfig: could not read server config", "error", err)
			}
		} else if err := json.Unmarshal(data, &cfg); err != nil {
			slog.Debug("envconfig: could not parse server config", "error", err)
		}
	}

	serverCfgMu.Lock()
	defer serverCfgMu.Unlock()
	if serverCfgLoaded {
		return
	}
	serverCfg = cfg
	serverCfgLoaded = true
}

func cachedServerConfig() serverConfigData {
	serverCfgMu.RLock()
	defer serverCfgMu.RUnlock()
	return serverCfg
}

// ReloadServerConfig refreshes the cached ~/.ollama/server.json settings.
func ReloadServerConfig() {
	serverCfgMu.Lock()
	serverCfgLoaded = false
	serverCfg = serverConfigData{}
	serverCfgMu.Unlock()

	loadServerConfig()
}

// NoCloud returns true if Ollama cloud features are disabled,
// checking both the OLLAMA_NO_CLOUD environment variable and
// the disable_ollama_cloud field in ~/.ollama/server.json.
func NoCloud() bool {
	if NoCloudEnv() {
		return true
	}
	loadServerConfig()
	return cachedServerConfig().DisableOllamaCloud
}

// NoCloudSource returns the source of the cloud-disabled decision.
// Returns "none", "env", "config", or "both".
func NoCloudSource() string {
	envDisabled := NoCloudEnv()
	loadServerConfig()
	configDisabled := cachedServerConfig().DisableOllamaCloud

	switch {
	case envDisabled && configDisabled:
		return "both"
	case envDisabled:
		return "env"
	case configDisabled:
		return "config"
	default:
		return "none"
	}
}
