package updater

// BeforeExit runs just before DoUpgrade ends the app with os.Exit, once the
// installer has started. The tray sets it to remove its icon and
// notification (app/wintray/tray_remove_xollama.go); nil does nothing.
var BeforeExit func()
