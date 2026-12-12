package renderers

import (
	"reflect"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/envconfig"
)

// qwen35-tojson hook. Qwen3.5, 3.6 and 3.8's chat templates write a tool
// call's array or object argument, and every tool in <tools>, with Jinja's
// tojson: Python's json.dumps(ensure_ascii=False), so `&&` stays `&&` and
// separators are ", " and ": ". Upstream's renderer used json.Marshal for the
// arguments (compact, and HTML-escaped: `cd /w && ./run 2>&1` reached the model
// as `cd /w && ./run 2>&1`, a command it never wrote) and
// for the tools (spaced, still escaped). Seen on Bonsai 2.5 under Cerebriline
// (backup_models #2819, 2026-12-12: 67 escapes in one 24-message prompt).
// XOLLAMA_ENGINE=llamacpp keeps upstream's rendering: off means off.

// qwen35Stock reports whether the operator asked for upstream's behaviour.
func qwen35Stock() bool {
	return envconfig.Var("XOLLAMA_ENGINE") == "llamacpp"
}

// qwen35ToolArgument is one argument value as the template's tojson writes it.
func qwen35ToolArgument(value any) string {
	if qwen35Stock() || value == nil {
		return formatToolCallArgument(value)
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		if _, isBytes := value.([]byte); isBytes {
			break
		}
		if s, err := PythonJSON(value, 0); err == nil {
			return s
		}
	}
	return formatToolCallArgument(value)
}

// qwen35ToolJSON is one tool as the template's tojson writes it. The key
// order stays the one api.Tool marshals in: the client's order is not kept
// by the api types (upstream's TODO in api/types.go).
func qwen35ToolJSON(tool api.Tool) ([]byte, error) {
	if qwen35Stock() {
		return marshalWithSpaces(tool)
	}
	s, err := PythonJSON(tool, 0)
	return []byte(s), err
}
