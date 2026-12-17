//go:build windows

package wintray

import (
	"log/slog"

	"github.com/ollama/ollama/app/updater"
)

// An upgrade ends the tray app with os.Exit once the installer has started
// (updater.DoUpgrade), so WM_DESTROY never runs and the icon was never
// deleted: Windows kept a dead icon, and the "ready to install"
// notification with it, until the pointer passed over it. The icon and its
// notification are removed first (`tray-exit` hook).
func init() { updater.BeforeExit = RemoveIcon }

// RemoveIcon takes the tray icon and any notification it shows off the
// taskbar. Safe before the tray exists and when called twice.
func RemoveIcon() {
	wt.muNID.Lock()
	defer wt.muNID.Unlock()
	if wt.nid == nil {
		return
	}
	// Clear the notification first: a toast already in the Action Center is
	// tied to the icon's balloon, not to the process.
	wt.nid.Flags |= NIF_INFO
	wt.nid.Info = [256]uint16{}
	wt.nid.InfoTitle = [64]uint16{}
	if err := wt.nid.modify(); err != nil {
		slog.Debug("clearing the tray notification before exit", "error", err)
	}
	if err := wt.nid.delete(); err != nil {
		slog.Warn("removing the tray icon before exit", "error", err)
	}
}
