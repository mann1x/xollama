package api

// tool-key-order hook. A chat template that writes a tool or an argument with
// Jinja's tojson writes it in the client's key order: transformers hands the
// template the client's JSON as decoded dicts. The api types do not keep that
// order (upstream's TODO before isModeledKey: a struct marshals its fields in
// declaration order, `required` before `properties`, and a nested argument
// object is a map[string]any, which marshals sorted). So a decoded tool keeps
// the client's bytes, and decoded arguments keep each value's bytes, for a
// renderer to write instead (ClientJSON, ClientValue). The bytes are given out
// only while the decoded value still marshals as it did when it was decoded:
// a tool or argument changed after decoding is written from its fields, as
// upstream does. Nothing here changes what a value decodes to or marshals as.
// Owner, 2026-12-13 (backup_models #2821).

import (
	"bytes"
	"encoding/json"

	"github.com/ollama/ollama/internal/orderedmap"
)

// clientTool is a decoded tool's own JSON, and how the tool marshalled when
// it was decoded.
type clientTool struct {
	raw, decoded []byte
}

// clientArguments is each decoded argument's own JSON, and how the value
// marshalled when it was decoded.
type clientArguments struct {
	raw, decoded map[string][]byte
}

// UnmarshalJSON decodes a tool as the default decoder does, and keeps its
// bytes on its parameters' properties: the one part of a tool that is shared
// by pointer, and so survives the copies a request's tools go through.
func (t *Tool) UnmarshalJSON(data []byte) error {
	type plain Tool
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*t = Tool(p)
	if props := t.Function.Parameters.Properties; props != nil {
		if decoded, err := json.Marshal(t); err == nil {
			props.client = &clientTool{raw: bytes.Clone(data), decoded: decoded}
		}
	}
	return nil
}

// ClientJSON is the tool as the client sent it, while the tool is unchanged
// since it was decoded.
func (t Tool) ClientJSON() (json.RawMessage, bool) {
	props := t.Function.Parameters.Properties
	if props == nil || props.client == nil {
		return nil, false
	}
	now, err := json.Marshal(t)
	if err != nil || !bytes.Equal(now, props.client.decoded) {
		return nil, false
	}
	return props.client.raw, true
}

// clientArgumentsOf keeps the bytes of each top-level value of a decoded
// arguments object.
func clientArgumentsOf(data []byte, om *orderedmap.Map[string, any]) *clientArguments {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || len(raw) == 0 {
		return nil
	}
	c := &clientArguments{raw: map[string][]byte{}, decoded: map[string][]byte{}}
	for key, value := range om.All() {
		r, ok := raw[key]
		if !ok {
			continue
		}
		decoded, err := json.Marshal(value)
		if err != nil {
			continue
		}
		c.raw[key] = bytes.Clone(r)
		c.decoded[key] = decoded
	}
	return c
}

// ClientValue is one argument as the client sent it, while the value is
// unchanged since it was decoded.
func (t *ToolCallFunctionArguments) ClientValue(key string) (json.RawMessage, bool) {
	if t == nil || t.client == nil {
		return nil, false
	}
	raw, ok := t.client.raw[key]
	if !ok {
		return nil, false
	}
	value, ok := t.Get(key)
	if !ok {
		return nil, false
	}
	now, err := json.Marshal(value)
	if err != nil || !bytes.Equal(now, t.client.decoded[key]) {
		return nil, false
	}
	return raw, true
}
