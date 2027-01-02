package llm

import (
	"slices"
	"testing"
)

func TestMediaHostsBecomeTheEnginesFlags(t *testing.T) {
	all := func(string) bool { return true }
	none := func(string) bool { return false }
	cases := []struct {
		name, setting string
		has           func(string) bool
		want          []string
		missing       string
	}{
		{"unset sends nothing", "", all, nil, ""},
		{"only separators send nothing", " , ,", all, nil, ""},
		{"named hosts", " nas.lan , 10.0.0.0/8,192.168.1.5:8080 ", all, []string{"--media-allow-hosts", "nas.lan,10.0.0.0/8,192.168.1.5:8080"}, ""},
		{"star allows every private address", "*", all, []string{"--media-allow-private-urls"}, ""},
		{"star makes names redundant", "nas.lan,*", all, []string{"--media-allow-private-urls"}, ""},
		{"an engine without host lists gets nothing", "nas.lan", none, nil, featureMediaAllowHosts},
		{"an engine without the private switch gets nothing", "*", none, nil, featureMediaPrivateURLs},
		{"unset asks nothing of an old engine", "", none, nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, missing := mediaHostArgs(c.setting, c.has)
			if !slices.Equal(got, c.want) || missing != c.missing {
				t.Fatalf("mediaHostArgs(%q) = %q, %q; want %q, %q", c.setting, got, missing, c.want, c.missing)
			}
		})
	}
}

func TestStockLlamaCppNeverGetsMediaHosts(t *testing.T) {
	t.Setenv("XOLLAMA_MEDIA_HOSTS", "*")
	args := []string{"--port", "1"}
	if got := mediaArgsFor(args, LlamaServerConfig{}, false); !slices.Equal(got, args) {
		t.Fatalf("stock launch got %q", got)
	}
}
