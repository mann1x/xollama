package wintray

import (
	"strings"

	"github.com/ollama/ollama/app/version"
)

// trayTip is the tray icon's tooltip (app-brand hook): the name and the
// build's version ("xOllama v0.40.22-xollama.3"), or the name alone for a
// build stamped with no version (a local `go build`).
func trayTip() string {
	v := strings.TrimPrefix(strings.TrimSpace(version.Version), "v")
	if v == "" || v == "0.0.0" {
		return AppName
	}
	return AppName + " v" + v
}
