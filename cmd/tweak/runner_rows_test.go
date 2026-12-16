package tweak

import (
	"testing"

	"github.com/ollama/ollama/types/xollama"
)

// The llama.cpp runner rows (plans/llamacpp-runners.md): what is typed is
// what the config states, case kept, and a clearing word states nothing.
func TestTheRunnerRowsWriteTheConfigAsTyped(t *testing.T) {
	cpu, _ := fieldByName("cpu-tensors")
	rs, _ := fieldByName("runner-settings")
	c := &xollama.Config{Engine: "ternarynet"}
	if err := cpu.set(c, "per_layer_token_embd, ffn_.*_exps"); err != nil {
		t.Fatal(err)
	}
	if err := rs.set(c, "kv_tail_tokens=256,Guard=Off"); err != nil {
		t.Fatal(err)
	}
	if got := cpu.get(c); got != "per_layer_token_embd,ffn_.*_exps" {
		t.Errorf("cpu-tensors = %q", got)
	}
	if got := rs.get(c); got != "Guard=Off,kv_tail_tokens=256" {
		t.Errorf("runner-settings = %q", got)
	}
	if err := c.Validate(); err == nil {
		t.Error("an upper-case setting name passed the config's check")
	}
	if err := rs.set(c, "kv_tail_tokens"); err == nil {
		t.Error("a setting with no value was taken")
	}
	cpu.set(c, "none")
	rs.set(c, "clear")
	if c.Placement != nil || c.RunnerSettings != nil {
		t.Errorf("a clearing word left %+v %+v", c.Placement, c.RunnerSettings)
	}
	if why := cpu.blocked(&xollama.Config{Engine: xollama.EngineOpencoti}); why == "" {
		t.Error("cpu-tensors offered on a model pinned to opencoti")
	}
	if why := rs.blocked(&xollama.Config{}); why == "" {
		t.Error("runner-settings offered on a model with no runner")
	}
}
