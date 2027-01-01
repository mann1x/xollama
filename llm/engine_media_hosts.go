package llm

import (
	"log/slog"
	"strings"

	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/llm/engine"
)

// The engine loads a URL a request names (an image to edit, a chat image) by
// itself. Since opencoti c15 it refuses a private address unless told, and on
// Linux an engine without a GPU runs sandboxed and connects nowhere unless
// told. XOLLAMA_MEDIA_HOSTS is the operator's word for it (owner, 2027-01-01):
// unset sends nothing, so the engine's own default holds.

const (
	featureMediaAllowHosts  = "media_allow_hosts_v1"
	featureMediaPrivateURLs = "media_private_urls_v1"
)

// mediaHostArgs turns the setting into the engine's flags. "*" allows every
// private address and makes any named host redundant. has reports whether the
// pinned engine declares a feature; missing names the one it lacks, and then
// no flag goes out, because an engine that does not know it would refuse the
// whole command line.
func mediaHostArgs(setting string, has func(string) bool) (args []string, missing string) {
	var hosts []string
	all := false
	for _, h := range strings.Split(setting, ",") {
		switch h = strings.TrimSpace(h); h {
		case "":
		case "*":
			all = true
		default:
			hosts = append(hosts, h)
		}
	}
	switch {
	case all && !has(featureMediaPrivateURLs):
		return nil, featureMediaPrivateURLs
	case all:
		return []string{"--media-allow-private-urls"}, ""
	case len(hosts) == 0:
		return nil, ""
	case !has(featureMediaAllowHosts):
		return nil, featureMediaAllowHosts
	}
	return []string{"--media-allow-hosts", strings.Join(hosts, ",")}, ""
}

// appendMediaHostArgs adds XOLLAMA_MEDIA_HOSTS to an opencoti launch. A
// setting the pinned engine cannot take is said at Warn on every launch: an
// older engine does not restrict private addresses, so nothing is refused
// that the operator allowed, but the setting is not what decides it.
func appendMediaHostArgs(args []string) []string {
	setting := envconfig.MediaHosts()
	extra, missing := mediaHostArgs(setting, engine.HasPolicy)
	if missing != "" {
		slog.Warn("XOLLAMA_MEDIA_HOSTS is not applied: "+engine.PolicyUnavailable("XOLLAMA_MEDIA_HOSTS", missing), "XOLLAMA_MEDIA_HOSTS", setting)
	}
	return append(args, extra...)
}
