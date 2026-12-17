package renderers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ollama/ollama/api"
)

func toJSONTranscript() ([]api.Message, []api.Tool) {
	tools := []api.Tool{{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "run_commands",
			Description: "Run shell commands: `a && b`, `x 2>&1`, <none> here.",
			Parameters: api.ToolFunctionParameters{
				Type:     "object",
				Required: []string{"commands"},
				Properties: testPropsMap(map[string]api.ToolProperty{
					"commands": {Type: api.PropertyType{"array"}, Description: "Commands to run, e.g. `cd /w && make`."},
				}),
			},
		},
	}}
	messages := []api.Message{
		{Role: "user", Content: "Build it."},
		{Role: "assistant", ToolCalls: []api.ToolCall{{Function: api.ToolCallFunction{
			Name:      "run_commands",
			Arguments: testArgs(map[string]any{"commands": []any{"cd /workspace && ./run_game x.html 2>&1 | head -100", "cat > /tmp/x.js <<'EOF'"}}),
		}}}},
		{Role: "tool", Content: "ok"},
	}
	return messages, tools
}

// The qwen3.8 renderer writes a tool call's array argument and the tools as
// the template's tojson does: no HTML escaping, ", " separators. Checked
// against the template itself with VERIFY_JINJA2=1.
func TestQwen38WritesArgumentsAndToolsAsTheTemplatesToJSON(t *testing.T) {
	messages, tools := toJSONTranscript()
	got, err := newQwen38Renderer().Render(messages, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`\u0026`, `\u003c`, `\u003e`} {
		if strings.Contains(got, bad) {
			t.Fatalf("the prompt carries %s:\n%s", bad, got)
		}
	}
	for _, want := range []string{
		`["cd /workspace && ./run_game x.html 2>&1 | head -100", "cat > /tmp/x.js <<'EOF'"]`,
		"Run shell commands: `a && b`, `x 2>&1`, <none> here.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the prompt lacks %q:\n%s", want, got)
		}
	}
	if os.Getenv("VERIFY_JINJA2") != "" {
		requireQwen38Jinja(t)
		normalized, err := normalizeQwen38Messages(messages)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(renderQwen38Jinja(t, normalized, tools, nil, ""), got); diff != "" {
			t.Fatalf("renderer vs Jinja (-jinja +got):\n%s", diff)
		}
	}
}

// XOLLAMA_ENGINE=llamacpp keeps upstream's rendering, escapes included.
func TestQwen38KeepsUpstreamsJSONUnderTheStockSelector(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "llamacpp")
	messages, tools := toJSONTranscript()
	got, err := newQwen38Renderer().Render(messages, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"cd /workspace \u0026\u0026 ./run_game x.html 2\u003e\u00261 | head -100","cat \u003e /tmp/x.js \u003c\u003c'EOF'"`) {
		t.Fatalf("not upstream's arguments:\n%s", got)
	}
}

// A client's tools and arguments, in an order the api types do not marshal in:
// `properties` before `required`, `additionalProperties` after, a property's
// `description` before its `type`, a nested argument object unsorted.
const (
	clientOrderTools = `[{"type":"function","function":{"name":"edit_file","description":"Edit a file: a && b.",` +
		`"parameters":{"type":"object","properties":{"path":{"description":"Where.","type":"string"},` +
		`"edit":{"type":"object","description":"What."}},"required":["path","edit"],"additionalProperties":false}}}]`
	clientOrderMessages = `[{"role":"user","content":"Fix it."},` +
		`{"role":"assistant","content":"","tool_calls":[{"function":{"name":"edit_file","arguments":` +
		`{"path":"src/x.go","edit":{"old":"a && b","new":"c","line":3,"ratio":1.0,"tags":[{"z":1,"a":2}]}}}}]},` +
		`{"role":"tool","content":"done"}]`
)

func clientOrderTranscript(t *testing.T) ([]api.Message, []api.Tool) {
	t.Helper()
	var tools []api.Tool
	if err := json.Unmarshal([]byte(clientOrderTools), &tools); err != nil {
		t.Fatal(err)
	}
	var messages []api.Message
	if err := json.Unmarshal([]byte(clientOrderMessages), &messages); err != nil {
		t.Fatal(err)
	}
	return messages, tools
}

// The qwen3.8 renderer writes a tool and a past call's object argument in the
// client's key order, as the template's tojson does (tool-key-order hook).
// Checked against the template with VERIFY_JINJA2=1, which hands Jinja the
// client's own JSON.
func TestQwen38KeepsTheClientsKeyOrder(t *testing.T) {
	messages, tools := clientOrderTranscript(t)
	got, err := newQwen38Renderer().Render(messages, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"parameters": {"type": "object", "properties": {"path": {"description": "Where.", "type": "string"}, ` +
			`"edit": {"type": "object", "description": "What."}}, "required": ["path", "edit"], "additionalProperties": false}`,
		`{"old": "a && b", "new": "c", "line": 3, "ratio": 1.0, "tags": [{"z": 1, "a": 2}]}`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the prompt lacks %q:\n%s", want, got)
		}
	}
	if os.Getenv("VERIFY_JINJA2") != "" {
		requireQwen38Jinja(t)
		if diff := cmp.Diff(renderQwen38JinjaJSON(t, clientOrderMessages, clientOrderTools), got); diff != "" {
			t.Fatalf("renderer vs Jinja (-jinja +got):\n%s", diff)
		}
	}
}

// A tool or an argument changed after it was decoded is written from its
// fields: the client's bytes no longer describe it.
func TestAChangedToolOrArgumentIsNotWrittenFromTheClientsJSON(t *testing.T) {
	messages, tools := clientOrderTranscript(t)
	tools[0].Function.Description = "Changed."
	messages[1].ToolCalls[0].Function.Arguments.Set("edit", map[string]any{"z": 1, "a": 2})
	got, err := newQwen38Renderer().Render(messages, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"description": "Changed.", "parameters": {"type": "object", "required": ["path", "edit"], "properties"`,
		`{"a": 2, "z": 1}`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the prompt lacks %q:\n%s", want, got)
		}
	}
}

// XOLLAMA_ENGINE=llamacpp keeps upstream's order. Since v0.40.23 upstream
// writes a number as the client wrote it (1.0, rawState), not as Go formats it.
func TestQwen38KeepsUpstreamsKeyOrderUnderTheStockSelector(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "llamacpp")
	messages, tools := clientOrderTranscript(t)
	got, err := newQwen38Renderer().Render(messages, tools, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"required": ["path", "edit"], "properties"`) ||
		!strings.Contains(got, `{"line":3,"new":"c","old":"a \u0026\u0026 b","ratio":1.0,"tags":[{"a":2,"z":1}]}`) {
		t.Fatalf("not upstream's order:\n%s", got)
	}
}

// renderQwen38JinjaJSON renders the template from a client's own JSON.
func renderQwen38JinjaJSON(t *testing.T, messagesJSON, toolsJSON string) string {
	t.Helper()
	templatePath, err := filepath.Abs(qwen38Template)
	if err != nil {
		t.Fatal(err)
	}
	script := `
import json, sys
from pathlib import Path
from transformers.utils.chat_template_utils import _compile_jinja_template
tmpl = _compile_jinja_template(Path(sys.argv[1]).read_text())
print(tmpl.render(messages=json.loads(sys.argv[2]), tools=json.loads(sys.argv[3]), add_generation_prompt=True), end="")
`
	cmd := qwen38PythonCommand(t, "-c", script, templatePath, messagesJSON, toolsJSON)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("Jinja render failed: %v\nstderr: %s", err, stderr.String())
	}
	return stdout.String()
}
