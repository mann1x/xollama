package runners

import (
	"regexp"
	"slices"
	"strings"
)

// knownPlaceholders are the names Expand fills. See docs/xollama/runners.mdx.
var knownPlaceholders = []string{
	"model", "port", "backend", "devices", "num_ctx", "parallel", "state", "mmproj", "threads", "dir", "lib", "nvrtc", "draft_tokens",
}

var placeholderRE = regexp.MustCompile(`\{([a-z_]+)\}`)

func placeholders(s string) []string {
	var out []string
	for _, m := range placeholderRE.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// Values fills the placeholders of one launch. An empty value is absent.
type Values map[string]string

// Expand returns the launch's command-line arguments with every placeholder
// filled. An argument naming an absent placeholder is dropped, and so is the
// flag before it when that flag starts with "-" and takes it as its value:
// `"--mmproj", "{mmproj}"` disappears for a model with no projector.
func (l Launch) Expand(v Values) []string {
	var out []string
	for _, a := range l.Args {
		s, ok := fill(a, v)
		if !ok {
			if n := len(out); n > 0 && strings.HasPrefix(out[n-1], "-") && !strings.Contains(out[n-1], "=") &&
				slices.Contains(l.Args, out[n-1]) {
				out = out[:n-1]
			}
			continue
		}
		out = append(out, s)
	}
	return out
}

// ExpandEnv returns the launch's environment as KEY=VALUE entries, sorted, with
// entries naming an absent placeholder dropped.
func (l Launch) ExpandEnv(v Values) []string {
	var out []string
	for k, val := range l.Env {
		if s, ok := fill(val, v); ok {
			out = append(out, k+"="+s)
		}
	}
	slices.Sort(out)
	return out
}

func fill(s string, v Values) (string, bool) {
	ok := true
	r := placeholderRE.ReplaceAllStringFunc(s, func(m string) string {
		val := v[m[1:len(m)-1]]
		if val == "" {
			ok = false
		}
		return val
	})
	return r, ok
}
