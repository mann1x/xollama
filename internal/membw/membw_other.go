//go:build !windows

package membw

// Reader has nothing to read off Windows: the service is Windows only (Linux
// reads the memory controller's counters without a driver).
type Reader struct{}

// Read always reports the service absent.
func (r *Reader) Read() (Block, uint64, error) { return Block{}, 0, ErrAbsent }

// Close does nothing.
func (r *Reader) Close() {}

// WriteDenied has no block to check off Windows.
func WriteDenied() (bool, error) { return false, ErrAbsent }
