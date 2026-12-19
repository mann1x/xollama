package updater

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Inno Setup creates {app} only once the wizard has an install directory.
// InitializeSetup and InitializeWizard run before that, and a script that
// expands it there ends with a runtime error instead of installing: the
// update installer of v0.35.1-xollama did, on every machine.
func TestTheInstallerNeverAsksForAppBeforeItExists(t *testing.T) {
	early := regexp.MustCompile(`(?ms)^(?:function|procedure) (InitializeSetup|InitializeWizard)\b.*?^end;`)
	for _, name := range []string{"../xollama.iss", "../xollama-setup-pages.iss", "../xollama-mlx.iss", "../xollama-pawnio.iss"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range early.FindAllStringSubmatch(string(b), -1) {
			if strings.Contains(m[0], "{app}") {
				t.Errorf("%s: %s expands {app}, which does not exist yet", name, m[1])
			}
		}
	}
}

// The update-only installer carries no engine, so it must still refuse a
// machine whose payload is not the one it was built for, at the first point
// where the install directory is known and before anything is stopped.
func TestTheUpdateInstallerStillChecksThePayload(t *testing.T) {
	b, err := os.ReadFile("../xollama.iss")
	if err != nil {
		t.Fatal(err)
	}
	prepare := regexp.MustCompile(`(?ms)^function PrepareToInstall\b.*?^end;`).FindString(string(b))
	refuse := strings.Index(prepare, "PayloadRefusal()")
	stop := strings.Index(prepare, "StopXollama(")
	if refuse < 0 || stop < 0 || refuse > stop {
		t.Fatalf("PrepareToInstall must ask PayloadRefusal before it stops xOllama:\n%s", prepare)
	}
}

// MLX is downloaded, not carried (owner, 2026-10-07; 2 GiB asset cap): the
// download must name the pinned sha256, both installers must run it after
// their files are in place, and the full installer must move a current MLX
// aside only after xOllama is stopped (its DLLs are in use while it runs).
func TestBothInstallersFetchThePinnedMLX(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		// A Windows checkout has CRLF line ends; the line anchors below expect LF.
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	mlx, main, pages := read("../xollama-mlx.iss"), read("../xollama.iss"), read("../xollama-setup-pages.iss")
	if !regexp.MustCompile(`DownloadTemporaryFile\('\{#PKG_MLX_URL\}', '[^']+', '\{#PKG_MLX_SHA256\}'`).MatchString(mlx) {
		t.Error("xollama-mlx.iss: the download must be checked against PKG_MLX_SHA256")
	}
	// A dropped connection must not cost the install its MLX (G9, v0.40.12-rc.1):
	// the download sits in a loop bounded by MLXAttempts, more than one.
	install := regexp.MustCompile(`(?ms)^procedure InstallMLX\b.*?^end;\s*\z`).FindString(mlx)
	if !regexp.MustCompile(`(?s)while not Done and \(Attempt < MLXAttempts\) do begin.*DownloadTemporaryFile\(`).MatchString(install) {
		t.Error("xollama-mlx.iss: InstallMLX must retry the download in its MLXAttempts loop")
	}
	if m := regexp.MustCompile(`MLXAttempts = (\d+);`).FindStringSubmatch(mlx); m == nil || m[1] == "1" || m[1] == "0" {
		t.Error("xollama-mlx.iss: MLXAttempts must allow at least one retry")
	}
	if !strings.Contains(main, `#include "xollama-mlx.iss"`) {
		t.Error("xollama.iss does not include xollama-mlx.iss")
	}
	if !strings.Contains(regexp.MustCompile(`(?ms)^procedure CurStepChanged\b.*?^end;`).FindString(pages), "InstallMLX()") {
		t.Error("the full installer's CurStepChanged (xollama-setup-pages.iss) does not call InstallMLX")
	}
	core := regexp.MustCompile(`(?ms)^#ifdef CORE\s*\n// The full installer calls InstallMLX.*?^#endif`).FindString(main)
	if !strings.Contains(core, "InstallMLX()") {
		t.Error("the update installer has no CurStepChanged calling InstallMLX")
	}
	prepare := regexp.MustCompile(`(?ms)^function PrepareToInstall\b.*?^end;`).FindString(main)
	keep, stop := strings.Index(prepare, "KeepMLX()"), strings.Index(prepare, "StopXollama(")
	if keep < 0 || stop < 0 || keep < stop {
		t.Errorf("PrepareToInstall must call KeepMLX after StopXollama:\n%s", prepare)
	}
}

// PawnIO never blocks the install (owner, 2026-12-08): xOllama installs per
// user and this is its only UAC prompt. The full installer's task is ticked by
// default and says it asks for administrator approval and can be unticked
// (owner, 2026-12-19); after a refused prompt it starts unticked
// (PawnIOTasksPage, from the tasks page); the setup is the pinned one, a
// failure is logged and nothing else (no message box, no exception out of
// InstallPawnIO), both installers run it after their files are in place, the
// update installer never installs one the user did not choose, and the
// uninstaller removes only a PawnIO xOllama installed.
func TestTheInstallersOfferPawnIOWithoutBlocking(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		// A Windows checkout has CRLF line ends; the line anchors below expect LF.
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	pawn, main, pages := read("../xollama-pawnio.iss"), read("../xollama.iss"), read("../xollama-setup-pages.iss")
	if !regexp.MustCompile(`PawnIOSHA256 = '[0-9a-f]{64}';`).MatchString(pawn) ||
		!strings.Contains(pawn, "DownloadTemporaryFile(PawnIOURL, 'PawnIO_setup.exe', PawnIOSHA256,") {
		t.Error("xollama-pawnio.iss: the download must be checked against the pinned PawnIOSHA256")
	}
	install := regexp.MustCompile(`(?ms)^procedure InstallPawnIO\b.*?^end;`).FindString(pawn)
	if install == "" {
		t.Fatal("xollama-pawnio.iss has no InstallPawnIO")
	}
	body := strings.TrimSpace(install[strings.Index(install, "\nbegin")+len("\nbegin"):])
	if !strings.HasPrefix(body, "try") || !strings.Contains(install, "except") {
		t.Error("InstallPawnIO must catch every exception: a PawnIO failure never fails the install")
	}
	for _, blocking := range []string{"MsgBox", "SuppressibleMsgBox", "RaiseException", "Abort"} {
		if strings.Contains(pawn, blocking) {
			t.Errorf("xollama-pawnio.iss uses %s: a PawnIO failure must only be logged", blocking)
		}
	}
	if !strings.Contains(main, `#include "xollama-pawnio.iss"`) {
		t.Error("xollama.iss does not include xollama-pawnio.iss")
	}
	if !strings.Contains(regexp.MustCompile(`(?ms)^procedure CurStepChanged\b.*?^end;`).FindString(pages), "InstallPawnIO()") {
		t.Error("the full installer's CurStepChanged does not call InstallPawnIO")
	}
	core := regexp.MustCompile(`(?ms)^#ifdef CORE\s*\n// The full installer calls InstallMLX.*?^#endif`).FindString(main)
	if !strings.Contains(core, "InstallPawnIO()") {
		t.Error("the update installer's CurStepChanged does not call InstallPawnIO")
	}
	task := regexp.MustCompile(`(?m)^Name: "pawnio";.*$`).FindString(main)
	if task == "" || strings.Contains(task, "unchecked") || !strings.Contains(task, "administrator") || !strings.Contains(task, "untick") {
		t.Errorf("the pawnio task must be ticked by default, warn of the administrator prompt and say it can be unticked: %q", task)
	}
	tasksPage := regexp.MustCompile(`(?ms)^procedure PawnIOTasksPage\b.*?^end;`).FindString(pawn)
	if !regexp.MustCompile(`(?s)PawnIOState\(\) = 'declined'.*WizardSelectTasks\('!pawnio'\)`).MatchString(tasksPage) {
		t.Error("after a refused administrator prompt the pawnio task must start unticked (PawnIOTasksPage)")
	}
	changed := regexp.MustCompile(`(?ms)^procedure CurPageChanged\b.*?^end;`).FindString(pages)
	if !regexp.MustCompile(`if CurPageID = wpSelectTasks then\s*PawnIOTasksPage\(\);`).MatchString(changed) {
		t.Error("the full installer's CurPageChanged must call PawnIOTasksPage on the tasks page")
	}
	wanted := regexp.MustCompile(`(?ms)^function PawnIOWanted\b.*?^end;`).FindString(pawn)
	if !regexp.MustCompile(`(?s)#ifdef CORE\s*if PawnIOState\(\) <> 'installed' then`).MatchString(wanted) {
		t.Error("the update installer must only upgrade a PawnIO xOllama installed, never install one unasked")
	}
	if !strings.Contains(regexp.MustCompile(`(?ms)^procedure CurUninstallStepChanged\b.*?^end;`).FindString(main), "UninstallPawnIO()") {
		t.Error("CurUninstallStepChanged does not call UninstallPawnIO")
	}
	uninstall := regexp.MustCompile(`(?ms)^procedure UninstallPawnIO\b.*?^end;`).FindString(pawn)
	if !strings.Contains(uninstall, "OursDriver := PawnIOState() = 'installed'") ||
		!regexp.MustCompile(`(?s)if OursDriver then begin.*Params := Params \+ Command`).MatchString(uninstall) {
		t.Error("UninstallPawnIO must leave a PawnIO xOllama did not install")
	}
	// The uninstall runs sc.exe inline: never a script from the per-user
	// folder, which the user can write and the elevated step would run.
	if strings.Contains(uninstall, "{app}") || strings.Contains(uninstall, ".ps1") {
		t.Error("UninstallPawnIO must not run a file from the per-user install folder elevated")
	}
	// One elevated step, the 64-bit PowerShell, the admin-only folder named
	// explicitly (a 32-bit PowerShell put the service under Program Files
	// (x86), eleven2go 2026-12-08).
	elevated := regexp.MustCompile(`(?ms)^procedure InstallPawnIO\b.*?^end;`).FindString(pawn)
	if strings.Count(elevated, "ShellExec('runas'") != 1 || !strings.Contains(elevated, `{sysnative}\WindowsPowerShell\v1.0\powershell.exe`) ||
		!strings.Contains(elevated, `-Dir "' + ExpandConstant('{commonpf64}\xOllama\membw')`) {
		t.Error("InstallPawnIO must make one elevated call, to the 64-bit PowerShell, naming the 64-bit Program Files folder")
	}
	// The elevated step runs in Windows PowerShell 5.1 with whatever
	// PSModulePath the installer's parent had: from PowerShell 7 that path
	// hides 5.1's own script modules, and Get-FileHash was "not recognized"
	// on the release runner (2026-12-19). No module-loaded hashing, and the
	// machine's path first.
	script := read("../xollama-membw.ps1")
	if regexp.MustCompile(`(?m)^[^#]*\bGet-FileHash\b`).MatchString(script) {
		t.Error("xollama-membw.ps1 must hash with .NET (Get-Sha256), not Get-FileHash, which a PowerShell 7 parent's PSModulePath hides")
	}
	if !strings.Contains(script, "$env:PSModulePath = [Environment]::GetEnvironmentVariable('PSModulePath', 'Machine')") {
		t.Error("xollama-membw.ps1 must take the machine's PSModulePath before any module command")
	}
	if !regexp.MustCompile(`(?m)^Source: "\.\\xollama-membw\.ps1"; Flags: dontcopy$`).MatchString(main) {
		t.Error("xollama-membw.ps1 must be extracted to {tmp} only (dontcopy), never installed in the per-user folder")
	}
	// Declared before its caller: Pascal resolves names in order.
	if strings.Index(main, `#include "xollama-pawnio.iss"`) > strings.Index(main, "procedure CurUninstallStepChanged") {
		t.Error("xollama-pawnio.iss must be included before CurUninstallStepChanged, which calls UninstallPawnIO")
	}
}

// PawnIO ships with opencoti's RAM-bandwidth service, which the pin does not
// carry yet (owner, 2026-12-09). PawnIOOffered in xollama.iss holds both back:
// at 0 the pawnio task is compiled out and InstallPawnIO returns before it
// asks for anything, in both installers.
func TestPawnIOIsOfferedOnlyWithPawnIOOffered(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		// A Windows checkout has CRLF line ends; the line anchors below expect LF.
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	main, pawn := read("../xollama.iss"), read("../xollama-pawnio.iss")
	def := regexp.MustCompile(`(?m)^#define PawnIOOffered ([01])$`).FindStringSubmatch(main)
	if def == nil {
		t.Fatal("xollama.iss must define PawnIOOffered 0 or 1")
	}
	if strings.Index(main, "#define PawnIOOffered") > strings.Index(main, "[Tasks]") {
		t.Error("PawnIOOffered must be defined before [Tasks]")
	}
	if !regexp.MustCompile(`(?m)^#if PawnIOOffered\r?\nName: "pawnio";.*\r?\n#endif$`).MatchString(main) {
		t.Error(`the pawnio task must be inside "#if PawnIOOffered"`)
	}
	install := regexp.MustCompile(`(?ms)^procedure InstallPawnIO\b.*?^end;`).FindString(pawn)
	if !regexp.MustCompile(`(?s)^procedure InstallPawnIO\(\);.*?\nbegin\r?\n  try\r?\n#if !PawnIOOffered\r?\n[^#]*\bexit;\r?\n#endif\r?\n    WantDriver := `).MatchString(install) {
		t.Error("InstallPawnIO must return before anything else when PawnIOOffered is 0")
	}
	if def[1] != "0" {
		t.Logf("PawnIOOffered is %s: PawnIO and the bandwidth service are offered", def[1])
	}
}
