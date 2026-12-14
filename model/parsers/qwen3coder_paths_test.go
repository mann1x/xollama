package parsers

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ollama/ollama/api"
)

func TestAPathsBackslashInAnArrayParameterStaysABackslash(t *testing.T) {
	array := api.PropertyType{"array"}
	cases := []struct {
		name string
		raw  string
		want any
	}{
		// pandorum 2026-10-15: Cerebriline's run_commands, as the model wrote it.
		{"relative exe", `[".\run_game.exe manic_miner.html"]`, []any{`.\run_game.exe manic_miner.html`}},
		{"parent dir", `["..\tools\build.cmd"]`, []any{`..\tools\build.cmd`}},
		{"drive", `["dir C:\tmp\new\results"]`, []any{`dir C:\tmp\new\results`}},
		{"after an escaped separator", `["type C:\\Users\\manni\new.txt"]`, []any{`type C:\Users\manni\new.txt`}},
		{"quoted path", `["cd \"C:\temp\" && .\run.bat"]`, []any{`cd "C:\temp" && .\run.bat`}},
		{"mixed in one call", `[".\run_game.exe x --dir C:\\tmp\\new"]`, []any{`.\run_game.exe x --dir C:\tmp\new`}},
		// Escapes that are prose or code stay what JSON says.
		{"prose newline", `["done.\nNext step"]`, []any{"done.\nNext step"}},
		{"list newline", `["- [x] find manic_miner.html\n- [ ] run it"]`, []any{"- [x] find manic_miner.html\n- [ ] run it"}},
		{"label colon", `["ratio:\tvalue"]`, []any{"ratio:\tvalue"}},
		{"code tab", `["a\tb", "x\ny"]`, []any{"a\tb", "x\ny"}},
		{"escaped backslash only", `["C:\\Users\\manni"]`, []any{`C:\Users\manni`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTypedToolValue(tc.raw, array)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseTypedToolValue(%s) mismatch (-want +got):\n%s", tc.raw, diff)
			}
		})
	}
}

func TestAPathsBackslashInAnObjectParameterStaysABackslash(t *testing.T) {
	got := parseTypedToolValue(`{"cwd": ".\build", "note": "ok.\nnext"}`, api.PropertyType{"object"})
	want := map[string]any{"cwd": `.\build`, "note": "ok.\nnext"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestAnUnescapedWindowsPathStillDecodesAsTheArrayTheSchemaAsks(t *testing.T) {
	array := api.PropertyType{"array"}
	cases := []struct {
		name string
		raw  string
		want any
	}{
		// pandorum 2026-12-14: Cerebriline's read_files, as the model wrote it.
		{
			"read_files from the trace",
			`[{"path": "c:\Users\manni\source\repos\test\manic_miner.html", "line_numbers": false}]`,
			[]any{map[string]any{"path": `c:\Users\manni\source\repos\test\manic_miner.html`, "line_numbers": false}},
		},
		{"every separator kept", `["C:\Users\manni\new\test.txt"]`, []any{`C:\Users\manni\new\test.txt`}},
		// A space ends a path token (the rule reads shell commands too), so an
		// escape after one is not taken for a separator: guessing it would turn
		// printf's "a b\tc" into a backslash. The tab is the known limit.
		{"a space ends the token", `["C:\Users\new folder\test.txt"]`, []any{"C:\\Users\\new folder\test.txt"}},
		{"\\u without hex", `["C:\users\bob"]`, []any{`C:\users\bob`}},
		{"half escaped", `["C:\\Users\manni\repos"]`, []any{`C:\Users\manni\repos`}},
		{"UNC", `["\\server\share\x"]`, []any{`\server\share\x`}},
		// Beside the path, prose keeps its escapes.
		{"prose beside a path", `["C:\Users\x", "line\nnext"]`, []any{`C:\Users\x`, "line\nnext"}},
		{"escaped quote beside a path", `["say \"hi\" in C:\Users"]`, []any{`say "hi" in C:\Users`}},
		{"regex", `["\d+\s"]`, []any{`\d+\s`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTypedToolValue(tc.raw, array)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseTypedToolValue(%s) mismatch (-want +got):\n%s", tc.raw, diff)
			}
		})
	}
}

func TestTheSecondReadingNeverChangesWhatAlreadyDecodedOrWasMeantAsText(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		typ  api.PropertyType
		want any
	}{
		// Valid JSON reads as before: a tab in code stays a tab.
		{"valid json", `["a\tb", "\u00e9"]`, api.PropertyType{"array"}, []any{"a\tb", "é"}},
		// A string is an answer the schema accepts: the raw text stays.
		{"string allowed", `["C:\Users\x"]`, api.PropertyType{"array", "string"}, `["C:\Users\x"]`},
		// Still not JSON after the repair: the raw text, as before.
		{"unterminated", `["C:\dir\"]`, api.PropertyType{"array"}, `["C:\dir\"]`},
		{"backslash outside a string", `[1, \x]`, api.PropertyType{"array"}, `[1, \x]`},
		{"no backslash", `[1, 2`, api.PropertyType{"array"}, `[1, 2`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTypedToolValue(tc.raw, tc.typ)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseTypedToolValue(%s) mismatch (-want +got):\n%s", tc.raw, diff)
			}
		})
	}
}

func TestAnUnescapedWindowsPathStillDecodesAsTheObjectTheSchemaAsks(t *testing.T) {
	got := parseTypedToolValue(`{"path": "c:\Users\manni\repos\test.txt", "n": 1}`, api.PropertyType{"object"})
	want := map[string]any{"path": `c:\Users\manni\repos\test.txt`, "n": float64(1)}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
