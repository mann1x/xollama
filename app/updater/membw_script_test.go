package updater

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The elevated step (app/xollama-membw.ps1) puts a SYSTEM service in an
// admin-only folder and runs only the bytes it checked there: the copy is
// hashed AFTER it is in that folder, the folder's inheritance is cut to
// SYSTEM, Administrators (full) and Users (read), and a mismatch is never
// installed. Measured on eleven2go, 2026-12-08: a wrong sha256 left no
// service and no file.
func TestTheElevatedStepRunsOnlyTheCheckedBinary(t *testing.T) {
	b, err := os.ReadFile("../xollama-membw.ps1")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	copyAt := strings.Index(s, "Copy-Item -Force $ServiceSource $staged")
	hashAt := strings.Index(s, "Get-FileHash $staged")
	moveAt := strings.Index(s, "Move-Item -Force $staged")
	if copyAt < 0 || hashAt < copyAt || moveAt < hashAt {
		t.Error("the binary must be copied into the admin-only folder, hashed there, and only then put in place")
	}
	if !strings.Contains(s, "/inheritance:r") || !strings.Contains(s, "'*S-1-5-32-545:(OI)(CI)RX'") || strings.Contains(s, "S-1-5-32-545:(OI)(CI)F") {
		t.Error("the service folder must be SYSTEM/Administrators full, Users read and execute only")
	}
	if !regexp.MustCompile(`obj= LocalSystem`).MatchString(s) || !strings.Contains(s, "$env:ProgramW6432") {
		t.Error("the service must run as LocalSystem from the 64-bit Program Files")
	}
}
