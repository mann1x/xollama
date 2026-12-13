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

// qwen35ToolArgument is one argument value as the template's tojson writes
// it, an object in the client's key order (tool-key-order hook,
// api/xollama_tool_order.go) where the arguments were decoded from the
// client and the value is unchanged.
func qwen35ToolArgument(args *api.ToolCallFunctionArguments, name string, value any) string {
	if qwen35Stock() || value == nil {
		return formatToolCallArgument(value)
	}
	switch reflect.TypeOf(value).Kind() {
	case reflect.Map, reflect.Slice, reflect.Array:
		if _, isBytes := value.([]byte); isBytes {
			break
		}
		if raw, ok := args.ClientValue(name); ok {
			if s, err := PythonJSON(raw, 0); err == nil {
				return s
			}
		}
		if s, err := PythonJSON(value, 0); err == nil {
			return s
		}
	}
	return formatToolCallArgument(value)
}

// qwen35ToolJSON is one tool as the template's tojson writes it: the client's
// own JSON, in its key order, while the tool is unchanged since it was
// decoded; otherwise the order api.Tool marshals in.
func qwen35ToolJSON(tool api.Tool) ([]byte, error) {
	if qwen35Stock() {
		return marshalWithSpaces(tool)
	}
	if raw, ok := tool.ClientJSON(); ok {
		if s, err := PythonJSON(raw, 0); err == nil {
			return []byte(s), nil
		}
	}
	s, err := PythonJSON(tool, 0)
	return []byte(s), err
}
