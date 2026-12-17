package xollama

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// A llama.cpp runner's own settings, and where tensors are kept
// (plans/llamacpp-runners.md, schema 13).
//
// RunnerSettings name a llama.cpp runner's flags by the names its operator
// approved when adding it (runners.LlamaCpp.ModelSettings: bool, int or enum).
// The names and values are checked here for shape and at load against the
// runner, never passed as free arguments: a model is pulled and run unread,
// and llama-server's command line can write files (llm/engine_args.go).
//
// Placement.CPUTensors are tensor-name patterns kept in host memory, `-ot
// <pattern>=CPU` on stock llama.cpp and llama.cpp runners: TernaryNet's
// T-Qwen4 keeps its 21.8 GB per-layer table there and the GPU holds ~10 GiB.

var (
	runnerSettingNameRE  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	runnerSettingValueRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	// A pattern is a regular expression over tensor names, in the subset
	// both Go and llama.cpp's std::regex read the same way. No '=' and no
	// ',': they separate -ot's entries.
	tensorPatternRE = regexp.MustCompile(`^[A-Za-z0-9_.*+?^$|()\[\]\\-]{1,128}$`)
)

// Placement says where a model's tensors are kept.
type Placement struct {
	CPUTensors []string `json:"cpu_tensors,omitempty"`
}

// IsZero reports whether the placement says nothing.
func (p *Placement) IsZero() bool { return p == nil || len(p.CPUTensors) == 0 }

// OverrideArg is the -ot value of the placement, or "" for none.
func (p *Placement) OverrideArg() string {
	if p.IsZero() {
		return ""
	}
	parts := make([]string, 0, len(p.CPUTensors))
	for _, t := range p.CPUTensors {
		parts = append(parts, t+"=CPU")
	}
	return strings.Join(parts, ",")
}

// MatchesCPU reports whether a tensor is kept in host memory.
func (p *Placement) MatchesCPU(name string) bool {
	if p.IsZero() {
		return false
	}
	for _, t := range p.CPUTensors {
		// llama.cpp searches the name (std::regex_search), so the pattern
		// may match any part of it.
		if re, err := regexp.Compile(t); err == nil && re.MatchString(name) {
			return true
		}
	}
	return false
}

func (p *Placement) validate() error {
	if p == nil {
		return nil
	}
	for _, t := range p.CPUTensors {
		if !tensorPatternRE.MatchString(t) {
			return fmt.Errorf("xollama config: placement.cpu_tensors %q: want a tensor-name pattern of letters, digits and regex characters, no '=' or ','", t)
		}
		if _, err := regexp.Compile(t); err != nil {
			return fmt.Errorf("xollama config: placement.cpu_tensors %q: %v", t, err)
		}
	}
	return nil
}

func (c *Config) validateRunnerSettings() error {
	if len(c.RunnerSettings) > 0 && !IsCustomEngine(c.Engine) {
		return fmt.Errorf("xollama config: runner_settings are a llama.cpp runner's own flags; this config's engine is %q, not a runner (xollama tweak model --engine <runner>)", c.Engine)
	}
	names := make([]string, 0, len(c.RunnerSettings))
	for k := range c.RunnerSettings {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if !runnerSettingNameRE.MatchString(k) {
			return fmt.Errorf("xollama config: runner_settings %q: want a-z, 0-9 and _", k)
		}
		if v := c.RunnerSettings[k]; !runnerSettingValueRE.MatchString(v) {
			return fmt.Errorf("xollama config: runner_settings %s = %q: want letters, digits, '.', '_' and '-'", k, v)
		}
	}
	if c.Placement != nil && c.Engine == EngineOpencoti {
		return fmt.Errorf("xollama config: placement.cpu_tensors is for stock llama.cpp and llama.cpp runners; this config pins opencoti, which places tensors itself")
	}
	return c.Placement.validate()
}

func (c *Config) setsRunnerSettings() bool {
	return len(c.RunnerSettings) > 0 || !c.Placement.IsZero()
}

// SortedRunnerSettings returns the settings' names in order.
func (c *Config) SortedRunnerSettings() []string {
	names := make([]string, 0, len(c.RunnerSettings))
	for k := range c.RunnerSettings {
		names = append(names, k)
	}
	slices.Sort(names)
	return names
}
