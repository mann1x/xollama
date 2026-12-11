package server

import (
	"cmp"

	"github.com/ollama/ollama/fs/gguf"
)

// A model's quantization level is its config's file_type, and the model
// GGUF's own general.file_type where the config says nothing usable. A
// config can hold "unknown" (any GGUF without general.file_type gives it,
// a looped-core adapter among them), and every create FROM that tag copies
// it on unchanged. `list` and `show` already fall back to the
// GGUF (upstream); `ps` did not, so pandorum's
// omnimergeloop-v6-tb-192k:iq2_xxs showed "unknown" there and IQ2_M in
// `list` (2026-12-11).

// modelQuantization is the quantization level `ps` reports for a loaded model.
func modelQuantization(m *Model) string {
	if m == nil {
		return ""
	}
	level := m.Config.FileType
	if !isUnknownQuantization(level) || !m.isGGUF() || !m.metadata.Valid("general.file_type") {
		return level
	}
	if fileType := gguf.FileType(m.metadata.Int("general.file_type")).String(); !isUnknownQuantization(fileType) {
		return fileType
	}
	return level
}

// createFileType is the file_type a create stores after reading a model
// layer: the one already in the config, unless that is unset or "unknown",
// so a create FROM a tag with a stale "unknown" takes its model GGUF's.
// Every other case is upstream's cmp.Or(current, GGUF's), "unknown" included
// when neither says more, so the config blob (and its digest) is unchanged.
func createFileType(current string, layer *gguf.Metadata) string {
	if layer == nil {
		return current
	}
	fileType := layer.FileType().String()
	if current == "unknown" && !isUnknownQuantization(fileType) {
		return fileType
	}
	return cmp.Or(current, fileType)
}
