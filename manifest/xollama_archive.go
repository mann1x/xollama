package manifest

import (
	"crypto/sha256"
	"fmt"
)

// ReferencedBlobDigests returns every blob a manifest's raw bytes reach: the
// manifest's own blob, its config and layers, and for a manifest list each
// child manifest and the child's own blobs (when the child is in the store).
// `xollama archive` exports and imports exactly this set
// (internal/xarchive, server/xollama_archive.go).
func ReferencedBlobDigests(data []byte) ([]string, error) {
	return referencedBlobDigestsForData(fmt.Sprintf("sha256:%x", sha256.Sum256(data)), data)
}
