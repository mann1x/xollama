package runners

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/ollama/ollama/internal/fsowner"
)

// DefaultRepo is where xOllama publishes its runners, one release per runner
// version tagged runner-<name>-<version> (never a v* tag, so neither the
// release workflow nor the desktop updater sees them).
const DefaultRepo = "mann1x/xollama"

// Feed is a GitHub repository's runner releases.
type Feed struct {
	// API is the releases listing, Download the base of release assets.
	API      string
	Download string
	Client   *http.Client
}

// NewFeed is the feed of a GitHub repository, owner/name.
func NewFeed(repo string) Feed {
	if repo == "" {
		repo = DefaultRepo
	}
	return Feed{
		API:      "https://api.github.com/repos/" + repo + "/releases?per_page=100",
		Download: "https://github.com/" + repo + "/releases/download",
		Client:   http.DefaultClient,
	}
}

// Tag is a runner version's release tag.
func Tag(name, version string) string { return "runner-" + name + "-" + version }

// AssetName is a runner version's archive for one platform.
func AssetName(name, version, platform string) string {
	return Tag(name, version) + "-" + platform + ".tar.zst"
}

// Published is one runner release.
type Published struct {
	Name, Version, Tag string
	Prerelease         bool
}

// List returns the feed's runner releases, newest version first per runner.
func (f Feed) List(ctx context.Context) ([]Published, error) {
	var rel []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	// The repository's own xOllama releases share the list: follow GitHub's
	// pages (Link: rel="next") so a runner released long ago is still found.
	for url, page := f.API, 0; url != "" && page < maxFeedPages; page++ {
		var batch []struct {
			Tag        string `json:"tag_name"`
			Draft      bool   `json:"draft"`
			Prerelease bool   `json:"prerelease"`
		}
		data, next, err := f.getPage(ctx, url)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &batch); err != nil {
			return nil, fmt.Errorf("GET %s: %w", url, err)
		}
		rel = append(rel, batch...)
		url = next
	}
	var out []Published
	for _, r := range rel {
		if r.Draft || !strings.HasPrefix(r.Tag, "runner-") {
			continue
		}
		rest := strings.TrimPrefix(r.Tag, "runner-")
		// The name has no dots and the version starts with a digit: split at
		// the last '-' before a digit-led part.
		i := strings.LastIndexFunc(rest, func(c rune) bool { return c == '-' })
		for i > 0 && (i+1 >= len(rest) || rest[i+1] < '0' || rest[i+1] > '9') {
			i = strings.LastIndex(rest[:i], "-")
		}
		if i <= 0 {
			continue
		}
		name, ver := rest[:i], rest[i+1:]
		if !ValidName(name) || !versionRE.MatchString(ver) {
			continue
		}
		out = append(out, Published{Name: name, Version: ver, Tag: r.Tag, Prerelease: r.Prerelease})
	}
	return out, nil
}

// Update is one installed runner against the feed.
type Update struct {
	Name      string
	Active    string // the version loads use now
	Latest    string // the newest published; empty when xOllama publishes none
	Installed bool   // Latest is already on disk
}

// Available reports Update when Latest is newer than the active version.
func (u Update) Available() bool { return u.Latest != "" && CompareVersions(u.Latest, u.Active) > 0 }

// Updates compares the installed runners (names, or every one) with the
// newest published versions, in one listing of the feed.
func (s *Store) Updates(ctx context.Context, f Feed, names []string, prerelease bool) ([]Update, error) {
	vers, _ := s.Versions()
	installed := map[string][]string{}
	var order []string
	for _, v := range vers {
		if _, seen := installed[v.Manifest.Name]; !seen {
			order = append(order, v.Manifest.Name)
		}
		installed[v.Manifest.Name] = append(installed[v.Manifest.Name], v.Manifest.Version)
	}
	if len(names) == 0 {
		names = order
	}
	for _, n := range names {
		if _, ok := installed[n]; !ok {
			return nil, fmt.Errorf("runner %s is not installed (xollama runners add %s)", n, n)
		}
	}
	all, err := f.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []Update
	for _, n := range names {
		u := Update{Name: n}
		if in, err := s.Active(n); err == nil {
			u.Active = in.Manifest.Version
		}
		for _, p := range all {
			if p.Name == n && (!p.Prerelease || prerelease) && (u.Latest == "" || CompareVersions(p.Version, u.Latest) > 0) {
				u.Latest = p.Version
			}
		}
		u.Installed = slices.Contains(installed[n], u.Latest)
		out = append(out, u)
	}
	return out, nil
}

// Latest is the newest published version of a runner, pre-releases only when
// asked for.
func (f Feed) Latest(ctx context.Context, name string, prerelease bool) (string, error) {
	all, err := f.List(ctx)
	if err != nil {
		return "", err
	}
	best := ""
	for _, p := range all {
		if p.Name != name || (p.Prerelease && !prerelease) {
			continue
		}
		if best == "" || CompareVersions(p.Version, best) > 0 {
			best = p.Version
		}
	}
	if best == "" {
		return "", fmt.Errorf("no published runner %q (the releases tagged runner-%s-<version>)", name, name)
	}
	return best, nil
}

// Fetch downloads a runner version's archive for this platform into dir,
// checks it against the release's sha256sum.txt, and returns its path.
func (f Feed) Fetch(ctx context.Context, name, version, dir string) (string, error) {
	asset := AssetName(name, version, HostPlatform())
	base := f.Download + "/" + Tag(name, version) + "/"
	sums, err := f.get(ctx, base+"sha256sum.txt")
	if err != nil {
		return "", fmt.Errorf("runner %s %s: %w", name, version, err)
	}
	want := ""
	sc := bufio.NewScanner(strings.NewReader(string(sums)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			want = fields[0]
		}
	}
	if want == "" {
		return "", fmt.Errorf("runner %s %s has no build for %s (no %s in its sha256sum.txt)", name, version, HostPlatform(), asset)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+asset, nil)
	if err != nil {
		return "", err
	}
	resp, err := f.client().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s: %s", asset, resp.Status)
	}
	out, err := fsowner.CreateTemp(dir, ".fetch-*-"+asset)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), io.LimitReader(resp.Body, maxArchiveBytes))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			err = fmt.Errorf("%s: sha256 %s, sha256sum.txt says %s", asset, got, want)
		}
	}
	if err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

func (f Feed) client() *http.Client {
	if f.Client != nil {
		return f.Client
	}
	return http.DefaultClient
}

func (f Feed) get(ctx context.Context, url string) ([]byte, error) {
	data, _, err := f.getPage(ctx, url)
	return data, err
}

// maxFeedPages bounds the release listing: 10 pages of 100.
const maxFeedPages = 10

var nextLinkRE = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

// getPage GETs url and returns the body and the next page's URL, if any.
func (f Feed) getPage(ctx context.Context, url string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client().Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	next := ""
	if m := nextLinkRE.FindStringSubmatch(resp.Header.Get("Link")); m != nil {
		next = m[1]
	}
	return data, next, err
}

// InstallPublished fetches a runner version from the feed (the newest when
// version is empty) and installs it.
func (s *Store) InstallPublished(ctx context.Context, f Feed, name, version string, o InstallOptions) (Installed, error) {
	if !ValidName(name) {
		return Installed{}, fmt.Errorf("%q is not a runner name", name)
	}
	if version != "" && !versionRE.MatchString(version) {
		return Installed{}, fmt.Errorf("%q is not a version", version)
	}
	if version == "" {
		v, err := f.Latest(ctx, name, o.Prerelease)
		if err != nil {
			return Installed{}, err
		}
		version = v
	}
	if err := fsowner.MkdirAll(s.root, 0o755); err != nil {
		return Installed{}, err
	}
	path, err := f.Fetch(ctx, name, version, s.root)
	if err != nil {
		return Installed{}, err
	}
	defer os.Remove(path)
	o.want = &Manifest{Name: name, Version: version}
	return s.InstallArchive(path, o)
}
