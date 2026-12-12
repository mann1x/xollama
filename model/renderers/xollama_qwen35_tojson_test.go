package renderers

import (
	"os"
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
