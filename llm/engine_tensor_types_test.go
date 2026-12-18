package llm

import (
	"strings"
	"testing"
)

// A model with tensors the pinned opencoti misreads is refused on opencoti by
// name, and left to stock llama.cpp.
func TestATensorTypeTheEngineMisreadsIsRefusedOnOpencoti(t *testing.T) {
	err := tensorTypeRefusal([]int{43}, true)
	if err == nil || !strings.Contains(err.Error(), "f8_e4m3 (type 43)") || !strings.Contains(err.Error(), "type_f8_e4m3_v1") || !strings.Contains(err.Error(), "--engine llamacpp") {
		t.Fatalf("refusal = %v, want F8_E4M3, its feature and the fix named", err)
	}
	if err := tensorTypeRefusal([]int{43}, false); err != nil {
		t.Fatalf("stock llama.cpp reads it, yet: %v", err)
	}
	if err := tensorTypeRefusal(nil, true); err != nil {
		t.Fatalf("no unserved type, yet: %v", err)
	}
}
