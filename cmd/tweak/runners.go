package tweak

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/ollama/ollama/api"
)

// RunnersCommand is `xollama runners`: the engines that serve models, the
// built-in ones and the custom ones installed beside them
// (plans/custom-runners.md, docs/xollama/runners.mdx).
func RunnersCommand(opts Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "runners",
		Short: "List, add, change and remove the runners that serve models",
		Long: `List, add, change and remove the runners that serve models.

  xollama runners                              every runner, its version and backends
  xollama runners add rustingstrata            the newest published release (--prerelease: pre-releases too)
  xollama runners add rustingstrata@1.8.2      one version
  xollama runners add --file runner.tar.zst    a local archive (.tar.zst, .tar.gz, .zip)
  xollama runners add --dir ./my-runner        a local directory with a runner.json
  xollama runners add --llama-cpp ~/beellama/build/bin   a llama.cpp fork of your own: probed, then a few questions
  xollama runners update [--check]             every installed runner to its newest release
  xollama runners modify rustingstrata --disable vulkan
  xollama runners modify rustingstrata --active 1.8.2 --reset
  xollama runners modify opencoti --reset      forget every model's measured records
  xollama runners modify --claim-order rustingstrata,other
  xollama runners remove rustingstrata[@1.8.2]

opencoti, llamacpp and mlx ship with xOllama: they can be reset, not added,
removed or switched (xollama tweak server gpu chooses each GPU's backend). A
custom runner serves a model whose own engine names it (xollama tweak model
--engine), and the architectures it claims that stock llama.cpp would serve
because the pinned opencoti does not yet, ahead of stock llama.cpp.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runRunnersList(cmd, opts) },
	}
	list := &cobra.Command{
		Use: "list", Short: "List the runners", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return runRunnersList(cmd, opts) },
	}
	add := &cobra.Command{
		Use:   "add [name[@version]]",
		Short: "Install a runner from xOllama's releases, an archive or a directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if lc, _ := cmd.Flags().GetString("llama-cpp"); lc != "" {
				if len(args) > 0 {
					return errors.New("--llama-cpp takes its name from --name, not an argument")
				}
				return runAddLlamaCpp(cmd, opts, lc)
			}
			req := api.RunnersRequest{Action: api.RunnerAdd}
			file, _ := cmd.Flags().GetString("file")
			dir, _ := cmd.Flags().GetString("dir")
			req.Force, _ = cmd.Flags().GetBool("force")
			req.Prerelease, _ = cmd.Flags().GetBool("prerelease")
			switch {
			case len(args) == 1 && (file != "" || dir != ""):
				return errors.New("give a name, --file or --dir, one of them")
			case len(args) == 1:
				req.Name, req.Version, _ = strings.Cut(args[0], "@")
			case file != "":
				p, err := absExisting(file, false)
				if err != nil {
					return err
				}
				req.File = p
			case dir != "":
				p, err := absExisting(dir, true)
				if err != nil {
					return err
				}
				req.Dir = p
			default:
				return errors.New("add needs a runner name, --file ARCHIVE or --dir DIRECTORY")
			}
			return changeRunners(cmd, opts, req)
		},
	}
	add.Flags().String("file", "", "Install from a local archive (.tar.zst, .tar.gz, .tgz, .zip)")
	add.Flags().String("dir", "", "Install from a local directory holding runner.json")
	add.Flags().Bool("force", false, "Replace the version if it is installed")
	add.Flags().Bool("prerelease", false, "Without a version: take the newest pre-release too")
	addLlamaCppFlags(add)

	update := &cobra.Command{
		Use:   "update [name]",
		Short: "Move installed runners to the newest version xOllama publishes",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.RunnersRequest{Action: api.RunnerUpdate}
			if len(args) == 1 {
				req.Name = args[0]
			}
			req.Check, _ = cmd.Flags().GetBool("check")
			req.Prerelease, _ = cmd.Flags().GetBool("prerelease")
			return changeRunners(cmd, opts, req)
		},
	}
	update.Flags().Bool("check", false, "Only say which runners have a newer version")
	update.Flags().Bool("prerelease", false, "Take pre-releases too")

	modify := &cobra.Command{
		Use:   "modify [name]",
		Short: "Change a runner's version, backends, claims, or reset what it measured",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.RunnersRequest{Action: api.RunnerModify}
			if len(args) == 1 {
				req.Name = args[0]
			}
			req.Active, _ = cmd.Flags().GetString("active")
			req.Enable, _ = cmd.Flags().GetStringSlice("enable")
			req.Disable, _ = cmd.Flags().GetStringSlice("disable")
			req.ClaimOrder, _ = cmd.Flags().GetStringSlice("claim-order")
			req.Reset, _ = cmd.Flags().GetBool("reset")
			req.DraftDefault, _ = cmd.Flags().GetString("draft-default")
			if cmd.Flags().Changed("claims") {
				v, _ := cmd.Flags().GetBool("claims")
				req.Claims = &v
			}
			if req.Name == "" && len(req.ClaimOrder) == 0 {
				return errors.New("modify needs a runner name (or only --claim-order)")
			}
			if req.Active == "" && len(req.Enable)+len(req.Disable)+len(req.ClaimOrder) == 0 && req.Claims == nil && !req.Reset && req.DraftDefault == "" {
				return errors.New("nothing to change: --active, --enable, --disable, --claims, --claim-order, --draft-default or --reset")
			}
			return changeRunners(cmd, opts, req)
		},
	}
	modify.Flags().String("active", "", "The installed version loads use")
	modify.Flags().StringSlice("enable", nil, "Turn a custom runner's backends on (cuda, vulkan, hip, metal)")
	modify.Flags().StringSlice("disable", nil, "Turn a custom runner's backends off")
	modify.Flags().Bool("claims", true, "Let the runner serve the architectures it claims (--claims=false: only models that name it)")
	modify.Flags().StringSlice("claim-order", nil, "The order custom runners claiming one architecture are asked in")
	modify.Flags().String("draft-default", "", "With no draft length stated, a runner taking {draft_tokens} gets: server (the server's default, xollama tweak server --draft-tokens), auto (the runner's own), manifest (what its runner.json says)")
	modify.Flags().Bool("reset", false, "Delete what the runner measured and cached (kernels, calibration, benchmarks, records)")

	remove := &cobra.Command{
		Use:   "remove name[@version]",
		Short: "Remove a custom runner, or one of its versions",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.RunnersRequest{Action: api.RunnerRemove}
			req.Name, req.Version, _ = strings.Cut(args[0], "@")
			return changeRunners(cmd, opts, req)
		},
	}
	cmd.AddCommand(list, add, update, modify, remove)
	return cmd
}

func absExisting(p string, dir bool) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if st.IsDir() != dir {
		if dir {
			return "", fmt.Errorf("%s is not a directory", p)
		}
		return "", fmt.Errorf("%s is a directory: use --dir", p)
	}
	return abs, nil
}

func runnersClient(cmd *cobra.Command, opts Options) (*api.Client, error) {
	if opts.Heartbeat != nil {
		if err := opts.Heartbeat(cmd, nil); err != nil {
			return nil, err
		}
	}
	return api.ClientFromEnvironment()
}

func runRunnersList(cmd *cobra.Command, opts Options) error {
	client, err := runnersClient(cmd, opts)
	if err != nil {
		return err
	}
	resp, err := client.Runners(cmd.Context())
	if err != nil {
		return err
	}
	printRunners(cmd.OutOrStdout(), resp)
	return nil
}

func changeRunners(cmd *cobra.Command, opts Options, req api.RunnersRequest) error {
	client, err := runnersClient(cmd, opts)
	if err != nil {
		return err
	}
	if req.Action == api.RunnerAdd && req.Name != "" {
		fmt.Fprintf(cmd.ErrOrStderr(), "downloading runner %s...\n", req.Name)
	}
	resp, err := client.ChangeRunners(cmd.Context(), &req)
	if err != nil {
		return err
	}
	for _, d := range resp.Done {
		fmt.Fprintln(cmd.OutOrStdout(), d)
	}
	return nil
}

// printRunners is the list: one row per runner, then the details a row
// cannot hold.
func printRunners(out io.Writer, resp *api.RunnersResponse) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tKIND\tVERSION\tPROTOCOL\tBACKENDS\tJOBS\tLOADED")
	for _, r := range resp.Runners {
		ver := r.Version
		if ver == "" {
			ver = "-"
		}
		if len(r.Versions) > 1 {
			ver += fmt.Sprintf(" (%d installed)", len(r.Versions))
		}
		proto := r.Protocol
		if proto == "" {
			proto = "-"
		}
		jobs := strings.Join(r.Jobs, ",")
		if jobs == "" {
			jobs = "-"
		}
		loaded := "-"
		if r.Loaded > 0 {
			loaded = fmt.Sprint(r.Loaded)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.Name, r.Kind, ver, proto, backendList(r.Backends), jobs, loaded)
	}
	w.Flush()
	for _, r := range resp.Runners {
		var notes []string
		if r.Broken != "" {
			notes = append(notes, "not usable: "+r.Broken)
		}
		for _, b := range r.Backends {
			if b.Detail != "" {
				notes = append(notes, b.Name+": "+b.Detail)
			}
		}
		if len(r.Architectures) > 0 {
			state := ""
			if !r.Claims {
				state = " (claims off)"
			}
			notes = append(notes, "claims "+strings.Join(r.Architectures, ", ")+state)
		}
		switch r.DraftDefault {
		case "server":
			notes = append(notes, "draft length: as stated, else the server's default (xollama tweak server --draft-tokens)")
		case "auto":
			notes = append(notes, "draft length: as stated, else the runner's own")
		}
		if r.Credit != "" {
			notes = append(notes, r.Credit)
		}
		if len(notes) > 0 {
			fmt.Fprintf(out, "\n%s:\n", r.Name)
			for _, n := range notes {
				fmt.Fprintf(out, "  %s\n", n)
			}
		}
	}
	if len(resp.ClaimOrder) > 0 {
		fmt.Fprintf(out, "\nclaim order: %s\n", strings.Join(resp.ClaimOrder, ", "))
	}
	fmt.Fprintf(out, "\ncustom runners live in %s\n", resp.Dir)
}

// backendList marks a backend the operator turned off with "-" and one
// whose files are missing with "?".
func backendList(bs []api.RunnerBackend) string {
	var parts []string
	for _, b := range bs {
		s := b.Name
		switch {
		case !b.Installed:
			s += "?"
		case !b.Enabled:
			s = "-" + s
		}
		parts = append(parts, s)
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " ")
}
