package membw

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"
)

// block writes a version-1 block the way opencoti's service does (#2685).
func block(seq uint64, status uint32, read, write, power float32) []byte {
	b := make([]byte, Size)
	le := binary.LittleEndian
	copy(b, "OCMB")
	le.PutUint32(b[4:], Version)
	le.PutUint64(b[8:], seq)
	le.PutUint64(b[16:], 10_000_000) // sampled at 1 s
	le.PutUint64(b[24:], 10_000_000) // 10 MHz counter
	le.PutUint64(b[32:], 123<<30)
	le.PutUint64(b[40:], 45<<30)
	le.PutUint32(b[48:], math.Float32bits(read))
	le.PutUint32(b[52:], math.Float32bits(write))
	le.PutUint32(b[56:], math.Float32bits(51.2))
	le.PutUint32(b[60:], 1)
	le.PutUint32(b[64:], 250)
	le.PutUint32(b[68:], status)
	le.PutUint32(b[72:], 0x620205)
	le.PutUint32(b[80:], math.Float32bits(power))
	le.PutUint32(b[84:], math.Float32bits(float32(math.NaN())))
	le.PutUint32(b[88:], 3)
	le.PutUint32(b[92:], 3)
	return b
}

// fake is a mapped block whose seq can move under the reader.
type fake struct {
	data  []byte
	seqs  []uint64 // successive seq loads; the last repeats
	loads int
}

func (f *fake) seq() uint64 {
	i := min(f.loads, len(f.seqs)-1)
	f.loads++
	return f.seqs[i]
}

func (f *fake) copyTo(dst []byte) { copy(dst, f.data) }

func TestDecodeReadsTheAgreedLayout(t *testing.T) {
	b, err := Decode(block(8, StatusOK, 21.5, 9.25, 88))
	if err != nil {
		t.Fatal(err)
	}
	if b.ReadGBps != 21.5 || b.WriteGBps != 9.25 || b.PeakGBps != 51.2 || b.IntervalMS != 250 ||
		b.ReadBytesTotal != 123<<30 || b.WriteBytesTotal != 45<<30 || b.PMTableVersion != 0x620205 ||
		b.PackagePowerW != 88 || !math.IsNaN(float64(b.TctlC)) || b.ServiceVersion != 3 || b.SourceName() != "ryzen_smu" {
		t.Fatalf("decoded %+v", b)
	}
}

func TestABlockThatIsNotTheServicesIsRefused(t *testing.T) {
	bad := block(2, StatusOK, 1, 1, 1)
	copy(bad, "XXXX")
	if _, err := Decode(bad); !errors.Is(err, ErrForeign) {
		t.Errorf("wrong magic: %v", err)
	}
	v2 := block(2, StatusOK, 1, 1, 1)
	binary.LittleEndian.PutUint32(v2[4:], 2)
	if _, err := Decode(v2); !errors.Is(err, ErrForeign) {
		t.Errorf("unknown version: %v", err)
	}
}

// The seqlock: a read during a write (odd seq) or across one (seq moved) is
// retried, and a block that never settles in three tries is absent.
func TestTheSeqlockRetriesATornRead(t *testing.T) {
	f := &fake{data: block(10, StatusOK, 5, 5, 5), seqs: []uint64{9, 10, 12, 12, 12}}
	b, err := read(f)
	if err != nil || b.Seq != 12 {
		t.Fatalf("want the settled copy at seq 12, got %v %v", b.Seq, err)
	}
	busy := &fake{data: block(11, StatusOK, 5, 5, 5), seqs: []uint64{11}}
	if _, err := read(busy); !errors.Is(err, ErrAbsent) {
		t.Fatalf("a block always being written must be absent, got %v", err)
	}
	moving := &fake{data: block(2, StatusOK, 5, 5, 5), seqs: []uint64{2, 4, 6, 8, 10, 12, 14}}
	if _, err := read(moving); !errors.Is(err, ErrAbsent) {
		t.Fatalf("a block that moves on every read must be absent, got %v", err)
	}
}

func TestReportKeepsNumbersOutWhenTheyMeanNothing(t *testing.T) {
	b, _ := Decode(block(2, StatusOK, 21.5, 9.25, 88))
	fresh := uint64(10_000_000 + 2_000_000) // 200 ms later
	r := Report(b, fresh)
	if r.Status != "ok" || r.ReadGBps == nil || *r.ReadGBps != 21.5 || r.PackagePowerW == nil || r.TctlC != nil || r.AgeMS != 200 {
		t.Fatalf("fresh ok sample: %+v", r)
	}
	// A busy SMU tick: no rates, but power still counts.
	busy, _ := Decode(block(2, StatusSMUBusy, 21.5, 9.25, 88))
	if r := Report(busy, fresh); r.Status != "smu_busy" || r.ReadGBps != nil || r.WriteGBps != nil || r.PackagePowerW == nil {
		t.Fatalf("busy sample: %+v", r)
	}
	// Older than four intervals (1 s at 250 ms): stale, nothing reported.
	if r := Report(b, uint64(10_000_000+11_000_000)); r.Status != "stale" || r.ReadGBps != nil || r.PackagePowerW != nil {
		t.Fatalf("stale sample: %+v", r)
	}
}
