package council

import (
	"context"
	"strings"
	"testing"

	"github.com/ollama/ollama/api"
)

// planStub answers the planner's first call with nothing, as the reasoning
// that took the whole reply on 20260930-085958 left it.
type planStub struct{ reqs []Request }

func (s *planStub) Stream(_ context.Context, req Request, _ func(string)) (string, error) {
	s.reqs = append(s.reqs, req)
	if len(s.reqs) == 1 {
		return "", nil
	}
	return `{"plan":"read the file","briefs":["the top half"]}`, nil
}

// An empty plan is asked for once more without thinking, and a brief the plan
// left out is never the same for two researchers.
func TestAnEmptyPlanIsAskedAgainWithoutThinking(t *testing.T) {
	s := &planStub{}
	cfg := FromModel(nil, 0.7)
	cfg.Researchers = 3
	cfg.Think = map[Role]string{Planner: "medium"}
	p, err := MakePlan(t.Context(), s, cfg, Draws{}, []api.Message{{Role: "user", Content: "fix it"}}, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.reqs) != 2 || s.reqs[0].Think != "medium" || s.reqs[1].Think != "" {
		t.Fatalf("asked %d times: %+v", len(s.reqs), s.reqs)
	}
	if p.Plan != "read the file" || len(p.Briefs) != 3 || p.Briefs[1] == p.Briefs[2] {
		t.Fatalf("%+v", p)
	}
}

// brokenPlanStub answers the planner's first call as the v0.40.19-rc.1 council gate
// saw it (xo-55): a plan whose brief falls into a loop and never closes.
type brokenPlanStub struct{ reqs []Request }

func (s *brokenPlanStub) Stream(_ context.Context, req Request, _ func(string)) (string, error) {
	s.reqs = append(s.reqs, req)
	if len(s.reqs) == 1 {
		return `{"plan":"recalculate with the new leak","briefs":["sum the pumps","subtract 20 L/min\"],\"tasks\":[]} ` + strings.Repeat("/ ", 8000), nil
	}
	return `{"plan":"recalculate with the new leak","briefs":["sum the pumps","subtract 20 L/min"]}`, nil
}

// A plan that does not parse is asked for again on the next seed, by a
// planner that does not think as well as one that does, on every planner call.
func TestABrokenPlanIsAskedAgainOnTheNextSeed(t *testing.T) {
	conv := []api.Message{{Role: "user", Content: "And if the leak were 20 litres a minute?"}}
	cfg := FromModel(nil, 0.7)
	cfg.Researchers = 2
	cfg.first = &Plan{Plan: "first"}
	d := Draws{Plan: Draw{Seed: 41}}
	for name, ask := range map[string]func(Model) (Plan, error){
		"plan":   func(m Model) (Plan, error) { return MakePlan(t.Context(), m, cfg, d, conv, func(Event) {}) },
		"replan": func(m Model) (Plan, error) { return Replan(t.Context(), m, cfg, d, conv, func(Event) {}) },
		"again": func(m Model) (Plan, error) {
			return ReplanAgain(t.Context(), m, cfg, d, conv, Plan{Plan: "x"}, "again", func(Event) {})
		},
	} {
		s := &brokenPlanStub{}
		p, err := ask(s)
		if err != nil {
			t.Fatal(name, err)
		}
		if len(s.reqs) != 2 || s.reqs[1].Seed != 42 || s.reqs[1].Think != "" {
			t.Fatalf("%s: asked %d times: %+v", name, len(s.reqs), s.reqs)
		}
		if p.Briefs[1] != "subtract 20 L/min" {
			t.Fatalf("%s: %+v", name, p)
		}
	}
}

// A reply that never parses reaches the members bounded.
func TestAnUnreadablePlanIsBounded(t *testing.T) {
	cfg := FromModel(nil, 0.7)
	cfg.Researchers = 2
	p := parsePlan(cfg, strings.Repeat("/ ", 8000))
	if len(p.Plan) > maxRawPlan || len(p.Briefs) != 2 {
		t.Fatalf("%d chars, %d briefs", len(p.Plan), len(p.Briefs))
	}
}
