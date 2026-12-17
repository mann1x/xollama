package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/runners"
)

// runnerStore is the server's custom-runner directory (envconfig.RunnersDir),
// the same store the launch reads.
func runnerStore() *runners.Store { return llm.CustomRunnerStore() }

// runnerFeed is where `xollama runners add <name>` downloads from
// (XOLLAMA_RUNNERS_REPO, owner/name; mann1x/xollama by default).
var runnerFeed = func() runners.Feed { return runners.NewFeed(envconfig.Var("XOLLAMA_RUNNERS_REPO")) }

// runnerInUse counts the loaded models a runner serves; a runner in use is
// not removed, and its reset waits. Set by the scheduler hook.
var runnerInUse = func(*Server, string) int { return 0 }

// RunnersHandler lists the runners (GET) and changes them (POST, loopback
// only: an add installs an executable the server will run).
func (s *Server) RunnersHandler(c *gin.Context) {
	if c.Request.Method == http.MethodPost {
		if !loopbackPeer(c) || proxied(c.Request) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "runners are installed and changed only from the server's own machine, not through a proxy"})
			return
		}
		var req api.RunnersRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.Action == api.RunnerProbe { // installs nothing: what the build is
			probe, status, err := probeLlamaCpp(c.Request.Context(), req.LlamaCpp)
			if err != nil {
				c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, api.RunnersResponse{Dir: runnerStore().Root(), Probe: probe})
			return
		}
		done, status, err := s.changeRunners(c.Request.Context(), req)
		if err != nil {
			c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
			return
		}
		resp, err := s.runnersResponse()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		resp.Done = done
		c.JSON(http.StatusOK, resp)
		return
	}
	resp, err := s.runnersResponse()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (s *Server) runnersResponse() (api.RunnersResponse, error) {
	st := runnerStore()
	st.Refresh() // the list reads the directory again: a runner copied in by hand shows
	list, err := runners.List(st, ml.LibOllamaPath)
	if err != nil {
		return api.RunnersResponse{}, err
	}
	for i := range list {
		list[i].Loaded = runnerInUse(s, list[i].Name)
	}
	reg, _ := st.LoadRegistry()
	return api.RunnersResponse{Dir: st.Root(), Runners: list, ClaimOrder: reg.ClaimOrder}, nil
}

func builtinRunner(name string) bool {
	return name == runners.NameOpencoti || name == runners.NameLlamaCpp || name == runners.NameMLX
}

func (s *Server) changeRunners(ctx context.Context, req api.RunnersRequest) ([]string, int, error) {
	st := runnerStore()
	switch req.Action {
	case api.RunnerAdd:
		var (
			in  runners.Installed
			err error
		)
		opts := runners.InstallOptions{
			Force: req.Force, Prerelease: req.Prerelease,
			Busy: func(name string) bool { return runnerInUse(s, name) > 0 },
		}
		switch {
		case req.LlamaCpp != "": // a llama.cpp build (server/xollama_runners_llamacpp.go)
			in, err = s.installLlamaCpp(ctx, req, opts)
		case req.File != "" && req.Dir != "":
			return nil, http.StatusBadRequest, errors.New("give an archive or a directory, not both")
		case req.File != "":
			if !filepath.IsAbs(req.File) {
				return nil, http.StatusBadRequest, fmt.Errorf("%s: the archive's path must be absolute", req.File)
			}
			in, err = st.InstallArchive(req.File, opts)
		case req.Dir != "":
			if !filepath.IsAbs(req.Dir) {
				return nil, http.StatusBadRequest, fmt.Errorf("%s: the directory's path must be absolute", req.Dir)
			}
			in, err = st.InstallDir(req.Dir, opts)
		case builtinRunner(req.Name):
			return nil, http.StatusBadRequest, fmt.Errorf("%s ships with xOllama: it is always installed", req.Name)
		case req.Name != "":
			dctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
			defer cancel()
			in, err = st.InstallPublished(dctx, runnerFeed(), req.Name, req.Version, opts)
		default:
			return nil, http.StatusBadRequest, errors.New("add needs a runner name, an archive or a directory")
		}
		if errors.Is(err, runners.ErrBusy) {
			return nil, http.StatusConflict, err
		}
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		done := []string{fmt.Sprintf("installed %s %s in %s", in.Manifest.Name, in.Manifest.Version, in.Dir)}
		if c := in.Manifest.License.Credit; c != "" {
			done = append(done, c)
		}
		return done, http.StatusOK, nil

	case api.RunnerProbe:
		return nil, http.StatusOK, nil

	case api.RunnerRemove:
		if builtinRunner(req.Name) {
			return nil, http.StatusBadRequest, fmt.Errorf("%s ships with xOllama and cannot be removed", req.Name)
		}
		if n := runnerInUse(s, req.Name); n > 0 {
			return nil, http.StatusConflict, fmt.Errorf("runner %s serves %d loaded model(s): stop them first", req.Name, n)
		}
		removed, err := st.Remove(req.Name, req.Version)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		var done []string
		for _, v := range removed {
			done = append(done, fmt.Sprintf("removed %s %s", req.Name, v))
		}
		return done, http.StatusOK, nil

	case api.RunnerModify:
		return s.modifyRunner(ctx, req)

	case api.RunnerUpdate:
		return s.updateRunners(ctx, req)
	}
	return nil, http.StatusBadRequest, fmt.Errorf("unknown action %q (want add, modify, update or remove)", req.Action)
}

// updateRunners moves installed runners to the newest version xOllama
// publishes. The new version is installed beside the old one and becomes the
// active one; a loaded model keeps the old one until it reloads.
func (s *Server) updateRunners(ctx context.Context, req api.RunnersRequest) ([]string, int, error) {
	if builtinRunner(req.Name) {
		return nil, http.StatusBadRequest, fmt.Errorf("%s ships with xOllama: it is updated with xOllama", req.Name)
	}
	st := runnerStore()
	dctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	var names []string
	if req.Name != "" {
		names = []string{req.Name}
	}
	ups, err := st.Updates(dctx, runnerFeed(), names, req.Prerelease)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	if len(ups) == 0 {
		return []string{"no custom runner is installed"}, http.StatusOK, nil
	}
	var done, credits []string
	for _, u := range ups {
		switch {
		case u.Latest == "":
			done = append(done, fmt.Sprintf("%s %s: xOllama publishes no %s (installed from a file or a directory)", u.Name, u.Active, u.Name))
			continue
		case !u.Available():
			done = append(done, fmt.Sprintf("%s %s: up to date", u.Name, u.Active))
			continue
		case req.Check:
			done = append(done, fmt.Sprintf("%s %s: %s is available (xollama runners update %s)", u.Name, u.Active, u.Latest, u.Name))
			continue
		}
		if !u.Installed {
			in, err := st.InstallPublished(dctx, runnerFeed(), u.Name, u.Latest, runners.InstallOptions{})
			if err != nil {
				return done, http.StatusBadRequest, fmt.Errorf("%s %s: %w", u.Name, u.Latest, err)
			}
			if c := in.Manifest.License.Credit; c != "" && !slices.Contains(credits, c) {
				credits = append(credits, c)
			}
		}
		// A version the operator chose is moved to the new one; otherwise the
		// newest installed is the active one already.
		if err := st.Update(func(r *runners.Registry) error {
			if c, ok := r.Runners[u.Name]; ok && c.Active != "" {
				c.Active = u.Latest
				r.Runners[u.Name] = c
			}
			return nil
		}); err != nil {
			return done, http.StatusInternalServerError, err
		}
		line := fmt.Sprintf("%s: %s -> %s; new loads use %s", u.Name, u.Active, u.Latest, u.Latest)
		if n := runnerInUse(s, u.Name); n > 0 {
			line += fmt.Sprintf(", the %d loaded model(s) keep %s until they reload", n, u.Active)
		}
		done = append(done, line+fmt.Sprintf(" (xollama runners remove %s@%s removes the old one)", u.Name, u.Active))
	}
	return append(done, credits...), http.StatusOK, nil
}

func (s *Server) modifyRunner(ctx context.Context, req api.RunnersRequest) ([]string, int, error) {
	st := runnerStore()
	list, err := runners.List(st, ml.LibOllamaPath)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	var info *api.RunnerInfo
	for i := range list {
		if list[i].Name == req.Name {
			info = &list[i]
		}
	}
	if len(req.ClaimOrder) > 0 && req.Name == "" {
		info = &api.RunnerInfo{}
	}
	if info == nil {
		return nil, http.StatusNotFound, fmt.Errorf("no runner %q (xollama runners lists them)", req.Name)
	}
	var done []string
	if info.Kind == runners.KindBuiltin && len(req.Enable)+len(req.Disable) > 0 {
		// Routing does not read a built-in's switches yet: refusing beats
		// a switch that says off and changes nothing.
		return nil, http.StatusBadRequest, fmt.Errorf("%s is a built-in engine: turning its backends on or off is not applied yet; "+
			"choose a GPU's backend with xollama tweak server gpu --backend, or turn a GPU off with --disable", req.Name)
	}
	for _, b := range append(slices.Clone(req.Enable), req.Disable...) {
		if !slices.ContainsFunc(info.Backends, func(x api.RunnerBackend) bool { return x.Name == b }) {
			return nil, http.StatusBadRequest, fmt.Errorf("runner %s has no backend %q", req.Name, b)
		}
		if b == runners.BackendCPU && slices.Contains(req.Disable, b) {
			return nil, http.StatusBadRequest, errors.New("the CPU backend cannot be turned off")
		}
	}
	if req.Active != "" && !slices.Contains(info.Versions, req.Active) {
		return nil, http.StatusBadRequest, fmt.Errorf("runner %s has no installed version %s (installed: %v)", req.Name, req.Active, info.Versions)
	}
	if req.DraftDefault != "" {
		if info.Kind == runners.KindBuiltin {
			return nil, http.StatusBadRequest, fmt.Errorf("%s is a built-in engine: the server's default draft length (xollama tweak server --draft-tokens) applies to stock llama.cpp, and opencoti picks its own", req.Name)
		}
		if req.DraftDefault != runners.DraftDefaultManifest && !slices.Contains(runners.DraftDefaults, req.DraftDefault) {
			return nil, http.StatusBadRequest, fmt.Errorf("draft default %q: want one of %v, or %s to keep the manifest's", req.DraftDefault, runners.DraftDefaults, runners.DraftDefaultManifest)
		}
	}
	if req.Claims != nil && info.Kind == runners.KindBuiltin {
		return nil, http.StatusBadRequest, fmt.Errorf("%s is a built-in engine: its routing is xOllama's own", req.Name)
	}
	for _, n := range req.ClaimOrder {
		if builtinRunner(n) || !slices.ContainsFunc(list, func(x api.RunnerInfo) bool { return x.Name == n }) {
			return nil, http.StatusBadRequest, fmt.Errorf("claim order: %q is not an installed custom runner", n)
		}
	}
	err = st.Update(func(r *runners.Registry) error {
		if r.Runners == nil {
			r.Runners = map[string]runners.Choice{}
		}
		ch := r.Runners[req.Name]
		if req.Active != "" {
			ch.Active = req.Active
			done = append(done, fmt.Sprintf("%s: active version %s", req.Name, req.Active))
		}
		for _, b := range req.Disable {
			if !slices.Contains(ch.Disabled, b) {
				ch.Disabled = append(ch.Disabled, b)
			}
			done = append(done, fmt.Sprintf("%s: backend %s off", req.Name, b))
		}
		for _, b := range req.Enable {
			ch.Disabled = slices.DeleteFunc(ch.Disabled, func(x string) bool { return x == b })
			done = append(done, fmt.Sprintf("%s: backend %s on", req.Name, b))
		}
		if req.Claims != nil {
			ch.NoClaims = !*req.Claims
			done = append(done, fmt.Sprintf("%s: architecture claims %s", req.Name, map[bool]string{true: "on", false: "off"}[*req.Claims]))
		}
		if req.DraftDefault != "" {
			ch.DraftDefault = req.DraftDefault
			if ch.DraftDefault == runners.DraftDefaultManifest {
				ch.DraftDefault = ""
			}
			done = append(done, fmt.Sprintf("%s: draft default %s", req.Name, req.DraftDefault))
		}
		if req.Name != "" {
			if ch.Active == "" && len(ch.Disabled) == 0 && !ch.NoClaims && ch.DraftDefault == "" {
				delete(r.Runners, req.Name)
			} else {
				r.Runners[req.Name] = ch
			}
		}
		if len(req.ClaimOrder) > 0 {
			r.ClaimOrder = slices.Clone(req.ClaimOrder)
			done = append(done, fmt.Sprintf("claim order: %v", req.ClaimOrder))
		}
		return nil
	})
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	if req.Reset {
		lines, status, err := s.resetRunner(ctx, req.Name, info.Kind)
		if err != nil {
			return done, status, err
		}
		done = append(done, lines...)
	}
	return done, http.StatusOK, nil
}

// resetRunner deletes what a runner measured and cached: for opencoti its
// records and MoE profiles of every model, for a custom runner the paths its
// manifest names under its state directory. Refused while the runner serves a
// model, since it would write them again as it exits.
func (s *Server) resetRunner(_ context.Context, name, kind string) ([]string, int, error) {
	if n := runnerInUse(s, name); n > 0 {
		return nil, http.StatusConflict, fmt.Errorf("runner %s serves %d loaded model(s): stop them before a reset, or it writes its records again as it exits", name, n)
	}
	switch {
	case name == runners.NameOpencoti:
		removed, err := forgetAllOpencotiRecords()
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		return []string{fmt.Sprintf("opencoti: removed %d record and profile file(s); the next load of each model measures again", removed)}, http.StatusOK, nil
	case kind == runners.KindCustom:
		in, err := runnerStore().Active(name)
		if err != nil {
			return nil, http.StatusBadRequest, err
		}
		removed, err := runnerStore().Reset(in)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		if len(removed) == 0 {
			return []string{name + ": nothing cached to reset"}, http.StatusOK, nil
		}
		var out []string
		for _, p := range removed {
			out = append(out, name+": removed "+p)
		}
		return out, http.StatusOK, nil
	}
	return nil, http.StatusBadRequest, fmt.Errorf("%s keeps no measurements xOllama can reset", name)
}

// forgetAllOpencotiRecords deletes every MoE warm-start profile and every
// record the engine keys on a model, in each directory the engine may use.
func forgetAllOpencotiRecords() (int, error) {
	n := 0
	for _, dir := range moeProfileDirs() {
		for _, ext := range append([]string{".mcp"}, moeRecordExts...) {
			paths, err := filepath.Glob(filepath.Join(dir, "*"+ext))
			if err != nil {
				return n, err
			}
			for _, p := range paths {
				switch err := os.Remove(p); {
				case err == nil:
					n++
				case !errors.Is(err, os.ErrNotExist):
					return n, fmt.Errorf("removing %s: %w", p, err)
				}
			}
		}
	}
	return n, nil
}
