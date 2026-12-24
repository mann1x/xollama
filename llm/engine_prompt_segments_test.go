package llm

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/types/xollama"
)

// opencoti gets the mixed prompt list only once its pin declares
// prompt_mixed_tokens_v1 (opencoti #3129), and a custom runner that is not a
// llama.cpp build never does; both count the prompt the way they are sent it.
func TestOnlyAnEngineThatTakesItIsSentAMixedPrompt(t *testing.T) {
	const prompt = "[INST]say </s>[/INST]"
	segments := []PromptSegment{{Text: "[INST]"}, {Text: "say </s>", Content: true}, {Text: "[/INST]"}}
	mixed := concat([]any{"[INST]"}, textIDs("say </s>"), []any{"[/INST]"})

	declared := false
	old := engineTakesMixedPrompt
	engineTakesMixedPrompt = func() bool { return declared }
	t.Cleanup(func() { engineTakesMixedPrompt = old })

	for _, tc := range []struct {
		name     string
		opencoti bool
		engine   string
		declared bool
		want     any
	}{
		{name: "stock llama-server", want: mixed},
		{name: "opencoti without the feature", opencoti: true, want: prompt},
		{name: "opencoti with the feature", opencoti: true, declared: true, want: mixed},
		{name: "a custom runner", engine: "magnitude", want: prompt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			declared = tc.declared
			f := &segmentTestServer{}
			runner := f.start(t)
			runner.usedOpencoti = tc.opencoti
			if tc.engine != "" {
				runner.launch.config.Xollama = &xollama.Config{Engine: tc.engine}
			}
			opts := api.DefaultOptions()
			if err := runner.Completion(t.Context(), CompletionRequest{Prompt: prompt, Segments: segments, Options: &opts}, func(CompletionResponse) {}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(f.prompt, tc.want) {
				t.Fatalf("prompt = %#v\nwant %#v", f.prompt, tc.want)
			}

			f.tokenized = nil
			if _, err := runner.TokenizeSegments(t.Context(), prompt, segments); err != nil {
				t.Fatal(err)
			}
			wantCounted := []any{any(prompt)}
			if _, isMixed := tc.want.([]any); isMixed {
				wantCounted = []any{mixed}
			}
			if !reflect.DeepEqual(f.tokenized, wantCounted) {
				t.Fatalf("counted %#v, want %#v", f.tokenized, wantCounted)
			}
		})
	}
}

// A council pool over message text that spells a control token is tokenized
// from the same mixed list the member's completion sends, never as one string
// (mail #3189): the string read "</s>" as the token, the completion as text,
// and the pool and its member parted there.
func TestACouncilPoolIsTokenizedLikeItsCompletion(t *testing.T) {
	old := engineTakesMixedPrompt
	t.Cleanup(func() { engineTakesMixedPrompt = old })
	const prompt = "[INST]say </s>[/INST]"
	segments := []PromptSegment{{Text: "[INST]"}, {Text: "say </s>", Content: true}, {Text: "[/INST]"}}

	for _, declared := range []bool{true, false} {
		engineTakesMixedPrompt = func() bool { return declared }
		stub := &poolStub{payload: `{"pool_id":0}`, tokenPayload: `{"tokens":[1,2]}`}
		s := poolRunner(t, stub)
		if _, err := s.CreatePool(t.Context(), "conv-1", nil, prompt, segments); err != nil {
			t.Fatal(err)
		}
		// The last /tokenize is the pool's own.
		var sent struct {
			Content      any   `json:"content"`
			AddSpecial   bool  `json:"add_special"`
			ParseSpecial *bool `json:"parse_special"`
		}
		for i, p := range stub.paths {
			if p == "POST /tokenize" {
				if err := json.Unmarshal([]byte(stub.bodies[i]), &sent); err != nil {
					t.Fatal(err)
				}
			}
		}
		_, isList := sent.Content.([]any)
		if isList != declared {
			t.Errorf("declared %v: the pool was tokenized from %T, want a list %v", declared, sent.Content, declared)
		}
		if !sent.AddSpecial || sent.ParseSpecial == nil || !*sent.ParseSpecial {
			t.Errorf("declared %v: add_special %v parse_special %v, want both true", declared, sent.AddSpecial, sent.ParseSpecial)
		}
	}
}

func TestCutSegments(t *testing.T) {
	segs := []PromptSegment{{Text: "<a>"}, {Text: "hello", Content: true}, {Text: "<b>", Tokens: []int{7}}}
	for _, tc := range []struct {
		n    int
		want []PromptSegment
	}{
		{3, []PromptSegment{{Text: "<a>"}}},
		{5, []PromptSegment{{Text: "<a>"}, {Text: "he", Content: true}}},
		{11, segs},
		{9, nil},  // inside given token IDs
		{12, nil}, // past the end
	} {
		if got := CutSegments(segs, tc.n); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("CutSegments(%d) = %+v, want %+v", tc.n, got, tc.want)
		}
	}
	if CutSegments(nil, 3) != nil {
		t.Error("no segments must stay nil")
	}
}
