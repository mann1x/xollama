package parsers

import (
	"encoding/json"
	"log/slog"
	"strings"
)

// A Qwen model writes an array or object parameter as JSON text inside its
// <parameter=...> tag, and copies a Windows path from the prompt as it reads
// it: `[".\run_game.exe manic_miner.html"]`. That is valid JSON whose "\r" is a
// carriage return, so the tool ran "." and then "un_game.exe ..." on a new
// line (pandorum, 2026-10-15, Cerebriline's run_commands). Any of \r \t \n \b
// \f does the same (C:\tmp, .\new, ...); other letters (\U, \m) are invalid
// JSON and already fell back to the raw text (tool-path-backslash hook).
//
// keepPathBackslashes doubles the backslash of such an escape when it sits
// where only a path puts one, so the decoded string keeps the backslash. A
// "\n" in prose or code ("done.\nNext", "a\tb") is left an escape.

// pathEscapeLetters are the JSON escapes that are also the first letter of a
// path segment.
const pathEscapeLetters = "rtnbf"

// toolJSON is the text an array or object parameter is decoded from.
//
// The first reading is the one the hook always made: the raw text with
// keepPathBackslashes applied. Only when that is not JSON, and only when a
// string is not a type the parameter accepts, is a second reading tried. Then
// the raw text would reach the tool as a string where the schema asks for an
// array or object, and that call cannot work: a model that copied
// `"c:\Users\manni\..."` from the prompt unescaped (pandorum, 2026-12-14,
// Cerebriline's read_files) wrote `\U` and `\m`, which are no JSON escape.
//
// The second reading doubles only a backslash that begins an invalid escape
// (escapeInvalidBackslashes), which JSON gives no other meaning, and then lets
// the path rule see the token as the Windows path it now plainly is, so the
// valid-looking `\r` of `\repos` and `\t` of `\test` keep their backslash
// too. Text that was JSON reads the same; a parameter that accepts a string
// keeps the raw text; text the second reading cannot make JSON either is left
// as the first reading, which fails as it did.
func toolJSON(raw string, stringAllowed bool) []byte {
	first := []byte(keepPathBackslashes(raw))
	if stringAllowed || json.Valid(first) {
		return first
	}
	fixed, changed := escapeInvalidBackslashes(raw)
	if !changed {
		return first
	}
	second := []byte(keepPathEscapes(fixed, pathEscapeLetters+"u"))
	if !json.Valid(second) {
		return first
	}
	slog.Debug("qwen tool call: kept the backslashes of an unescaped Windows path", "raw", raw)
	return second
}

// escapeInvalidBackslashes doubles each backslash inside a JSON string
// literal that does not begin a valid escape: anything but \" \\ \/ \b \f \n
// \r \t and \u followed by four hex digits. A valid escape, and any backslash
// outside a string, is left as written. It reports whether it changed raw.
func escapeInvalidBackslashes(raw string) (string, bool) {
	if !strings.Contains(raw, `\`) {
		return raw, false
	}
	var b strings.Builder
	b.Grow(len(raw) + 8)
	changed := false
	inString := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case c == '"':
			inString = !inString
			b.WriteByte(c)
		case c == '\\' && inString:
			if i+1 >= len(raw) {
				b.WriteByte(c)
				continue
			}
			if validEscape(raw[i+1:]) {
				b.WriteByte(c)
				b.WriteByte(raw[i+1])
				i++
				continue
			}
			b.WriteString(`\\`)
			changed = true
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), changed
}

// validEscape reports whether rest, the text after a backslash, begins a
// valid JSON escape.
func validEscape(rest string) bool {
	switch rest[0] {
	case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		return true
	case 'u':
		if len(rest) < 5 {
			return false
		}
		for _, h := range []byte(rest[1:5]) {
			if !(h >= '0' && h <= '9' || h >= 'a' && h <= 'f' || h >= 'A' && h <= 'F') {
				return false
			}
		}
		return true
	}
	return false
}

func keepPathBackslashes(raw string) string {
	return keepPathEscapes(raw, pathEscapeLetters)
}

// keepPathEscapes is keepPathBackslashes for the escape letters given.
func keepPathEscapes(raw, letters string) string {
	if !strings.Contains(raw, `\`) {
		return raw
	}
	var b strings.Builder
	b.Grow(len(raw) + 8)
	inString := false
	start := 0 // where the current string literal's text begins in b
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if !inString {
			if c == '"' {
				inString = true
				b.WriteByte(c)
				start = b.Len()
				continue
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case '"':
			inString = false
			b.WriteByte(c)
		case '\\':
			if i+1 >= len(raw) {
				b.WriteByte(c)
				continue
			}
			next := raw[i+1]
			if strings.IndexByte(letters, next) >= 0 && i+2 < len(raw) && isPathChar(raw[i+2]) && afterPathPrefix(b.String()[start:]) {
				b.WriteString(`\\`)
				b.WriteByte(next)
			} else {
				b.WriteByte(c)
				b.WriteByte(next)
			}
			i++
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// afterPathPrefix reports whether the string text written so far ends where a
// Windows path puts a separator: a relative start (".", ".."), a drive ("C:"),
// or anywhere in a token that already is such a path (".\\", "..\\",
// "\\\\", "C:\\"). Each must begin a token, so "done." or "ratio:" in prose
// does not qualify, and a Unix path, which has no backslash, never does:
// "cd /tmp\nls" keeps its newline.
func afterPathPrefix(text string) bool {
	switch {
	case strings.HasSuffix(text, ".."):
		return tokenStart(text, len(text)-2)
	case strings.HasSuffix(text, "."):
		return tokenStart(text, len(text)-1)
	case len(text) >= 2 && text[len(text)-1] == ':' && isLetter(text[len(text)-2]):
		return tokenStart(text, len(text)-2)
	}
	return windowsPathToken(text)
}

// windowsPathToken reports whether the token that ends text began as a
// Windows path. text is raw JSON, so a separator in it is the two bytes \\.
func windowsPathToken(text string) bool {
	tok := text[strings.LastIndexAny(text, tokenDelimiters)+1:]
	return strings.HasPrefix(tok, `.\\`) || strings.HasPrefix(tok, `..\\`) || strings.HasPrefix(tok, `\\`) ||
		(len(tok) >= 4 && isLetter(tok[0]) && tok[1] == ':' && tok[2:4] == `\\`)
}

// tokenDelimiters end a token in a shell command or an argument list.
const tokenDelimiters = " \t'=(\"&;|"

// tokenStart reports whether position i of text begins a token.
func tokenStart(text string, i int) bool {
	if i == 0 {
		return true
	}
	return strings.IndexByte(tokenDelimiters, text[i-1]) >= 0
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isPathChar(c byte) bool {
	return isLetter(c) || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.'
}
