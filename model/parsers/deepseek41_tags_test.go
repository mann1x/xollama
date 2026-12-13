package parsers

import (
	"strings"
	"testing"
)

// The thinking-budget runner learns the tags through these two methods. The
// interfaces that name them live with the budget, so this test asserts the
// method shapes directly: the parser registered as "deepseek-v41" must carry
// both, or a deepseek41 model on llama-server runs with its budget unarmed.
func TestDeepSeekV41ParserNamesItsTags(t *testing.T) {
	p := ParserForName("deepseek-v41")
	thinking, ok := p.(interface{ ThinkingTags() (string, string) })
	if !ok {
		t.Fatal("deepseek-v41 parser does not name its thinking tags")
	}
	if start, end := thinking.ThinkingTags(); start != "<think>" || end != "</think>" {
		t.Fatalf("thinking tags = %q, %q", start, end)
	}
	tools, ok := p.(interface{ ToolCallTags() (string, string) })
	if !ok {
		t.Fatal("deepseek-v41 parser does not name its tool-call tags")
	}
	start, end := tools.ToolCallTags()
	if start != "<｜DSML｜ calls" || end != "</｜DSML｜ calls>" {
		t.Fatalf("tool-call tags = %q, %q", start, end)
	}
}

// The tool-call start must occur where a call block opens and nowhere a block
// closes, or the budget would be forgiven twice per call, or never.
func TestDeepSeekV41ToolCallStartMatchesTheOpeningOnly(t *testing.T) {
	start, end := (&DeepSeekV41Parser{}).ToolCallTags()
	if !strings.HasPrefix(deepseek41CallsOpen, start) {
		t.Fatalf("start %q is not where %q begins", start, deepseek41CallsOpen)
	}
	if strings.Contains(end, start) {
		t.Fatalf("start %q also occurs in the closer %q", start, end)
	}
	for _, other := range []string{deepseek41InvokeOpen, deepseek41InvokeEnd, deepseek41ParamOpen, deepseek41ParamEnd} {
		if strings.Contains(other, start) {
			t.Fatalf("start %q also occurs in %q", start, other)
		}
	}

	// The parser itself still opens the block on the full tag, ">" included.
	p := &DeepSeekV41Parser{}
	p.Init(nil, nil, nil)
	_, _, calls, err := p.Add("done</think>\n\n<｜DSML｜ calls>\n<｜DSML｜ invoke name=\"read\">\n"+
		"<｜DSML｜ parameter name=\"path\" string=\"true\">a.go</｜DSML｜ parameter>\n</｜DSML｜ invoke>\n</｜DSML｜ calls>", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].Function.Name != "read" {
		t.Fatalf("calls = %+v", calls)
	}
}
