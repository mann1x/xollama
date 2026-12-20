package llm

import (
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
