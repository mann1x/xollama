// Package membw reads the RAM-bandwidth block opencoti's service publishes on
// Windows (oc-membw-svc.exe, pin component "membw", opencoti #2685).
//
// The service runs as LocalSystem, opens the PawnIO driver itself, and writes
// only numbers into the named file mapping Global\opencoti-membw-v1, whose
// security lets SYSTEM write and authenticated users read. Nothing a reader
// does reaches the service. The engine reads the block for its own decisions;
// xOllama reads the same block for /api/xollama/system, so both show the same
// numbers.
//
// The block is 128 bytes, little-endian, guarded by a seqlock: the writer
// makes seq odd, writes, then makes it even. A reader loads seq, copies the
// block, loads seq again, and retries when it was odd or moved, three tries
// at most before it reports the block as absent.
package membw

import (
	"encoding/binary"
	"errors"
	"math"
)

const (
	// Name is the file mapping the service publishes.
	Name = `Global\opencoti-membw-v1`
	// Size is the block's length, version 1.
	Size = 128
	// Magic is "OCMB" read as a little-endian u32 (bytes 4F 43 4D 42).
	Magic = 0x424D434F
	// Version is the layout this package reads.
	Version = 1
	// tries is how often a torn read is retried before the block counts as
	// absent.
	tries = 3
	// staleIntervals is how many sample intervals old a block may be.
	staleIntervals = 4
)

// Block is one decoded sample.
type Block struct {
	Seq               uint64
	QPCTicks, QPCFreq uint64
	ReadBytesTotal    uint64
	WriteBytesTotal   uint64
	ReadGBps          float32
	WriteGBps         float32
	PeakGBps          float32 // 0 = unknown
	Source            uint32  // 1 RyzenSMU, 2 IntelMCHBAR, 0 none
	IntervalMS        uint32
	Status            uint32
	PMTableVersion    uint32
	CPUID             uint32
	PackagePowerW     float32 // NaN = unknown
	TctlC             float32 // NaN = unknown
	ServiceVersion    uint32
	Flags             uint32 // bit0 totals valid, bit1 peak from SMBIOS
}

// Status values the service writes.
const (
	StatusOK          = 0
	StatusSMUBusy     = 1
	StatusUnsupported = 2
	StatusNoPawnIO    = 3
	StatusSMUWedged   = 4
	StatusUnknownPM   = 5
)

var (
	// ErrAbsent: no service, or a block that never settled.
	ErrAbsent = errors.New("membw: no bandwidth service")
	// ErrForeign: the mapping exists but is not the service's (wrong magic,
	// version, or an owner other than SYSTEM).
	ErrForeign = errors.New("membw: the block is not the service's")
)

// Decode reads a 128-byte block. It checks the magic and the version only;
// the seqlock is the caller's (Read).
func Decode(b []byte) (Block, error) {
	if len(b) < Size {
		return Block{}, ErrForeign
	}
	le := binary.LittleEndian
	if le.Uint32(b[0:]) != Magic || le.Uint32(b[4:]) != Version {
		return Block{}, ErrForeign
	}
	f := func(o int) float32 { return math.Float32frombits(le.Uint32(b[o:])) }
	return Block{
		Seq:             le.Uint64(b[8:]),
		QPCTicks:        le.Uint64(b[16:]),
		QPCFreq:         le.Uint64(b[24:]),
		ReadBytesTotal:  le.Uint64(b[32:]),
		WriteBytesTotal: le.Uint64(b[40:]),
		ReadGBps:        f(48),
		WriteGBps:       f(52),
		PeakGBps:        f(56),
		Source:          le.Uint32(b[60:]),
		IntervalMS:      le.Uint32(b[64:]),
		Status:          le.Uint32(b[68:]),
		PMTableVersion:  le.Uint32(b[72:]),
		CPUID:           le.Uint32(b[76:]),
		PackagePowerW:   f(80),
		TctlC:           f(84),
		ServiceVersion:  le.Uint32(b[88:]),
		Flags:           le.Uint32(b[92:]),
	}, nil
}

// region is the mapped block: an atomic load of seq and a copy of all 128
// bytes. The Windows mapping and the tests' fake both implement it.
type region interface {
	seq() uint64
	copyTo(dst []byte)
}

// read takes one consistent copy through the seqlock.
func read(r region) (Block, error) {
	buf := make([]byte, Size)
	for range tries {
		before := r.seq()
		if before&1 != 0 {
			continue
		}
		r.copyTo(buf)
		if r.seq() != before {
			continue
		}
		b, err := Decode(buf)
		if err != nil {
			return Block{}, err
		}
		b.Seq = before
		return b, nil
	}
	return Block{}, ErrAbsent
}

// AgeMS is how old the sample is at nowTicks, from the block's own clock.
func (b Block) AgeMS(nowTicks uint64) float64 {
	if b.QPCFreq == 0 || nowTicks < b.QPCTicks {
		return 0
	}
	return float64(nowTicks-b.QPCTicks) * 1000 / float64(b.QPCFreq)
}

// Stale reports a sample older than four of its own intervals.
func (b Block) Stale(nowTicks uint64) bool {
	interval := b.IntervalMS
	if interval == 0 {
		interval = 250
	}
	return b.AgeMS(nowTicks) > float64(staleIntervals*interval)
}

// SourceName names the reader the service used.
func (b Block) SourceName() string {
	switch b.Source {
	case 1:
		return "ryzen_smu"
	case 2:
		return "intel_mchbar"
	}
	return "none"
}

// StatusName names the service's status.
func (b Block) StatusName() string {
	switch b.Status {
	case StatusOK:
		return "ok"
	case StatusSMUBusy:
		return "smu_busy"
	case StatusUnsupported:
		return "unsupported_cpu"
	case StatusNoPawnIO:
		return "pawnio_missing"
	case StatusSMUWedged:
		return "smu_wedged"
	case StatusUnknownPM:
		return "unknown_pm_table"
	}
	return "unknown"
}

// BandwidthValid reports whether the read/write rates mean anything: status
// ok only. Busy, wedged and unknown-table ticks may still carry power and
// temperature.
func (b Block) BandwidthValid() bool { return b.Status == StatusOK }
