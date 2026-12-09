package membw

import (
	"math"

	"github.com/ollama/ollama/api"
)

// Report turns a sample into its /api/xollama/system form. A stale sample
// keeps its numbers out: status "stale", every reading null.
func Report(b Block, nowTicks uint64) *api.SystemMemBW {
	r := &api.SystemMemBW{
		Source:         b.SourceName(),
		Status:         b.StatusName(),
		IntervalMS:     int(b.IntervalMS),
		AgeMS:          math.Round(b.AgeMS(nowTicks)),
		ServiceVersion: b.ServiceVersion,
	}
	if b.Stale(nowTicks) {
		r.Status = "stale"
		return r
	}
	num := func(v float32) *float64 {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return nil
		}
		f := math.Round(float64(v)*100) / 100
		return &f
	}
	if b.BandwidthValid() {
		r.ReadGBps, r.WriteGBps = num(b.ReadGBps), num(b.WriteGBps)
	}
	if b.PeakGBps > 0 {
		r.PeakGBps = num(b.PeakGBps)
	}
	r.PackagePowerW, r.TctlC = num(b.PackagePowerW), num(b.TctlC)
	return r
}
