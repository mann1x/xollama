package engine

import (
	"os"
	"regexp"
	"testing"
)

func TestAGatedArchitectureIsServedOnlyOnceThePinDeclaresIt(t *testing.T) {
	withPin(t, Pin{Tag: "c13"})
	if ServesArch("lfm3") {
		t.Fatal("lfm3 is served by a pin that declares no arch_lfm3_v1")
	}

	withPin(t, Pin{Tag: "c14", Features: []string{"arch_lfm3_v1"}})
	if !ServesArch("lfm3") {
		t.Fatal("the pin declares arch_lfm3_v1, yet lfm3 is not served")
	}
}

func TestAnArchitectureTheTableDoesNotGateIsTheEngines(t *testing.T) {
	withPin(t, Pin{Tag: "c13"})
	for _, arch := range []string{"llama", "lfm2", "qwen35", ""} {
		if !ServesArch(arch) {
			t.Errorf("%q was taken from the engine", arch)
		}
	}
}

// scripts/check-engine-archs.sh reads the table as text, one
// `"<arch>": "<feature>",` per line. A row it cannot see would fail a sync
// that is in fact covered.
func TestTheSyncCheckCanReadEveryRow(t *testing.T) {
	src, err := os.ReadFile("arch.go")
	if err != nil {
		t.Fatal(err)
	}
	for arch, feature := range archFeatures {
		row := regexp.MustCompile(`(?m)^\s*"` + regexp.QuoteMeta(arch) + `":\s*"` + regexp.QuoteMeta(feature) + `",`)
		if !row.Match(src) {
			t.Errorf("row %q is not written as one line the sync check reads", arch)
		}
	}
}

// Flint came with the b11803 move, before the sync check, and c14 r22 does not
// serve it: a pin without arch_flint_v1 sends it to stock llama-server.
func TestFlintIsGatedOnItsFeature(t *testing.T) {
	withPin(t, Pin{Tag: "c14"})
	if ServesArch("flint") {
		t.Fatal("flint is served by a pin that declares no arch_flint_v1")
	}
	withPin(t, Pin{Tag: "c14", Features: []string{"arch_flint_v1"}})
	if !ServesArch("flint") {
		t.Fatal("the pin declares arch_flint_v1, yet flint is not served")
	}
}

// llama.cpp b12973 (upstream v0.40.21) adds five architectures c14 r24 does
// not serve; each goes to stock llama-server until the pin declares its own
// feature, and only that feature claims it.
func TestTheV0_40_21ArchitecturesAreGatedOnTheirFeatures(t *testing.T) {
	for arch, feature := range map[string]string{
		"hy_v4_flash":  "arch_hy_v4_flash_v1",
		"raon1":        "arch_raon1_v1",
		"minicpm5_moe": "arch_minicpm5_moe_v1",
		"clef-omni":    "arch_clef_omni_v1",
		"ergo":         "arch_ergo_v1",
	} {
		// arch_hy_v4_v1 is a different architecture's feature: it must not
		// claim hy_v4_flash, nor any of the others.
		withPin(t, Pin{Tag: "c14", Features: []string{"arch_hy_v4_v1"}})
		if ServesArch(arch) {
			t.Errorf("%s is served by a pin that declares no %s", arch, feature)
		}
		withPin(t, Pin{Tag: "c14", Features: []string{feature}})
		if !ServesArch(arch) {
			t.Errorf("the pin declares %s, yet %s is not served", feature, arch)
		}
	}
}
