package server

import (
	"reflect"
	"testing"

	"github.com/ollama/ollama/llm"
)

// A pool over a prefix of a render gets that prefix's segments; a prefix of
// no kept render gets none and is tokenized whole.
func TestAPoolGetsTheSegmentsOfItsRender(t *testing.T) {
	r := &renderedSegments{}
	r.keep("<s>[INST]say </s>[/INST]", []llm.PromptSegment{{Text: "<s>[INST]"}, {Text: "say </s>", Content: true}, {Text: "[/INST]"}})
	r.keep("plain", nil)
	if got, want := r.cut("<s>[INST]say </s>"), []llm.PromptSegment{{Text: "<s>[INST]"}, {Text: "say </s>", Content: true}}; !reflect.DeepEqual(got, want) {
		t.Errorf("cut = %+v, want %+v", got, want)
	}
	if got := r.cut("other"); got != nil {
		t.Errorf("a prefix of nothing kept got %+v", got)
	}
	for i := range renderedKeep + 1 {
		r.keep(string(rune('a'+i))+"x", []llm.PromptSegment{{Text: "x"}})
	}
	if got := r.cut("<s>[INST]"); got != nil {
		t.Errorf("an evicted render still answered: %+v", got)
	}
	var none *renderedSegments
	none.keep("x", []llm.PromptSegment{{Text: "x"}})
	if none.cut("x") != nil {
		t.Error("no cache must cut nothing")
	}
}
