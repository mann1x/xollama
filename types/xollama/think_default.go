package xollama

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseThinkDefault reads a model's default thinking level, from its config's
// think_default or its think_default parameter: true or false, or a level
// name ("low", "medium", "xhigh"). Which names a model takes is its
// renderer's to say; the server checks that at create and at load. The empty
// string is "not stated" and reports ok false.
func ParseThinkDefault(s string) (v any, ok bool, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, nil
	}
	if b, perr := strconv.ParseBool(s); perr == nil {
		return b, true, nil
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return nil, false, fmt.Errorf("xollama config: think_default %q is neither true, false nor a thinking level (low, medium, high, xhigh)", s)
		}
	}
	return s, true, nil
}

// NormalizeThinkDefault is the spelling a model stores.
func NormalizeThinkDefault(s string) (string, error) {
	v, ok, err := ParseThinkDefault(strings.ToLower(s))
	if err != nil || !ok {
		return "", err
	}
	return fmt.Sprint(v), nil
}
