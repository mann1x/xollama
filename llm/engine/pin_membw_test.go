package engine

import (
	"strings"
	"testing"
)

// noABI is a component pin with no abi line, as opencoti publishes membw.
func noABI(name string, rows ...string) string {
	return strings.Replace(libPin(name, rows...), "\nabi ggml "+fixGGML, "", 1)
}

// membw (c14 r31) is a Windows service the engine reads through shared
// memory: it links against nothing, so its pin states no abi, and it is
// staged beside the engine on Windows only.
func TestASidecarOnlyComponentNeedsNoABI(t *testing.T) {
	bin := row("any", "bin", "components/engine/v/opencoti-1", "engine")
	svc := row("win-x86_64", "membw", "components/membw/v/oc-membw-svc.exe", "svc")
	notice := row("any", "licence", "components/membw/v/oc-membw-svc-NOTICES.txt", "notice")
	p := mustLoad(t, enginePin(bin), noABI("membw", svc, notice))

	var staged bool
	for _, a := range p.Files("win-x86_64") {
		if a.StagedName() == "oc-membw-svc.exe" {
			staged = a.Kind == kindSidecar && a.Role == "membw"
		}
	}
	if !staged {
		t.Errorf("oc-membw-svc.exe is not staged on win-x86_64 as a membw sidecar: %+v", p.Files("win-x86_64"))
	}
	for _, a := range p.Files("x86_64") {
		if a.StagedName() == "oc-membw-svc.exe" {
			t.Errorf("oc-membw-svc.exe is staged on Linux")
		}
	}
}

// A component that ships a library still has to say which ABI it was built
// against.
func TestALibraryComponentStillNeedsItsABI(t *testing.T) {
	bin := row("any", "bin", "components/engine/v/opencoti-1", "engine")
	lib := row("x86_64", "cuda", "components/cuda/v/ggml-cuda-x86_64.so", "lib")
	_, err := loadFiles(pinFiles(enginePin(bin), noABI("cuda", lib)))
	if err == nil || !strings.Contains(err.Error(), "no abi line") {
		t.Fatalf("LoadPin = %v, want a refusal saying no abi line", err)
	}
}
