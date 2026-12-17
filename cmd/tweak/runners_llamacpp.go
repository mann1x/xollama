package tweak

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/runners"
)

// `xollama runners add --llama-cpp <llama-server | build dir>`: a llama.cpp
// fork of the user's own (plans/llamacpp-runners.md). The server probes the
// build (--version, --help, --list-devices), the operator answers what the
// probe cannot know, and the server installs it as a runner of protocol
// llama.cpp. Every question has a flag; --yes takes the defaults.

func addLlamaCppFlags(add *cobra.Command) {
	f := add.Flags()
	f.String("llama-cpp", "", "Add a llama.cpp fork: its llama-server, or the directory holding it (a build's bin)")
	f.String("name", "", "--llama-cpp: the runner's name (default: the source directory's)")
	f.String("version", "", "--llama-cpp: the runner's version (default: the build's own)")
	f.StringSlice("cache-type", nil, "--llama-cpp: a KV cache type's size, NAME=BITS (e.g. tq3=3.25), or NAME=BITS:fa when it needs flash attention")
	f.StringSlice("omit-cache-type", nil, "--llama-cpp: KV cache types of the build not to offer")
	f.StringArray("arg", nil, "--llama-cpp: an argument for every load of the runner (repeat; e.g. --arg=--reasoning-loop-guard --arg=off)")
	f.StringSlice("env", nil, "--llama-cpp: KEY=VALUE for every load of the runner")
	f.StringSlice("model-setting", nil, "--llama-cpp: a flag of the build models may set, NAME=FLAG:bool, NAME=FLAG:int[:LO..HI] or NAME=FLAG:enum:A|B")
	f.StringSlice("tensor-type", nil, "--llama-cpp: a ggml tensor type the build adds, ID[=NAME]")
	f.StringSlice("claim", nil, "--llama-cpp: a GGUF architecture the runner claims")
	f.String("license", "", "--llama-cpp: the licence file, when none is beside the build")
	f.Bool("yes", false, "--llama-cpp: take every default, ask nothing")
}

func runAddLlamaCpp(cmd *cobra.Command, opts Options, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	client, err := runnersClient(cmd, opts)
	if err != nil {
		return err
	}
	resp, err := client.ChangeRunners(cmd.Context(), &api.RunnersRequest{Action: api.RunnerProbe, LlamaCpp: abs})
	if err != nil {
		return err
	}
	var rep runners.ProbeReport
	if err := json.Unmarshal(resp.Probe, &rep); err != nil {
		return fmt.Errorf("the server's probe: %w", err)
	}
	out := cmd.OutOrStdout()
	printProbe(out, rep)

	c, err := llamaCppChoicesFromFlags(cmd)
	if err != nil {
		return err
	}
	if c.Name == "" {
		c.Name = defaultRunnerName(rep.Executable)
	}
	yes, _ := cmd.Flags().GetBool("yes")
	if !yes {
		a := newAsker(cmd.InOrStdin(), out)
		if err := askLlamaCpp(a, cmd, rep, &c); err != nil {
			return err
		}
		ok, err := a.confirm("install", fmt.Sprintf("Install %s as runner %s?", rep.Executable, c.Name))
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("nothing installed")
		}
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	force, _ := cmd.Flags().GetBool("force")
	return changeRunners(cmd, opts, api.RunnersRequest{
		Action: api.RunnerAdd, LlamaCpp: abs, LlamaCppChoices: raw, Force: force,
	})
}

func printProbe(out io.Writer, r runners.ProbeReport) {
	fmt.Fprintf(out, "llama-server  %s\n", r.Executable)
	fmt.Fprintf(out, "build         %s\n", r.Version)
	fmt.Fprintf(out, "backends      %s\n", strings.Join(r.Backends, ", "))
	for _, d := range r.Devices {
		fmt.Fprintf(out, "              %s\n", d)
	}
	var known, unknown []string
	for _, c := range r.CacheTypes {
		if c.MilliBits > 0 {
			s := fmt.Sprintf("%s (%s bits", c.Name, strconv.FormatFloat(float64(c.MilliBits)/1000, 'f', -1, 64))
			if c.FlashAttention {
				s += ", flash attention"
			}
			known = append(known, s+")")
		} else {
			unknown = append(unknown, c.Name)
		}
	}
	fmt.Fprintf(out, "KV types      %s\n", strings.Join(known, ", "))
	if len(unknown) > 0 {
		fmt.Fprintf(out, "              size unknown, priced as f16 unless you give it: %s\n", strings.Join(unknown, ", "))
	}
	if len(r.Added) > 0 {
		fmt.Fprintf(out, "its own flags %d (beyond the llama-server xOllama ships): %s\n", len(r.Added), flagList(r.Added, 12))
	}
	if len(r.Missing) > 0 {
		fmt.Fprintf(out, "older than    %d flags of xOllama's llama-server; those xOllama passes are dropped with a warning: %s\n", len(r.Missing), flagList(r.Missing, 8))
	}
	if r.License == "" {
		fmt.Fprintln(out, "licence       none found beside the build: give one with --license")
	}
}

func flagList(fs []runners.FlagArity, n int) string {
	var names []string
	for _, f := range fs {
		if strings.HasPrefix(f.Flag, "--") {
			names = append(names, f.Flag)
		}
	}
	if len(names) > n {
		return strings.Join(names[:n], " ") + fmt.Sprintf(" (+%d)", len(names)-n)
	}
	return strings.Join(names, " ")
}

// defaultRunnerName is the source tree's name: <src>/build/bin/llama-server
// gives <src>.
func defaultRunnerName(exe string) string {
	dir := filepath.Dir(exe)
	for b := filepath.Base(dir); b == "bin" || b == "Release" || strings.HasPrefix(b, "build"); b = filepath.Base(dir) {
		dir = filepath.Dir(dir)
	}
	name := strings.ToLower(filepath.Base(dir))
	name = strings.TrimSuffix(strings.TrimSuffix(name, ".cpp"), "-cpp")
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == '.':
			b.WriteRune('-')
		}
	}
	return b.String()
}

func llamaCppChoicesFromFlags(cmd *cobra.Command) (runners.LlamaCppChoices, error) {
	f := cmd.Flags()
	var c runners.LlamaCppChoices
	c.Name, _ = f.GetString("name")
	c.Version, _ = f.GetString("version")
	c.License, _ = f.GetString("license")
	if c.License != "" {
		abs, err := filepath.Abs(c.License)
		if err != nil {
			return c, err
		}
		c.License = abs
	}
	c.OmitCacheTypes, _ = f.GetStringSlice("omit-cache-type")
	c.Args, _ = f.GetStringArray("arg")
	c.Architectures, _ = f.GetStringSlice("claim")
	types, _ := f.GetStringSlice("cache-type")
	for _, t := range types {
		ct, err := parseCacheTypeSize(t)
		if err != nil {
			return c, err
		}
		c.CacheTypes = append(c.CacheTypes, ct)
	}
	envs, _ := f.GetStringSlice("env")
	for _, e := range envs {
		k, v, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			return c, fmt.Errorf("--env %q: want KEY=VALUE", e)
		}
		if c.EnvSet == nil {
			c.EnvSet = map[string]string{}
		}
		c.EnvSet[k] = v
	}
	settings, _ := f.GetStringSlice("model-setting")
	for _, s := range settings {
		ms, err := parseModelSetting(s)
		if err != nil {
			return c, err
		}
		c.ModelSettings = append(c.ModelSettings, ms)
	}
	tt, _ := f.GetStringSlice("tensor-type")
	for _, t := range tt {
		id, name, _ := strings.Cut(t, "=")
		n, err := strconv.Atoi(id)
		if err != nil || n < 0 {
			return c, fmt.Errorf("--tensor-type %q: want ID[=NAME]", t)
		}
		c.TensorTypes = append(c.TensorTypes, runners.TensorTypeID{ID: n, Name: name})
	}
	return c, nil
}

// parseCacheTypeSize reads NAME=BITS or NAME=BITS:fa.
func parseCacheTypeSize(s string) (runners.CacheType, error) {
	name, rest, ok := strings.Cut(s, "=")
	if !ok || name == "" {
		return runners.CacheType{}, fmt.Errorf("--cache-type %q: want NAME=BITS or NAME=BITS:fa", s)
	}
	bits, fa, _ := strings.Cut(rest, ":")
	b, err := strconv.ParseFloat(bits, 64)
	if err != nil || b <= 0 || b > 32 {
		return runners.CacheType{}, fmt.Errorf("--cache-type %q: bits per value, 0 to 32", s)
	}
	return runners.CacheType{Name: name, MilliBits: int(b*1000 + 0.5), FlashAttention: fa == "fa"}, nil
}

// parseModelSetting reads NAME=FLAG:bool, NAME=FLAG:int[:LO..HI] or
// NAME=FLAG:enum:A|B|C.
func parseModelSetting(s string) (runners.ModelSetting, error) {
	bad := fmt.Errorf("--model-setting %q: want NAME=FLAG:bool, NAME=FLAG:int[:LO..HI] or NAME=FLAG:enum:A|B", s)
	name, rest, ok := strings.Cut(s, "=")
	if !ok {
		return runners.ModelSetting{}, bad
	}
	parts := strings.SplitN(rest, ":", 3)
	if len(parts) < 2 {
		return runners.ModelSetting{}, bad
	}
	ms := runners.ModelSetting{Name: name, Flag: parts[0], Kind: parts[1]}
	switch ms.Kind {
	case runners.SettingBool:
	case runners.SettingInt:
		if len(parts) == 3 {
			lo, hi, ok := strings.Cut(parts[2], "..")
			l, err1 := strconv.Atoi(lo)
			h, err2 := strconv.Atoi(hi)
			if !ok || err1 != nil || err2 != nil || l > h {
				return runners.ModelSetting{}, bad
			}
			ms.Min, ms.Max = &l, &h
		}
	case runners.SettingEnum:
		if len(parts) != 3 {
			return runners.ModelSetting{}, bad
		}
		ms.Values = strings.Split(parts[2], "|")
	default:
		return runners.ModelSetting{}, bad
	}
	return ms, nil
}

// askLlamaCpp asks what no flag answered.
func askLlamaCpp(a *asker, cmd *cobra.Command, r runners.ProbeReport, c *runners.LlamaCppChoices) error {
	changed := cmd.Flags().Changed
	line := func(name, question, def string) (string, error) {
		a.printf("\n%s\n%s [%s]> ", question, name, def)
		raw, err := a.readLine()
		if err != nil {
			return "", err
		}
		a.answered++
		if raw == "" {
			return def, nil
		}
		return raw, nil
	}
	var err error
	if !changed("name") {
		if c.Name, err = line("name", "The runner's name: models pin it with xollama tweak model --engine NAME.", c.Name); err != nil {
			return err
		}
	}
	if !changed("version") {
		if c.Version, err = line("version", "Its version: one runner may keep several.", r.RunnerVersion); err != nil {
			return err
		}
	}
	if !changed("cache-type") {
		for _, ct := range r.CacheTypes {
			if ct.MilliBits > 0 || slices.Contains(c.OmitCacheTypes, ct.Name) {
				continue
			}
			raw, err := line("bits."+ct.Name, fmt.Sprintf("KV type %s: bits per cached value, \":fa\" after it if it needs flash attention (blank: priced as f16, the high side).", ct.Name), "")
			if err != nil {
				return err
			}
			if raw == "" {
				continue
			}
			got, err := parseCacheTypeSize(ct.Name + "=" + raw)
			if err != nil {
				a.printf("  ! %v\n", err)
				continue
			}
			c.CacheTypes = append(c.CacheTypes, got)
		}
	}
	if !changed("arg") {
		raw, err := line("args", "Arguments for every load of this runner, as on a command line (blank: none). Flags xOllama sets itself (-c, -np, -ngl, --port, --log-*) are refused.", "")
		if err != nil {
			return err
		}
		c.Args = strings.Fields(raw)
	}
	if !changed("env") {
		raw, err := line("env", "Environment for every load, KEY=VALUE separated by spaces (blank: none).", "")
		if err != nil {
			return err
		}
		for _, e := range strings.Fields(raw) {
			if k, v, ok := strings.Cut(e, "="); ok && k != "" {
				if c.EnvSet == nil {
					c.EnvSet = map[string]string{}
				}
				c.EnvSet[k] = v
			}
		}
	}
	if !changed("model-setting") && len(r.Added) > 0 {
		raw, err := line("model-settings", "Flags of this build a model may set, NAME=FLAG:bool | NAME=FLAG:int[:LO..HI] | NAME=FLAG:enum:A|B, separated by spaces (blank: none). A model never sets a path or free text.", "")
		if err != nil {
			return err
		}
		for _, s := range strings.Fields(raw) {
			ms, err := parseModelSetting(s)
			if err != nil {
				a.printf("  ! %v\n", err)
				continue
			}
			c.ModelSettings = append(c.ModelSettings, ms)
		}
	}
	if !changed("tensor-type") {
		raw, err := line("tensor-types", "ggml tensor types this build adds, ID[=NAME] separated by spaces: a GGUF using them loads only on this runner (blank: none).", "")
		if err != nil {
			return err
		}
		for _, t := range strings.Fields(raw) {
			id, name, _ := strings.Cut(t, "=")
			if n, err := strconv.Atoi(id); err == nil && n >= 0 {
				c.TensorTypes = append(c.TensorTypes, runners.TensorTypeID{ID: n, Name: name})
			}
		}
	}
	if r.License == "" && c.License == "" {
		raw, err := line("license", "The build's licence file (none was found beside it).", "")
		if err != nil {
			return err
		}
		if raw != "" {
			if c.License, err = filepath.Abs(raw); err != nil {
				return err
			}
		}
	}
	return nil
}
