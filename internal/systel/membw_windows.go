package systel

import (
	"errors"
	"log/slog"

	"github.com/ollama/ollama/internal/membw"
)

// memBWReader fills Host.MemBW from opencoti's RAM-bandwidth service block,
// the same numbers the engine reads. No service is silent (it is opt-in, with
// the installer's PawnIO task); a mapping that is not the service's is warned
// once and never read.
type memBWReader struct {
	r      membw.Reader
	warned bool
}

func (m *memBWReader) read(s *Snapshot) {
	b, now, err := m.r.Read()
	if err != nil {
		if errors.Is(err, membw.ErrForeign) && !m.warned {
			slog.Warn("system telemetry: " + membw.Name + " exists but is not the bandwidth service's (owner or layout); not read")
			m.warned = true
		}
		m.r.Close()
		return
	}
	s.Host.MemBW = membw.Report(b, now)
}

// reset drops the mapping, so a service installed or restarted while nobody
// polled is found again on the next poll.
func (m *memBWReader) reset() { m.r.Close() }
