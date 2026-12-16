package runners

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"

	"github.com/ollama/ollama/internal/fsowner"
)

// RegistryFile holds the operator's choices, beside the installed runners.
const RegistryFile = "runners.json"

// Registry is what `xollama runners modify` sets.
type Registry struct {
	Runners map[string]Choice `json:"runners,omitempty"`
	// ClaimOrder is the order in which runners claiming one architecture are
	// asked, first wins. Runners missing from it come after, by name.
	ClaimOrder []string `json:"claim_order,omitempty"`
}

// Choice is one runner's settings.
type Choice struct {
	// Active is the version loads use; empty means the newest installed.
	Active string `json:"active,omitempty"`
	// Disabled lists backends the operator turned off for this runner.
	Disabled []string `json:"disabled_backends,omitempty"`
	// NoClaims turns the runner's architecture claims off: it then serves
	// only models whose own engine names it.
	NoClaims bool `json:"no_claims,omitempty"`
	// DraftDefault overrides the manifest's draft_default: "server" or
	// "auto"; empty keeps the manifest's.
	DraftDefault string `json:"draft_default,omitempty"`
}

// Store is the runners directory: <root>/<name>/<version>/ plus the registry.
//
// The paths that ask on every request (a model's claim, its chat path) read a
// snapshot of the directory kept in memory: the registry and every installed
// manifest, read once and again after each of the store's own writes
// (registry, install, remove). Refresh re-reads it for a change made by hand;
// `xollama runners` (the list) does.
type Store struct {
	root string
	mu   sync.Mutex // serializes registry writes

	cacheMu sync.Mutex
	cache   *snapshot
}

type snapshot struct {
	reg    Registry
	regErr error
	vers   []Installed // newest first per runner
	broken map[string]error
}

// NewStore opens the runners directory at root, which need not exist yet.
func NewStore(root string) *Store { return &Store{root: root} }

// Root is the store's directory.
func (s *Store) Root() string { return s.root }

func (s *Store) versionDir(name, version string) string {
	return filepath.Join(s.root, name, version)
}

// Refresh drops the snapshot: the next read re-reads the directory.
func (s *Store) Refresh() {
	s.cacheMu.Lock()
	s.cache = nil
	s.cacheMu.Unlock()
}

func (s *Store) view() *snapshot {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if s.cache == nil {
		reg, regErr := s.readRegistry()
		vers, broken := s.scanVersions()
		s.cache = &snapshot{reg: reg, regErr: regErr, vers: vers, broken: broken}
	}
	return s.cache
}

// LoadRegistry is the registry; a missing file is an empty one.
func (s *Store) LoadRegistry() (Registry, error) {
	v := s.view()
	return v.reg.clone(), v.regErr
}

func (r Registry) clone() Registry {
	out := Registry{ClaimOrder: slices.Clone(r.ClaimOrder)}
	if r.Runners != nil {
		out.Runners = make(map[string]Choice, len(r.Runners))
		for k, c := range r.Runners {
			c.Disabled = slices.Clone(c.Disabled)
			out.Runners[k] = c
		}
	}
	return out
}

// readRegistry reads the registry from disk.
func (s *Store) readRegistry() (Registry, error) {
	var r Registry
	data, err := os.ReadFile(filepath.Join(s.root, RegistryFile))
	if errors.Is(err, fs.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("%s: %w", RegistryFile, err)
	}
	return r, nil
}

func (s *Store) saveRegistry(r Registry) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := fsowner.MkdirAll(s.root, 0o755); err != nil {
		return err
	}
	tmp, err := fsowner.CreateTemp(s.root, ".runners-*.json")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	_ = os.Chmod(tmp.Name(), 0o644)
	defer s.Refresh()
	return os.Rename(tmp.Name(), filepath.Join(s.root, RegistryFile))
}

// Update changes the registry under the store's lock.
func (s *Store) Update(fn func(*Registry) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.readRegistry()
	if err != nil {
		return err
	}
	if err := fn(&r); err != nil {
		return err
	}
	return s.saveRegistry(r)
}

// Empty reports whether no runner is installed, from the snapshot.
func (s *Store) Empty() bool { return len(s.view().vers) == 0 }

// Versions lists every installed version of every runner with a manifest
// that parses and names its directory, newest first per runner, from the
// snapshot. A version that does not is returned in broken, with the reason.
// The executable's sha256 is checked at install and again before every start
// (Installed.VerifiedExecutable).
func (s *Store) Versions() (ok []Installed, broken map[string]error) {
	v := s.view()
	broken = make(map[string]error, len(v.broken))
	for k, e := range v.broken {
		broken[k] = e
	}
	return slices.Clone(v.vers), broken
}

// scanVersions reads every installed version from disk.
func (s *Store) scanVersions() (ok []Installed, broken map[string]error) {
	broken = map[string]error{}
	names, _ := os.ReadDir(s.root)
	for _, n := range names {
		if !n.IsDir() || !ValidName(n.Name()) {
			continue
		}
		vers, _ := os.ReadDir(filepath.Join(s.root, n.Name()))
		for _, v := range vers {
			if !v.IsDir() || v.Name()[0] == '.' {
				continue
			}
			dir := s.versionDir(n.Name(), v.Name())
			m, err := LoadManifest(dir)
			switch {
			case err != nil:
				broken[n.Name()+"@"+v.Name()] = err
			case m.Name != n.Name() || m.Version != v.Name():
				broken[n.Name()+"@"+v.Name()] = fmt.Errorf("the manifest says %s %s", m.Name, m.Version)
			default:
				ok = append(ok, Installed{Manifest: m, Dir: dir})
			}
		}
	}
	sort.Slice(ok, func(i, j int) bool {
		if ok[i].Manifest.Name != ok[j].Manifest.Name {
			return ok[i].Manifest.Name < ok[j].Manifest.Name
		}
		return CompareVersions(ok[i].Manifest.Version, ok[j].Manifest.Version) > 0
	})
	return ok, broken
}

// Active is the version of a runner loads use: the registry's choice, else the
// newest installed.
func (s *Store) Active(name string) (Installed, error) {
	r, err := s.LoadRegistry()
	if err != nil {
		return Installed{}, err
	}
	vers, _ := s.Versions()
	want := r.Runners[name].Active
	for _, v := range vers { // newest first
		if v.Manifest.Name == name && (want == "" || v.Manifest.Version == want) {
			return v, nil
		}
	}
	if want != "" {
		return Installed{}, fmt.Errorf("runner %s: the active version %s is not installed", name, want)
	}
	return Installed{}, fmt.Errorf("runner %s is not installed (xollama runners add %s)", name, name)
}

// Enabled reports the backends of a runner that are on: the manifest's, less
// the operator's disabled ones.
func (r Registry) Enabled(m Manifest) []string {
	var out []string
	for _, b := range m.Backends {
		if !slices.Contains(r.Runners[m.Name].Disabled, b) {
			out = append(out, b)
		}
	}
	return out
}

// Claimant is the runner that serves a GGUF architecture no model-stated
// engine covers: the first active runner, in claim order, that claims it,
// has claims on, and has a backend on among the ones the load can use.
func (s *Store) Claimant(arch string, usable []string) (Installed, bool) {
	return s.claimant(usable, func(m *Manifest) bool { return m.Claims(arch) })
}

// claimant is the first runner in claim order that wants a model and can use
// one of the usable backends.
func (s *Store) claimant(usable []string, wants func(*Manifest) bool) (Installed, bool) {
	r, err := s.LoadRegistry()
	if err != nil {
		return Installed{}, false
	}
	vers, _ := s.Versions()
	var names []string
	for _, v := range vers {
		if !slices.Contains(names, v.Manifest.Name) {
			names = append(names, v.Manifest.Name)
		}
	}
	sort.SliceStable(names, func(i, j int) bool { return claimRank(r, names[i]) < claimRank(r, names[j]) })
	for _, n := range names {
		if r.Runners[n].NoClaims {
			continue
		}
		in, err := s.Active(n)
		if err != nil || !wants(&in.Manifest) {
			continue
		}
		if slices.ContainsFunc(r.Enabled(in.Manifest), func(b string) bool { return slices.Contains(usable, b) }) {
			return in, true
		}
	}
	return Installed{}, false
}

func claimRank(r Registry, name string) int {
	if i := slices.Index(r.ClaimOrder, name); i >= 0 {
		return i
	}
	return len(r.ClaimOrder)
}

// Remove deletes one version, or every version when version is empty, and
// the runner's registry entry with its last version.
func (s *Store) Remove(name, version string) ([]string, error) {
	if !ValidName(name) {
		return nil, fmt.Errorf("%q is not a custom runner (built-in engines can only be modified)", name)
	}
	defer s.Refresh()
	vers, _ := s.scanVersions()
	var removed []string
	left := 0
	for _, v := range vers {
		if v.Manifest.Name != name {
			continue
		}
		if version != "" && v.Manifest.Version != version {
			left++
			continue
		}
		if err := os.RemoveAll(v.Dir); err != nil {
			return removed, err
		}
		removed = append(removed, v.Manifest.Version)
	}
	if len(removed) == 0 {
		if version != "" {
			return nil, fmt.Errorf("runner %s %s is not installed", name, version)
		}
		return nil, fmt.Errorf("runner %s is not installed", name)
	}
	err := s.Update(func(r *Registry) error {
		if left == 0 {
			delete(r.Runners, name)
			r.ClaimOrder = slices.DeleteFunc(r.ClaimOrder, func(n string) bool { return n == name })
		} else if c := r.Runners[name]; slices.Contains(removed, c.Active) {
			c.Active = ""
			r.Runners[name] = c
		}
		return nil
	})
	if left == 0 {
		_ = os.Remove(filepath.Join(s.root, name))
	}
	return removed, err
}

// StateDir is the per-runner state directory ({state}): caches, calibration,
// kernels. It survives version changes, and `modify --reset` empties what the
// manifest's reset names under it.
func (s *Store) StateDir(name string) string { return filepath.Join(s.root, ".state", name) }

// Reset deletes what the runner's manifest names in reset, and returns the
// paths it removed.
func (s *Store) Reset(in Installed) ([]string, error) {
	state := s.StateDir(in.Manifest.Name)
	var out []string
	for _, r := range in.Manifest.Reset {
		p, _ := fill(r, Values{"state": state})
		p = filepath.Clean(p)
		if rel, err := filepath.Rel(state, p); err != nil || rel == ".." || len(rel) > 2 && rel[:3] == ".."+string(filepath.Separator) {
			return out, fmt.Errorf("reset %q leaves the runner's state directory", r)
		}
		if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.RemoveAll(p); err != nil {
			return out, err
		}
		out = append(out, p)
	}
	return out, nil
}
