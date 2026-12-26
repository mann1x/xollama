package parsers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/logutil"
)

type Gemma4ParserState int

const (
	Gemma4CollectingContent Gemma4ParserState = iota
	Gemma4CollectingThinking
	Gemma4CollectingToolCall
	Gemma4IgnoringPostToolCallNoise
)

const (
	gemma4ThinkingOpenTag  = "<|channel>"
	gemma4ThinkingCloseTag = "<channel|>"
	gemma4ToolCallOpenTag  = "<|tool_call>"
	gemma4ToolCallCloseTag = "<tool_call|>"
	gemma4ToolResponseTag  = "<|tool_response>"
	gemma4StringDelimiter  = `<|"|>`
	// The channel this parser treats as thinking, as the model names it after
	// the opening tag.
	gemma4ThinkingChannelName = "thought"
)

var gemma4QuotedStringRe = regexp.MustCompile(`(?s)<\|"\|>(.*?)<\|"\|>`)

type Gemma4Parser struct {
	state                 Gemma4ParserState
	buffer                strings.Builder
	tools                 []api.Tool
	callIndex             int
	hasThinkingSupport    bool
	thinkingEnabled       bool // true when both model supports and user requested thinking
	contentPrefill        bool // true when the prompt continues assistant content
	needsChannelNameStrip bool // true when we just entered thinking and need to strip "thought\n"
	// True immediately after a thinking block closed. A block closed by the
	// reasoning-budget sampler is closed between the model's <|channel> token
	// and the "thought\n" header it was about to write, so that header arrives
	// with the block already over and would otherwise be emitted as the answer.
	strayChannelName bool
	// True after a channel re-opened inside the open one (see
	// Gemma4CollectingThinking): the thinking on either side of it is one
	// block, so the next thinking written starts on a new line.
	reopenedChannel bool
}

func (p *Gemma4Parser) HasToolSupport() bool {
	return true
}

func (p *Gemma4Parser) HasThinkingSupport() bool {
	return p.hasThinkingSupport
}

func (p *Gemma4Parser) ThinkingClose() []string {
	if p.thinkingEnabled && !p.contentPrefill {
		return []string{gemma4ThinkingCloseTag}
	}
	return nil
}

// ThinkingTags reports the delimiters of this parser's thinking block so a
// thinking-token budget can force the block closed. The opening tag is the
// bare <|channel> special token rather than the "<|channel>thought" header
// llama.cpp matches on: both open the block, but a single special token cannot
// be split differently by the tokenizer, so the budget always engages.
func (p *Gemma4Parser) ThinkingTags() (string, string) {
	return gemma4ThinkingOpenTag, gemma4ThinkingCloseTag
}

// ToolCallTags reports the delimiters of this parser's tool calls, so a
// response-wide thinking budget can forgive what was spent getting to one.
func (p *Gemma4Parser) ToolCallTags() (string, string) {
	return gemma4ToolCallOpenTag, gemma4ToolCallCloseTag
}

func (p *Gemma4Parser) PreservedTokens() []string {
	return []string{
		gemma4ThinkingOpenTag,
		gemma4ThinkingCloseTag,
		gemma4ToolCallOpenTag,
		gemma4ToolCallCloseTag,
		gemma4ToolResponseTag,
		gemma4StringDelimiter,
	}
}

// gemma4UnreadableToolCall is what a tool call becomes when it cannot be read.
//
// Not repaired, on purpose. A malformed call is usually a degenerate one -- the
// run this was taken from has a sibling whose `new_text` is `text=text=text=`
// repeated -- and a repair that makes such a call well-formed hands the
// degenerate fragment to the tool, which for an edit means writing it into the
// user's file. A call the parser cannot read is a call that must not run.
//
// But it must not vanish either, which is what used to happen: the warning went
// to the server log and the client received a turn with no tool call and no
// content, so nothing downstream could tell a malformed call from a silent
// model. Returning the raw text keeps the turn intact, lets a client that scans
// for an unparsed tool call recognise one, and shows the model its own output
// so the retry has something to correct.
func gemma4UnreadableToolCall(s string) string {
	return gemma4ToolCallOpenTag + s + gemma4ToolCallCloseTag
}

func (p *Gemma4Parser) Init(tools []api.Tool, lastMessage *api.Message, thinkValue *api.ThinkValue) []api.Tool {
	p.tools = tools
	p.callIndex = 0

	p.contentPrefill = lastMessage != nil && lastMessage.Role == "assistant" && lastMessage.Content != ""

	p.thinkingEnabled = p.HasThinkingSupport() && (thinkValue != nil && thinkValue.Bool())

	if !p.thinkingEnabled {
		p.state = Gemma4CollectingContent
		return tools
	}

	if lastMessage != nil && lastMessage.Role == "tool" {
		p.state = Gemma4CollectingThinking
		p.needsChannelNameStrip = false
		return tools
	}

	if p.contentPrefill {
		p.state = Gemma4CollectingContent
		return tools
	}

	// When thinking is enabled, start in content mode but we'll switch to
	// thinking when we see <|channel>. The model typically starts with
	// <|channel> immediately when thinking is enabled.
	p.state = Gemma4CollectingContent
	return tools
}

type gemma4Event interface {
	isGemma4Event()
}

type gemma4EventThinkingContent struct {
	content string
}

type gemma4EventContent struct {
	content string
}

// gemma4EventRawToolCall is the text between <|tool_call> and <tool_call|>,
// parsed in Add. A call that cannot be read is returned there as content, see
// gemma4UnreadableToolCall.
type gemma4EventRawToolCall struct {
	content string
	// closed is set when the model emitted the closing tag itself, so the call
	// is finished rather than cut off by a token limit.
	closed bool
}

func (gemma4EventThinkingContent) isGemma4Event() {}
func (gemma4EventContent) isGemma4Event()         {}
func (gemma4EventRawToolCall) isGemma4Event()     {}

func (p *Gemma4Parser) Add(s string, done bool) (content string, thinking string, calls []api.ToolCall, err error) {
	p.buffer.WriteString(s)
	events := p.parseEvents(done)

	var toolCalls []api.ToolCall
	var contentSb strings.Builder
	var thinkingSb strings.Builder
	for _, event := range events {
		switch event := event.(type) {
		case gemma4EventRawToolCall:
			parse := parseGemma4ToolCall
			if event.closed {
				parse = parseGemma4ClosedToolCall
			}
			toolCall, err := parse(event.content, p.tools)
			if err != nil {
				slog.Warn("gemma4 tool call parsing failed", "error", err)
				logutil.Trace("gemma4 tool call parsing failed", "content", event.content)
				contentSb.WriteString(gemma4UnreadableToolCall(event.content))
				continue
			}
			toolCalls = append(toolCalls, toolCall)
		case gemma4EventThinkingContent:
			if p.thinkingEnabled {
				thinkingSb.WriteString(event.content)
			}
			// When thinking is disabled, silently discard channel content
		case gemma4EventContent:
			contentSb.WriteString(event.content)
		}
	}

	for i := range toolCalls {
		toolCalls[i].Function.Index = p.callIndex
		p.callIndex++
	}

	return contentSb.String(), thinkingSb.String(), toolCalls, nil
}

func (p *Gemma4Parser) parseEvents(done bool) []gemma4Event {
	var all []gemma4Event

	keepLooping := true
	for keepLooping {
		var events []gemma4Event
		events, keepLooping = p.eat(done)
		if len(events) > 0 {
			all = append(all, events...)
		}
	}

	return all
}

// earliestTag returns the tag that starts first in bufStr and its index, or
// "" and -1 when none of the tags is present.
func earliestTag(bufStr string, tags ...string) (string, int) {
	found, at := "", -1
	for _, tag := range tags {
		if idx := strings.Index(bufStr, tag); idx != -1 && (at == -1 || idx < at) {
			found, at = tag, idx
		}
	}
	return found, at
}

// longestOverlap returns the longest overlap between the suffix of bufStr and
// a prefix of any of the given tags.
// thinkingEvent emits thinking, starting it on a new line when it continues a
// block the model re-opened.
func (p *Gemma4Parser) thinkingEvent(content string) gemma4EventThinkingContent {
	if p.reopenedChannel {
		p.reopenedChannel = false
		content = "\n" + strings.TrimLeftFunc(content, unicode.IsSpace)
	}
	return gemma4EventThinkingContent{content: content}
}

// gemma4ChannelNameLen measures the channel name after an opening tag: the
// bytes to strip, 0 for none, or -1 while the buffer could still become one.
// Gemma 4 writes "thought\n"; a re-opened channel has also been seen as
// "<thought>" and, at the very end of a stream, as a bare "thought".
func gemma4ChannelNameLen(buf string, done bool) int {
	for _, name := range []string{"thought\n", "<thought>\n", "<thought>"} {
		if strings.HasPrefix(buf, name) {
			return len(name)
		}
	}
	if done {
		if buf == gemma4ThinkingChannelName {
			return len(buf)
		}
		return 0
	}
	for _, name := range []string{"thought\n", "<thought>\n"} {
		if strings.HasPrefix(name, buf) {
			return -1
		}
	}
	return 0
}

func longestOverlap(bufStr string, tags ...string) int {
	maxOverlap := 0
	for _, tag := range tags {
		if o := overlap(bufStr, tag); o > maxOverlap {
			maxOverlap = o
		}
	}
	return maxOverlap
}

func (p *Gemma4Parser) eat(done bool) ([]gemma4Event, bool) {
	var events []gemma4Event
	bufStr := p.buffer.String()
	if bufStr == "" {
		return events, false
	}

	switch p.state {
	case Gemma4CollectingContent:
		// A channel header orphaned by the block closing under it.
		//
		// The reasoning-budget sampler forces its message and the closing tag
		// the moment the budget is gone, and the moment it can see the budget
		// is gone is the model's <|channel> token -- before the "thought\n"
		// header that follows it has been written. The model writes it anyway,
		// into a block that is already closed, and it reads on screen as the
		// word "thought" sitting after the budget message. Measured live on
		// gemma4 with a 16,000-token budget.
		if p.strayChannelName {
			if stripped, ok := strings.CutPrefix(bufStr, gemma4ThinkingChannelName); ok {
				bufStr = strings.TrimLeftFunc(stripped, unicode.IsSpace)
				p.buffer.Reset()
				p.buffer.WriteString(bufStr)
				p.strayChannelName = false
			} else if !done && strings.HasPrefix(gemma4ThinkingChannelName, bufStr) {
				// Split across chunks: "thou" now, the rest next.
				return events, false
			} else {
				p.strayChannelName = false
			}
		}

		// The buffer can hold more than one tag. Handle the one that starts
		// first; checking the tags in a fixed order would emit an earlier tag,
		// or a whole tool call, as content.
		tag, idx := earliestTag(bufStr, gemma4ThinkingOpenTag, gemma4ThinkingCloseTag, gemma4ToolCallOpenTag)

		// Check for thinking open tag
		if tag == gemma4ThinkingOpenTag {
			contentBefore := bufStr[:idx]
			remaining := bufStr[idx+len(gemma4ThinkingOpenTag):]

			p.buffer.Reset()
			p.buffer.WriteString(remaining)
			p.state = Gemma4CollectingThinking
			p.needsChannelNameStrip = true

			if contentBefore = strings.TrimRightFunc(contentBefore, unicode.IsSpace); len(contentBefore) > 0 {
				events = append(events, gemma4EventContent{content: contentBefore})
			}
			return events, true
		}

		// A thinking close tag with no matching open tag is a control token that
		// escaped its block: the model emitted one spuriously, or it closed a
		// block the prompt primed but this parser was not initialized to track.
		// It is in PreservedTokens, so it is never legitimate assistant text --
		// emitting it verbatim leaks the tag, and the reasoning that preceded
		// it, into content. Drop it and keep collecting content, the same way
		// Gemma4IgnoringPostToolCallNoise drops a stray <tool_call|>.
		if tag == gemma4ThinkingCloseTag {
			contentBefore := bufStr[:idx]
			remaining := bufStr[idx+len(gemma4ThinkingCloseTag):]

			p.buffer.Reset()
			p.buffer.WriteString(remaining)

			if contentBefore = strings.TrimRightFunc(contentBefore, unicode.IsSpace); len(contentBefore) > 0 {
				events = append(events, gemma4EventContent{content: contentBefore})
			}
			return events, true
		}

		// Check for tool call open tag
		if tag == gemma4ToolCallOpenTag {
			contentBefore := bufStr[:idx]
			remaining := bufStr[idx+len(gemma4ToolCallOpenTag):]

			p.buffer.Reset()
			p.buffer.WriteString(remaining)
			p.state = Gemma4CollectingToolCall

			if contentBefore = strings.TrimRightFunc(contentBefore, unicode.IsSpace); len(contentBefore) > 0 {
				events = append(events, gemma4EventContent{content: contentBefore})
			}
			return events, true
		}

		// Check for partial tag overlap
		if !done {
			if overlapLen := longestOverlap(bufStr, gemma4ThinkingOpenTag, gemma4ToolCallOpenTag, gemma4ThinkingCloseTag); overlapLen > 0 {
				beforePartialTag := bufStr[:len(bufStr)-overlapLen]
				trailingLen := trailingWhitespaceLen(beforePartialTag)
				ambiguousStart := len(beforePartialTag) - trailingLen

				unambiguous := bufStr[:ambiguousStart]
				ambiguous := bufStr[ambiguousStart:]
				p.buffer.Reset()
				p.buffer.WriteString(ambiguous)
				if len(unambiguous) > 0 {
					events = append(events, gemma4EventContent{content: unambiguous})
				}
				return events, false
			}
		}

		// No tags found, emit all content
		p.buffer.Reset()
		if len(bufStr) > 0 {
			events = append(events, gemma4EventContent{content: bufStr})
		}
		return events, false

	case Gemma4CollectingThinking:
		// Strip channel name (e.g., "thought\n") after <|channel>.
		// Gemma 4 format: <|channel>thought\n...content...<channel|>
		// In streaming mode, "thought" and "\n" may arrive in separate chunks.
		if p.needsChannelNameStrip {
			if name := gemma4ChannelNameLen(bufStr, done); name > 0 {
				bufStr = bufStr[name:]
				p.buffer.Reset()
				p.buffer.WriteString(bufStr)
				p.needsChannelNameStrip = false
			} else if name < 0 {
				// Partial match — wait for more data.
				return events, false
			} else {
				// No match (different channel name or no newline) — don't strip.
				p.needsChannelNameStrip = false
			}
		}

		// A tool call can open before the thinking channel is closed. The model
		// is supposed to emit <channel|> first, and usually does -- but when it
		// does not, this state used to scan for the close tag alone and the
		// whole call was collected as reasoning. Captured verbatim at the end
		// of a 17,325-character thinking block:
		//
		//   Let's go.<|tool_call>call:editor{end_line:91,...}<tool_call|><|tool_response>
		//
		// Complete, well-formed, and invisible: the caller saw a turn with no
		// tool calls, so the run ended and the edit was never made. Content
		// state has always checked for both tags; this makes thinking state
		// symmetric with it. Whichever tag comes first wins, so a close tag
		// followed by a call still takes the ordinary path below.
		closeIdx := strings.Index(bufStr, gemma4ThinkingCloseTag)
		toolIdx := strings.Index(bufStr, gemma4ToolCallOpenTag)
		reopenIdx := strings.Index(bufStr, gemma4ThinkingOpenTag)
		if toolIdx != -1 && (closeIdx == -1 || toolIdx < closeIdx) && (reopenIdx == -1 || toolIdx < reopenIdx) {
			thinking := strings.TrimRightFunc(bufStr[:toolIdx], unicode.IsSpace)
			remaining := bufStr[toolIdx+len(gemma4ToolCallOpenTag):]

			p.buffer.Reset()
			p.buffer.WriteString(remaining)
			p.state = Gemma4CollectingToolCall

			if len(thinking) > 0 {
				events = append(events, p.thinkingEvent(thinking))
			}
			return events, true
		}

		// The opening tag again, inside the channel it opened. The model writes
		// it when it means to close the block or to begin another thought, and
		// this state used to pass it through with its channel name, so the
		// reasoning carried a literal "<|channel>thought" -- captured 2026-10-16
		// at the end of two blocks of one agentic run ("Let's do it.\n<|channel>
		// thought"), and once as "<|channel><thought>". There is one thinking
		// channel: drop the tag and its name, and keep collecting the same one.
		if reopenIdx != -1 && (closeIdx == -1 || reopenIdx < closeIdx) {
			thinking := strings.TrimRightFunc(bufStr[:reopenIdx], unicode.IsSpace)
			p.buffer.Reset()
			p.buffer.WriteString(bufStr[reopenIdx+len(gemma4ThinkingOpenTag):])
			p.needsChannelNameStrip = true
			if len(thinking) > 0 {
				events = append(events, p.thinkingEvent(thinking))
			}
			p.reopenedChannel = true
			return events, true
		}

		if closeIdx != -1 {
			split := strings.SplitN(bufStr, gemma4ThinkingCloseTag, 2)
			thinking := strings.TrimRightFunc(split[0], unicode.IsSpace)
			remaining := strings.TrimLeftFunc(split[1], unicode.IsSpace)

			p.buffer.Reset()
			p.buffer.WriteString(remaining)
			p.state = Gemma4CollectingContent
			p.strayChannelName = true

			if len(thinking) > 0 {
				events = append(events, p.thinkingEvent(thinking))
			}
			return events, true
		}

		// Check for a partial close tag -- or a partial tool-call open tag,
		// which streams in across chunks exactly the same way and would
		// otherwise have its prefix emitted as reasoning before it completed.
		if !done {
			if overlapLen := longestOverlap(bufStr, gemma4ThinkingCloseTag, gemma4ToolCallOpenTag, gemma4ThinkingOpenTag); overlapLen > 0 {
				beforePartialTag := bufStr[:len(bufStr)-overlapLen]
				trailingLen := trailingWhitespaceLen(beforePartialTag)
				ambiguousStart := len(beforePartialTag) - trailingLen

				unambiguous := bufStr[:ambiguousStart]
				ambiguous := bufStr[ambiguousStart:]
				p.buffer.Reset()
				p.buffer.WriteString(ambiguous)
				if len(unambiguous) > 0 {
					events = append(events, p.thinkingEvent(unambiguous))
				}
				return events, false
			}
		}

		// No close tag, emit thinking content (hold back trailing whitespace)
		if !done {
			whitespaceLen := trailingWhitespaceLen(bufStr)
			ambiguousStart := len(bufStr) - whitespaceLen

			unambiguous := bufStr[:ambiguousStart]
			ambiguous := bufStr[ambiguousStart:]
			p.buffer.Reset()
			p.buffer.WriteString(ambiguous)
			if len(unambiguous) > 0 {
				events = append(events, p.thinkingEvent(unambiguous))
			}
		} else {
			p.buffer.Reset()
			if len(bufStr) > 0 {
				events = append(events, p.thinkingEvent(bufStr))
			}
		}
		return events, false

	case Gemma4CollectingToolCall:
		if idx := strings.Index(bufStr, gemma4ToolCallCloseTag); idx != -1 {
			toolCallContent := bufStr[:idx]
			remaining := bufStr[idx+len(gemma4ToolCallCloseTag):]
			remaining = strings.TrimLeftFunc(remaining, unicode.IsSpace)

			p.buffer.Reset()
			p.buffer.WriteString(remaining)
			p.state = Gemma4IgnoringPostToolCallNoise

			events = append(events, gemma4EventRawToolCall{content: toolCallContent, closed: true})
			return events, true
		}

		// If done, flush any accumulated tool call content even without closing tag.
		// The model may hit a stop token before emitting <tool_call|>.
		if done && len(bufStr) > 0 {
			p.buffer.Reset()
			p.state = Gemma4CollectingContent
			events = append(events, gemma4EventRawToolCall{content: bufStr})
			return events, false
		}

		// Wait for closing tag
		return events, false

	case Gemma4IgnoringPostToolCallNoise:
		// We've observed Gemma 4 occasionally emitting extra <tool_call|> tags
		// after a valid tool call. We suppress those leading control tags in this
		// immediate post-tool-call state so they do not leak into assistant
		// content. The tradeoff is that if the model intentionally begins its next
		// content span with one of those literal strings, we will erroneously
		// treat it as noise and drop it. We also suppress a leading
		// <|tool_response> marker here because the updated upstream parser/template
		// uses it as a post-tool-call boundary.
		bufStr = strings.TrimLeftFunc(bufStr, unicode.IsSpace)
		p.buffer.Reset()
		p.buffer.WriteString(bufStr)

		for {
			switch {
			case strings.HasPrefix(bufStr, gemma4ToolCallCloseTag):
				bufStr = strings.TrimLeftFunc(bufStr[len(gemma4ToolCallCloseTag):], unicode.IsSpace)
			case strings.HasPrefix(bufStr, gemma4ToolResponseTag):
				bufStr = strings.TrimLeftFunc(bufStr[len(gemma4ToolResponseTag):], unicode.IsSpace)
			default:
				p.buffer.Reset()
				p.buffer.WriteString(bufStr)
				goto strippedPostToolCallNoise
			}

			p.buffer.Reset()
			p.buffer.WriteString(bufStr)
		}

	strippedPostToolCallNoise:
		if bufStr == "" {
			return events, false
		}

		if strings.HasPrefix(gemma4ToolCallCloseTag, bufStr) || strings.HasPrefix(gemma4ToolResponseTag, bufStr) {
			if done {
				p.buffer.Reset()
				p.state = Gemma4CollectingContent
			}
			return events, false
		}

		p.state = Gemma4CollectingContent
		return events, true
	}

	return events, false
}

// parseGemma4ToolCall parses a tool call in Gemma 4 format:
// call:NAME{key:value,key:value}
// parseGemma4ClosedToolCall parses a tool call the model finished: its closing
// tag was emitted, so the call is not truncated and a missing final brace is a
// formatting slip rather than an argument that never arrived.
//
// The general repair path deliberately leaves an unclosed object alone, because
// closing one that a token limit cut short would turn a partial call into a
// plausible-looking call with arguments missing. That reasoning does not apply
// once the model has closed the call itself, and the case is common enough to
// matter: one missing brace otherwise costs the whole call, which reaches the
// caller as an empty response with the tool call silently dropped.
func parseGemma4ClosedToolCall(content string, tools []api.Tool) (api.ToolCall, error) {
	toolCall, err := parseGemma4ToolCall(content, tools)
	if err == nil {
		return toolCall, nil
	}

	open := strings.Index(content, "{")
	if open == -1 {
		return api.ToolCall{}, err
	}

	closed := content[:open] + repairGemma4MissingObjectClose(content[open:])
	if closed == content {
		return api.ToolCall{}, err
	}

	if toolCall, retryErr := parseGemma4ToolCall(closed, tools); retryErr == nil {
		return toolCall, nil
	}
	return api.ToolCall{}, err
}

func parseGemma4ToolCall(content string, tools []api.Tool) (api.ToolCall, error) {
	// Expected format: call:NAME{args}
	if !strings.HasPrefix(content, "call:") {
		return api.ToolCall{}, errors.New("expected 'call:' prefix")
	}
	content = content[len("call:"):]

	// Find the opening brace for args
	braceIdx := strings.Index(content, "{")
	if braceIdx == -1 {
		return api.ToolCall{}, errors.New("expected '{' in tool call")
	}

	toolName := strings.TrimSpace(content[:braceIdx])
	argsStr := content[braceIdx:]

	// Convert Gemma 4 argument format to JSON
	jsonStr := gemma4ArgsToJSON(argsStr)

	var args api.ToolCallFunctionArguments
	if err := json.Unmarshal([]byte(jsonStr), &args); err != nil {
		repairedArgs, repairErr := repairGemma4ToolCallArgs(argsStr, toolName, tools)
		if repairErr != nil {
			return api.ToolCall{}, fmt.Errorf("invalid arguments in call to tool %q: %w", toolName, errors.Join(err, repairErr))
		}
		args = repairedArgs
	}

	// Checked after any repair, because a repair can close a string exactly
	// where the swallowed name ends.
	if key, ok := gemma4SwallowedKey(args.ToMap()); ok {
		return api.ToolCall{}, fmt.Errorf("gemma4 tool call %s: a string argument ends in \",%s:\" and the call has no %q -- the next argument's name was written inside the value; rejected, not repaired", toolName, key, key)
	}

	return api.ToolCall{
		Function: api.ToolCallFunction{
			Name:      toolName,
			Arguments: args,
		},
	}, nil
}

// gemma4SwallowedKeyRe matches a value whose last characters are an argument
// name and its colon, glued to a comma: the model wrote the next argument's
// name inside the string and closed the string after it. Gemma writes ",key:"
// with no space; prose writes ", then:", so a space after the comma does not
// match.
var gemma4SwallowedKeyRe = regexp.MustCompile(`,([A-Za-z_][A-Za-z0-9_]*):$`)

// gemma4SwallowedKey reports a string value, in this object or any object
// nested in it, that ends in ",<name>:" where <name> is not a key of the same
// object. The value the model meant for <name> was never generated, so there
// is nothing to repair: writing the call would put the name into a file and
// leave the argument out. The same rule as opencoti's engine-side check
// (bug-3541, gemma4-argument-bleed), so the call is judged the same whichever
// parser reads it.
func gemma4SwallowedKey(obj map[string]any) (string, bool) {
	for _, value := range obj {
		switch v := value.(type) {
		case string:
			m := gemma4SwallowedKeyRe.FindStringSubmatch(strings.TrimRightFunc(v, unicode.IsSpace))
			if m == nil {
				continue
			}
			if _, present := obj[m[1]]; !present {
				return m[1], true
			}
		case map[string]any:
			if key, ok := gemma4SwallowedKey(v); ok {
				return key, true
			}
		case []any:
			for _, item := range v {
				if nested, isObj := item.(map[string]any); isObj {
					if key, ok := gemma4SwallowedKey(nested); ok {
						return key, true
					}
				}
			}
		}
	}
	return "", false
}

// gemma4ArgsToJSON converts Gemma 4's custom argument format to valid JSON.
func gemma4ArgsToJSON(s string) string {
	var quotedStrings []string
	text := gemma4QuotedStringRe.ReplaceAllStringFunc(s, func(match string) string {
		submatches := gemma4QuotedStringRe.FindStringSubmatch(match)
		quotedStrings = append(quotedStrings, submatches[1])
		return "\x00" + string(rune(len(quotedStrings)-1)) + "\x00"
	})

	text = quoteGemma4BareKeys(text)

	for i, value := range quotedStrings {
		escaped, _ := json.Marshal(value)
		text = strings.ReplaceAll(text, "\x00"+string(rune(i))+"\x00", string(escaped))
	}

	return text
}

func quoteGemma4BareKeys(s string) string {
	var sb strings.Builder
	sb.Grow(len(s) + 16)

	for i := 0; i < len(s); {
		if s[i] == '"' {
			if end := gemma4JSONQuotedStringEnd(s, i); end != -1 {
				sb.WriteString(s[i:end])
				i = end
				continue
			}
		}

		if s[i] != '{' && s[i] != ',' {
			sb.WriteByte(s[i])
			i++
			continue
		}

		sb.WriteByte(s[i])
		i++

		spaceStart := i
		i = gemma4SkipSpace(s, i)
		sb.WriteString(s[spaceStart:i])

		keyEnd := gemma4BareKeyEnd(s, i)
		if keyEnd > i && keyEnd < len(s) && s[keyEnd] == ':' {
			sb.WriteByte('"')
			sb.WriteString(s[i:keyEnd])
			sb.WriteByte('"')
			sb.WriteByte(':')
			i = keyEnd + 1
			continue
		}
	}

	return sb.String()
}

func gemma4BareKeyEnd(s string, start int) int {
	i := start
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			break
		}
		i += size
	}
	return i
}

// repairGemma4ToolCallArgs is a best-effort repair after strict parsing fails.
// For example, if the model emits an unclosed gemma string as the last value,
// we can repair it by closing it with the gemma string delimiter.
func repairGemma4ToolCallArgs(argsStr, toolName string, tools []api.Tool) (api.ToolCallFunctionArguments, error) {
	for _, candidate := range gemma4RepairCandidates(argsStr, toolName, tools) {
		jsonStr := gemma4ArgsToJSON(candidate)

		var args api.ToolCallFunctionArguments
		if err := json.Unmarshal([]byte(jsonStr), &args); err == nil {
			return args, nil
		}
	}

	return api.ToolCallFunctionArguments{}, errors.New("repair failed to produce valid JSON arguments")
}

func gemma4ToolProperties(toolName string, tools []api.Tool) *api.ToolPropertiesMap {
	for i := range tools {
		if tools[i].Function.Name == toolName {
			return tools[i].Function.Parameters.Properties
		}
	}
	return nil
}

// gemma4RepairCandidates returns the small set of repaired argument strings we
// are willing to try after strict parsing fails. Each candidate still has to
// pass the normal Gemma4-to-JSON conversion and JSON unmarshal before it is used.
func gemma4RepairCandidates(argsStr, toolName string, tools []api.Tool) []string {
	seen := map[string]bool{}
	var candidates []string
	addCandidate := func(candidate string, allowMissingObjectClose bool) {
		original := candidate
		candidate = repairGemma4SingleQuotedValues(candidate)
		candidate = repairGemma4MissingStringDelimiter(candidate)
		if allowMissingObjectClose || candidate != original {
			candidate = repairGemma4MissingObjectClose(candidate)
		}
		if !seen[candidate] {
			candidates = append(candidates, candidate)
			seen[candidate] = true
		}
	}

	addCandidate(argsStr, false)
	if closed, ok := repairGemma4UnclosedObjectInArray(argsStr); ok {
		addCandidate(closed, false)
	}
	if raw, ok := repairGemma4RawTerminalStringValue(argsStr, toolName, tools); ok {
		addCandidate(raw, true)
	}

	return candidates
}

// repairGemma4UnclosedObjectInArray adds the "}" the model left out when it
// closes an array while an object inside it is still open:
//
//	{items:[{label:<|"|>a<|"|>]}  ->  {items:[{label:<|"|>a<|"|>}]}
//
// It fixes only the first occurrence.
func repairGemma4UnclosedObjectInArray(s string) (string, bool) {
	var open []byte // the '{' and '[' not yet closed, innermost last
	for i := 0; i < len(s); i++ {
		if end := gemma4StringEnd(s, i); end != -1 {
			i = end - 1 // skip the string; brackets inside it don't count
			continue
		}

		switch s[i] {
		case '{', '[':
			open = append(open, s[i])
		case '}', ']':
			n := len(open)
			if s[i] == ']' && n >= 2 && open[n-1] == '{' && open[n-2] == '[' {
				return s[:i] + "}" + s[i:], true
			}
			if n == 0 {
				return s, false
			}
			open = open[:n-1]
		}
	}
	return s, false
}

// gemma4StringEnd returns the index just past the Gemma (<|"|>...<|"|>) or
// JSON ("...") string that starts at s[i], or -1 if none starts there.
func gemma4StringEnd(s string, i int) int {
	if strings.HasPrefix(s[i:], gemma4StringDelimiter) {
		start := i + len(gemma4StringDelimiter)
		if end := strings.Index(s[start:], gemma4StringDelimiter); end != -1 {
			return start + end + len(gemma4StringDelimiter)
		}
		return -1
	}
	if s[i] == '"' {
		return gemma4JSONQuotedStringEnd(s, i)
	}
	return -1
}

// repairGemma4MissingStringDelimiter closes an unbalanced Gemma string marker.
// When the value is immediately followed by a closing brace/bracket, the marker
// is inserted before that structural close rather than after it.
func repairGemma4MissingStringDelimiter(s string) string {
	if strings.Count(s, gemma4StringDelimiter)%2 == 0 {
		return s
	}

	insertAt := gemma4TrimRightSpaceIndex(s)
	if insertAt > 0 && (s[insertAt-1] == '}' || s[insertAt-1] == ']') {
		insertAt--
	}

	var sb strings.Builder
	sb.Grow(len(s) + len(gemma4StringDelimiter))
	sb.WriteString(s[:insertAt])
	sb.WriteString(gemma4StringDelimiter)
	sb.WriteString(s[insertAt:])
	return sb.String()
}

// repairGemma4MissingObjectClose adds a final object close after another repair
// has made a truncated object plausible. Callers decide when that guardrail is
// satisfied; this helper only performs the mechanical insertion.
func repairGemma4MissingObjectClose(s string) string {
	trimmedStart := strings.TrimLeftFunc(s, unicode.IsSpace)
	if !strings.HasPrefix(trimmedStart, "{") {
		return s
	}

	trimmedEnd := gemma4TrimRightSpaceIndex(s)
	if trimmedEnd > 0 && s[trimmedEnd-1] == '}' {
		return s
	}

	return s[:trimmedEnd] + "}" + s[trimmedEnd:]
}

// repairGemma4SingleQuotedValues converts single-quoted argument values into
// Gemma string-delimited values. It also drops a stray Gemma delimiter that
// sometimes appears immediately after the closing single quote.
func repairGemma4SingleQuotedValues(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))

	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], gemma4StringDelimiter) {
			end := strings.Index(s[i+len(gemma4StringDelimiter):], gemma4StringDelimiter)
			if end == -1 {
				sb.WriteString(s[i:])
				break
			}

			end = i + len(gemma4StringDelimiter) + end + len(gemma4StringDelimiter)
			sb.WriteString(s[i:end])
			i = end
			continue
		}

		if s[i] == '"' {
			end := gemma4JSONQuotedStringEnd(s, i)
			if end != -1 {
				sb.WriteString(s[i:end])
				i = end
				continue
			}
		}

		if s[i] != ':' {
			sb.WriteByte(s[i])
			i++
			continue
		}

		sb.WriteByte(s[i])
		i++

		spaceEnd := gemma4SkipSpace(s, i)
		sb.WriteString(s[i:spaceEnd])
		i = spaceEnd
		if i >= len(s) || s[i] != '\'' {
			continue
		}

		value, end, ok := gemma4SingleQuotedValue(s, i)
		if !ok {
			continue
		}

		sb.WriteString(gemma4StringDelimiter)
		sb.WriteString(value)
		sb.WriteString(gemma4StringDelimiter)
		i = end
		if strings.HasPrefix(s[i:], gemma4StringDelimiter) {
			i += len(gemma4StringDelimiter)
		}
	}

	return sb.String()
}

func gemma4SingleQuotedValue(s string, start int) (string, int, bool) {
	var sb strings.Builder
	escaped := false
	for i := start + 1; i < len(s); i++ {
		if s[i] == '\'' && !escaped {
			return sb.String(), i + 1, true
		}

		sb.WriteByte(s[i])
		escaped = s[i] == '\\' && !escaped
		if s[i] != '\\' {
			escaped = false
		}
	}

	return "", start, false
}

// repairGemma4RawTerminalStringValue wraps a raw value in Gemma string
// delimiters only when the tool schema says that argument is a string. This is
// deliberately schema-gated because raw text is otherwise too ambiguous.
func repairGemma4RawTerminalStringValue(argsStr, toolName string, tools []api.Tool) (string, bool) {
	props := gemma4ToolProperties(toolName, tools)
	if props == nil {
		return "", false
	}

	for key, prop := range props.All() {
		if !gemma4PropertyAcceptsString(prop) {
			continue
		}

		if repaired, ok := repairGemma4RawTerminalStringValueForKey(argsStr, key, props); ok {
			return repaired, true
		}
	}

	return "", false
}

func repairGemma4RawTerminalStringValueForKey(s, key string, props *api.ToolPropertiesMap) (string, bool) {
	for searchStart := 0; searchStart < len(s); {
		valueStart, ok := gemma4FindValueStartForKey(s, key, searchStart)
		if !ok {
			return "", false
		}

		valueCheck := gemma4SkipSpace(s, valueStart)
		if valueCheck < len(s) && gemma4ValueStartsStructured(s, valueCheck) {
			searchStart = valueStart
			continue
		}

		valueEnd := gemma4RawStringValueEnd(s, valueStart, props)
		return s[:valueStart] + gemma4StringDelimiter + s[valueStart:valueEnd] + gemma4StringDelimiter + s[valueEnd:], true
	}

	return "", false
}

func gemma4FindValueStartForKey(s, key string, searchStart int) (int, bool) {
	for i := searchStart; i < len(s); i++ {
		if strings.HasPrefix(s[i:], gemma4StringDelimiter) {
			end := strings.Index(s[i+len(gemma4StringDelimiter):], gemma4StringDelimiter)
			if end == -1 {
				return 0, false
			}
			i += len(gemma4StringDelimiter) + end + len(gemma4StringDelimiter) - 1
			continue
		}

		if s[i] == '"' {
			if end := gemma4JSONQuotedStringEnd(s, i); end != -1 {
				i = end - 1
				continue
			}
		}

		if s[i] != '{' && s[i] != ',' {
			continue
		}

		keyStart := gemma4SkipSpace(s, i+1)
		if !strings.HasPrefix(s[keyStart:], key) {
			continue
		}

		colon := gemma4SkipSpace(s, keyStart+len(key))
		if colon < len(s) && s[colon] == ':' {
			return colon + 1, true
		}
	}

	return 0, false
}

func gemma4RawStringValueEnd(s string, start int, props *api.ToolPropertiesMap) int {
	for i := start; i < len(s); i++ {
		if s[i] != ',' {
			continue
		}

		keyStart := gemma4SkipSpace(s, i+1)
		keyEnd := keyStart
		for keyEnd < len(s) {
			r, size := utf8.DecodeRuneInString(s[keyEnd:])
			if !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
				break
			}
			keyEnd += size
		}
		if keyEnd == keyStart {
			continue
		}

		colon := gemma4SkipSpace(s, keyEnd)
		if colon < len(s) && s[colon] == ':' {
			if _, ok := props.Get(s[keyStart:keyEnd]); ok {
				return i
			}
		}
	}

	end := gemma4TrimRightSpaceIndex(s)
	if end > start && s[end-1] == '}' {
		return end - 1
	}
	return len(s)
}

func gemma4ValueStartsStructured(s string, pos int) bool {
	if pos >= len(s) {
		return false
	}
	if strings.HasPrefix(s[pos:], gemma4StringDelimiter) {
		return true
	}

	switch s[pos] {
	case '\'', '"', '{', '[':
		return true
	}

	return gemma4LooksLikeJSONLiteralStart(s[pos])
}

func gemma4JSONQuotedStringEnd(s string, start int) int {
	escaped := false
	for i := start + 1; i < len(s); i++ {
		if s[i] == '"' && !escaped {
			return i + 1
		}

		escaped = s[i] == '\\' && !escaped
		if s[i] != '\\' {
			escaped = false
		}
	}

	return -1
}

func gemma4SkipSpace(s string, i int) int {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsSpace(r) {
			return i
		}
		i += size
	}
	return i
}

func gemma4TrimRightSpaceIndex(s string) int {
	i := len(s)
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		if !unicode.IsSpace(r) {
			return i
		}
		i -= size
	}
	return i
}

func gemma4PropertyAcceptsString(prop api.ToolProperty) bool {
	for _, typ := range prop.Type {
		if strings.EqualFold(typ, "string") {
			return true
		}
	}

	for _, anyOf := range prop.AnyOf {
		if gemma4PropertyAcceptsString(anyOf) {
			return true
		}
	}

	return false
}

func gemma4LooksLikeJSONLiteralStart(ch byte) bool {
	return ch == '-' || ('0' <= ch && ch <= '9') || ch == 't' || ch == 'f' || ch == 'n'
}
