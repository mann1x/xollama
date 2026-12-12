package tweak

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/types/xollama"
)

func qwen38Show(params string) *api.ShowResponse {
	return &api.ShowResponse{
		Capabilities: []model.Capability{model.CapabilityCompletion, model.CapabilityThinking},
		Thinking:     &model.Thinking{Values: []any{false, "low", "medium", "xhigh"}, Default: "medium"},
		Parameters:   params,
	}
}

// The wizard offers the renderer's levels, the budget's shares and the
// measured cap messages, and returns what was picked as parameters.
func TestMakeAgenticAsksForTheLevelTheBudgetAndTheCap(t *testing.T) {
	cmd := makeAgenticCommand(Options{})
	var out bytes.Buffer
	// level 4 = xhigh, budget default (medium), cap 1 = agentic
	a := newAsker(strings.NewReader("4\n\n1\n"), &out)
	got, err := agenticParams(cmd, a, qwen38Show(""))
	if err != nil {
		t.Fatal(err)
	}
	if got["think_default"] != "xhigh" || got["think_budget"] != "medium" || got["think_budget_message"] != capMessages[0].text {
		t.Fatalf("got %#v", got)
	}
	for _, want := range []string{"1) false", "4) xhigh", "medium (now)", "my own message", "make the tool call"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("the wizard did not show %q:\n%s", want, out.String())
		}
	}
}

// A custom message reads \n as a new line; a token count is asked for; the
// model's own message is offered back.
func TestMakeAgenticTakesACountAndACustomMessage(t *testing.T) {
	cmd := makeAgenticCommand(Options{})
	params := "think_budget                   \"high\"\nthink_budget_message           \"\\n\\nStop.\\n\""
	var out bytes.Buffer
	a := newAsker(strings.NewReader("\n6\n8192\n4\nAnswer now.\\nBe brief.\n"), &out)
	got, err := agenticParams(cmd, a, qwen38Show(params))
	if err != nil {
		t.Fatal(err)
	}
	if got["think_default"] != "medium" || got["think_budget"] != "8192" || got["think_budget_message"] != "\n\nAnswer now.\nBe brief.\n" {
		t.Fatalf("got %#v", got)
	}
	if !strings.Contains(out.String(), "high: a half (now)") || !strings.Contains(out.String(), `keep the model's own: "\n\nStop.\n"`) {
		t.Fatalf("the current values were not shown:\n%s", out.String())
	}
}

// Flags set every value and ask nothing; a bad budget is refused.
func TestMakeAgenticFlagsAskNothing(t *testing.T) {
	cmd := makeAgenticCommand(Options{})
	cmd.Flags().Set("think-default", "XHIGH")
	cmd.Flags().Set("think-budget", "high")
	cmd.Flags().Set("cap", "generic")
	got, err := agenticParams(cmd, newAsker(strings.NewReader(""), &bytes.Buffer{}), qwen38Show(""))
	if err != nil {
		t.Fatal(err)
	}
	if got["think_default"] != "xhigh" || got["think_budget"] != "high" || got["think_budget_message"] != capMessages[1].text {
		t.Fatalf("got %#v", got)
	}
	cmd.Flags().Set("think-default", "high")
	if _, err := agenticParams(cmd, newAsker(strings.NewReader(""), &bytes.Buffer{}), qwen38Show("")); err == nil || !strings.Contains(err.Error(), "false, low, medium, xhigh") {
		t.Fatalf("think_default high on qwen3.8: %v", err)
	}
	cmd.Flags().Set("think-default", "xhigh")
	cmd.Flags().Set("think-budget", "forever")
	if _, err := agenticParams(cmd, newAsker(strings.NewReader(""), &bytes.Buffer{}), qwen38Show("")); err == nil {
		t.Fatal("think_budget forever was accepted")
	}
}

// --think-default stores a normalized level, refuses a non-word, and is the
// model's own: not one of the server's defaults.
func TestTheThinkDefaultFieldIsTheModelsOwn(t *testing.T) {
	f, ok := fieldByName("think-default")
	if !ok {
		t.Fatal("no think-default field")
	}
	c := &xollama.Config{Version: 1}
	for in, want := range map[string]string{"XHIGH": "xhigh", "true": "true", "False": "false", "unset": ""} {
		if err := f.set(c, in); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if got := f.get(c); got != want {
			t.Fatalf("%q stored as %q, want %q", in, got, want)
		}
	}
	if err := f.set(c, "very high!"); err == nil {
		t.Fatal("a level with a space was accepted")
	}
	for _, name := range serverFields() {
		if name == "think-default" {
			t.Fatal("think-default is offered as a server default; it is the model's own")
		}
	}
}
