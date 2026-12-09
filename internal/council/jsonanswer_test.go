package council

import (
	"context"
	"strings"
	"testing"
)

const planJSON = `{"plan":"Synthesize the findings.","briefs":[],"tasks":[{"id":1,"task":"Calculate the rate","status":"done"}]}`

// jsonSynthStub's synthesizer answers with replies[i] on its i-th call, in
// pieces, as an engine streams; every other role is the plain stub's.
type jsonSynthStub struct {
	stub
	replies []string
	synth   []Request
}

func (s *jsonSynthStub) Stream(ctx context.Context, req Request, onToken func(string)) (string, error) {
	if req.Role != Synthesizer {
		return s.stub.Stream(ctx, req, onToken)
	}
	s.mu.Lock()
	n := len(s.synth)
	s.synth = append(s.synth, req)
	s.mu.Unlock()
	out := s.replies[min(n, len(s.replies)-1)]
	for i := 0; i < len(out); i += 7 {
		onToken(out[i:min(i+7, len(out))])
	}
	return out, nil
}

func runJSON(t *testing.T, replies ...string) (*jsonSynthStub, string, string) {
	t.Helper()
	s := &jsonSynthStub{stub: stub{route: `{"route":"council"}`}, replies: replies}
	var content strings.Builder
	dones := 0
	res, err := Run(t.Context(), FromModel(nil, 0.7), s, conv, func(e Event) {
		if e.Kind == Content && e.Role == Synthesizer {
			content.WriteString(e.Text)
			if e.Done {
				dones++
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if dones != 1 {
		t.Errorf("the synthesizer's content ended %d times, want once", dones)
	}
	return s, content.String(), res.Answer
}

// bug-376: a synthesizer that answers with the council's JSON plan is asked
// again for the answer, and the user never sees the plan.
func TestASynthesizerThatAnswersWithThePlanIsAskedAgain(t *testing.T) {
	s, content, answer := runJSON(t, "\n"+planJSON, "It takes 30 minutes to fill the tank.")
	if len(s.synth) != 2 {
		t.Fatalf("%d synthesizer calls, want the JSON answer asked again once", len(s.synth))
	}
	last := s.synth[1].Messages[len(s.synth[1].Messages)-1].Content
	if !strings.Contains(last, jsonAnswerNote) {
		t.Errorf("the second call ends with %q, want the note", last)
	}
	if strings.Contains(content, `"plan"`) || content != "It takes 30 minutes to fill the tank." {
		t.Errorf("the user read %q", content)
	}
	if answer != "It takes 30 minutes to fill the tank." {
		t.Errorf("answer %q", answer)
	}
}

// A prose answer streams as it comes and is asked nothing more.
func TestAProseAnswerIsNotHeld(t *testing.T) {
	s, content, _ := runJSON(t, "It takes 30 minutes.")
	if len(s.synth) != 1 || content != "It takes 30 minutes." {
		t.Errorf("%d calls, content %q", len(s.synth), content)
	}
}

// JSON that is not the council's (a user who asked for JSON) goes out as it
// was, once, and is not asked again.
func TestJSONTheUserAskedForGoesOut(t *testing.T) {
	want := `{"minutes":30,"litres_per_minute":80}`
	s, content, _ := runJSON(t, want)
	if len(s.synth) != 1 || content != want {
		t.Errorf("%d calls, content %q", len(s.synth), content)
	}
}

// Asked again, a synthesizer that answers with the plan a second time is not
// asked a third: that reply goes out, so the turn never ends empty.
func TestTheSecondJSONAnswerGoesOut(t *testing.T) {
	s, content, _ := runJSON(t, planJSON, "["+planJSON+"]")
	if len(s.synth) != 2 || content != "["+planJSON+"]" {
		t.Errorf("%d calls, content %q", len(s.synth), content)
	}
}

func TestCouncilJSONIsTheCouncilsOwnShapesOnly(t *testing.T) {
	for s, want := range map[string]bool{
		planJSON:                                true,
		"```json\n" + planJSON + "\n```":        true,
		`[{"outcome":"Validated: 30 minutes"}]`: true,
		`{"minutes":30}`:                        false,
		"30 minutes":                            false,
		`{"plan": broken`:                       false,
	} {
		if got := councilJSON(s); got != want {
			t.Errorf("councilJSON(%q) = %v, want %v", s, got, want)
		}
	}
}
