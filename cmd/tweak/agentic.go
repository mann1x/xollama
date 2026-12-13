package tweak

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/types/xollama"
)

// `xollama tweak make-agentic MODEL` sets the three parameters that decide how
// a reasoning model behaves under a coding agent: its default thinking level
// (think_default), how far it may think (think_budget) and what it reads
// when the budget closes the block (think_budget_message). They are written
// as parameters, not into xollama.json, so a tag pushed with them carries
// them: a stock ollama ignores all three.

// capMessage is a think_budget_message known to work, with what it is for.
type capMessage struct {
	key, title, text string
}

// capMessages are the messages measured on published tags (2026-12-12: the
// agentic one on 28 of the 31 local tags that carry a budget, Qwen's on the
// rest). The agentic one tells the model to act, which a coding agent needs:
// a model that only "answers" after the cap writes prose instead of the call.
var capMessages = []capMessage{
	{
		key:   "agentic",
		title: "Agentic coding: stop analysing, make the tool call or answer briefly",
		text: "\n\nI have used my thinking budget. I must stop analysing now and act on what I have: " +
			"make the tool call, or give a short final answer if no call is needed.\n" +
			"I'll be more terse and concise now and maybe I need to consider a different approach.\n",
	},
	{
		key:   "generic",
		title: "Generic topics: Qwen's own wording, answer from the thinking so far",
		text:  "\n\nConsidering the limited time by the user, I have to give the solution based on the thinking directly now.\n",
	},
}

// budgetChoices are think_budget's shares, as docs/xollama/think-budget.mdx
// names them.
var budgetChoices = [][2]string{
	{"minimal", "minimal: a sixteenth of the response's room"},
	{"low", "low: an eighth"},
	{"medium", "medium: a quarter (most published agentic tags)"},
	{"high", "high: a half"},
	{"max", "max: four fifths"},
}

func makeAgenticCommand(opts Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "make-agentic MODEL",
		Short: "Set a reasoning model's thinking level, budget and cap message for agentic use",
		Long: `Set the three parameters that decide how a reasoning model works under a
coding agent:

  think_default         the thinking level a request gets when it names none or
                        sends true (an OpenAI reasoning_effort still wins)
  think_budget          how far it may think before the block is closed
  think_budget_message  what it reads when the budget closes the block

They are written as the model's parameters, so a tag pushed afterwards carries
them, and a stock ollama ignores them. With no flags it asks for each one,
showing what the model has now. A flag sets that one and skips its question:

    xollama tweak make-agentic bonsai:27b --think-default=xhigh --think-budget=medium --cap=agentic

--cap takes agentic, generic or the message itself (\n for a new line).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMakeAgentic(cmd, args, opts)
		},
	}
	cmd.Flags().String("think-default", "", "think_default: a level the model's renderer serves, true or false")
	cmd.Flags().String("think-budget", "", "think_budget: minimal|low|medium|high|max or a token count")
	cmd.Flags().String("cap", "", "think_budget_message: agentic|generic|TEXT")
	cmd.Flags().Bool("dry-run", false, "Show the parameters without writing them")
	cmd.Flags().BoolP("yes", "y", false, "Do not ask for confirmation before writing")
	return cmd
}

func runMakeAgentic(cmd *cobra.Command, args []string, opts Options) error {
	name := args[0]
	if !model.ParseName(name).IsValid() {
		return fmt.Errorf("invalid model name: %s", name)
	}
	if opts.Heartbeat != nil {
		if err := opts.Heartbeat(cmd, args); err != nil {
			return err
		}
	}
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return err
	}
	show, err := client.Show(cmd.Context(), &api.ShowRequest{Model: name})
	if err != nil {
		return err
	}
	if !slices.Contains(show.Capabilities, model.CapabilityThinking) {
		return fmt.Errorf("%s does not think (no thinking capability): it has no thinking level or budget to set", name)
	}

	out := cmd.OutOrStdout()
	a := newAsker(cmd.InOrStdin(), out)
	params, err := agenticParams(cmd, a, show)
	if errors.Is(err, errQuit) {
		fmt.Fprintf(out, "\nnothing written.\n")
		return nil
	}
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "\n── Review\n")
	for _, k := range []string{"think_default", "think_budget", "think_budget_message"} {
		fmt.Fprintf(out, "   %-21s %s\n", k, strconv.Quote(params[k].(string)))
	}
	if show.Xollama != nil && show.Xollama.ThinkDefault != "" && show.Xollama.ThinkDefault != params["think_default"] {
		fmt.Fprintf(out, "   note: the model's own setting think_default %s (xollama tweak model --think-default) wins over this parameter\n", show.Xollama.ThinkDefault)
	}
	if dry, _ := cmd.Flags().GetBool("dry-run"); dry {
		fmt.Fprintf(out, "\n--dry-run: %s not changed.\n", name)
		return nil
	}
	if yes, _ := cmd.Flags().GetBool("yes"); !yes {
		ok, err := a.confirm(name, "Write these parameters?")
		if err != nil && !errors.Is(err, errQuit) {
			return err
		}
		if !ok {
			fmt.Fprintf(out, "\nnothing written.\n")
			return nil
		}
	}

	fmt.Fprintf(out, "\nwriting %s\n", name)
	req := &api.CreateRequest{Model: name, From: name, Parameters: params}
	if err := client.Create(cmd.Context(), req, func(resp api.ProgressResponse) error {
		if resp.Status != "" {
			fmt.Fprintf(out, "   %s\n", resp.Status)
		}
		return nil
	}); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s updated. `xollama show %s --parameters` lists them.\n", name, name)
	return nil
}

// agenticParams settles the three values, from the flags or the operator.
func agenticParams(cmd *cobra.Command, a *asker, show *api.ShowResponse) (map[string]any, error) {
	current := showParameters(show.Parameters)
	params := map[string]any{}

	// The level: the renderer's own levels, true and false where it takes them.
	levels := thinkLevels(show.Thinking)
	if v, _ := cmd.Flags().GetString("think-default"); v != "" {
		s, err := xollama.NormalizeThinkDefault(v)
		if err != nil {
			return nil, err
		}
		params["think_default"] = s
	} else {
		var opts [][2]string
		def := 0
		want := current["think_default"]
		if want == "" && show.Thinking != nil {
			want = fmt.Sprint(show.Thinking.Default)
		}
		for i, l := range levels {
			label := l
			if l == want {
				def, label = i, l+" (now)"
			}
			opts = append(opts, [2]string{l, label})
		}
		if len(opts) == 0 {
			opts = [][2]string{{"true", "true"}, {"false", "false"}}
		}
		v, err := a.menu("think_default", "Default thinking level: what a request that names none, or sends true, gets", opts, def)
		if err != nil {
			return nil, err
		}
		params["think_default"] = v
	}

	if v, _ := cmd.Flags().GetString("think-budget"); v != "" {
		params["think_budget"] = strings.ToLower(strings.TrimSpace(v))
	} else {
		opts := append(slices.Clone(budgetChoices), [2]string{"count", "a token count"})
		def := 2
		for i, o := range opts {
			if o[0] == current["think_budget"] {
				def = i
				opts[i][1] += " (now)"
			}
		}
		if _, err := strconv.Atoi(current["think_budget"]); err == nil {
			def = len(opts) - 1
			opts[def][1] += fmt.Sprintf(" (now %s)", current["think_budget"])
		}
		v, err := a.menu("think_budget", "Thinking budget: how far the model may think before the block is closed", opts, def)
		if err != nil {
			return nil, err
		}
		if v == "count" {
			for {
				a.printf("tokens> ")
				raw, err := a.readLine()
				if err != nil {
					return nil, err
				}
				if n, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && n > 0 {
					v = strconv.Itoa(n)
					break
				}
				a.printf("  ! want a positive number of tokens (got %q)\n", raw)
			}
		}
		params["think_budget"] = v
	}
	if levels != nil && !slices.Contains(levels, params["think_default"].(string)) && params["think_default"] != "true" {
		return nil, fmt.Errorf("think_default %s is not a level this model serves: %s", params["think_default"], strings.Join(levels, ", "))
	}
	if b := params["think_budget"].(string); b != "" {
		var tb api.ThinkBudget
		if err := tb.UnmarshalJSON([]byte(strconv.Quote(b))); err != nil {
			return nil, fmt.Errorf("think_budget %q: %w", b, err)
		}
	}

	if v, _ := cmd.Flags().GetString("cap"); v != "" {
		params["think_budget_message"] = capMessageFor(v)
	} else {
		var opts [][2]string
		def := 0
		for i, m := range capMessages {
			label := m.title
			if m.text == current["think_budget_message"] {
				def, label = i, label+" (now)"
			}
			opts = append(opts, [2]string{m.key, label})
		}
		if c := current["think_budget_message"]; c != "" && !slices.ContainsFunc(capMessages, func(m capMessage) bool { return m.text == c }) {
			opts = append(opts, [2]string{"keep", "keep the model's own: " + strconv.Quote(c)})
			def = len(opts) - 1
		}
		opts = append(opts, [2]string{"custom", "my own message"})
		for _, m := range capMessages {
			a.printf("\n   %s:\n     %s\n", m.key, strings.ReplaceAll(strings.TrimSpace(m.text), "\n", "\n     "))
		}
		v, err := a.menu("think_budget_message", "Cap message: what the model reads when the budget closes its thinking", opts, def)
		if err != nil {
			return nil, err
		}
		switch v {
		case "keep":
			params["think_budget_message"] = current["think_budget_message"]
		case "custom":
			a.printf("message (\\n for a new line)> ")
			raw, err := a.readLine()
			if err != nil {
				return nil, err
			}
			params["think_budget_message"] = capMessageFor(raw)
		default:
			params["think_budget_message"] = capMessageFor(v)
		}
	}
	return params, nil
}

// capMessageFor is a named message, or the text itself with \n read as a new
// line and the blank line before it that every measured message starts with.
func capMessageFor(v string) string {
	for _, m := range capMessages {
		if strings.EqualFold(strings.TrimSpace(v), m.key) {
			return m.text
		}
	}
	text := strings.TrimSpace(strings.ReplaceAll(v, `\n`, "\n"))
	if text == "" {
		return ""
	}
	return "\n\n" + text + "\n"
}

// thinkLevels lists the values a thinking contract takes, as text.
func thinkLevels(t *model.Thinking) []string {
	if !t.Valid() {
		return nil
	}
	var out []string
	for _, v := range t.Values {
		out = append(out, fmt.Sprint(v))
	}
	return out
}

// showParameters reads /api/show's parameters text ("key   value" lines,
// strings quoted) back into values. A key given more than once (stop) keeps
// its last value, which is all this command reads.
func showParameters(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		key, rest, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		if s, err := strconv.Unquote(rest); err == nil {
			rest = s
		}
		out[key] = rest
	}
	return out
}
