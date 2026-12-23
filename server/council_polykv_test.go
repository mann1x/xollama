package server

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/internal/council"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/types/xollama"
)

// fakeKV is an engine with PolyKV: it records the pool tree a council builds
// and answers /kv from what it was told.
type fakeKV struct {
	*councilRunner

	mu       sync.Mutex
	pools    []fakePool
	released []int
	// releasedAt is how many engine calls had been made at each release.
	releasedAt []int
	closed     []string
	resized    []string
	grant      int
	most       int // the most a resize grants; 0 is anything asked
	used       int
	pressure   *llm.KVPressure
	// recurrent answers /kv with an rs block, as a hybrid model does.
	recurrent bool
	// session, when set, is the owner's id and sessPressure its raw
	// pressure, readable before the first request (the test states the
	// session).
	session      string
	sessPressure float64
	// unowned advertises pool_unowned_v1.
	unowned bool
	// liveAfter is the owner's window once the council has made its first
	// call, as on the engine: the owner books on the planner's first request.
	liveAfter int
	// full refuses this many new roots (pools with no parent) as the engine
	// does when the owner's allocation is full.
	full int
	// noForks refuses every fork, as a full owner does.
	noForks bool
	// ownerGone answers owner: null for a pool asked for an owner, as the
	// engine does when that session holds no live allocation.
	ownerGone bool
	// admissible is /kv's largest_admissible; nil leaves it out.
	admissible *int
}

type fakePool struct {
	id      int
	parent  *int
	session string
	text    string
}

func (f *fakeKV) PolyKV(context.Context) bool { return true }
func (f *fakeKV) Features(context.Context) map[string]bool {
	return map[string]bool{"polykv_subpools_v1": true, "kv_status_v1": true, "pool_unowned_v1": f.unowned}
}

func (f *fakeKV) CreatePool(_ context.Context, session string, parent *int, prompt string, _ []llm.PromptSegment) (llm.PoolInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if parent != nil && f.noForks {
		return llm.PoolInfo{}, fmt.Errorf("%w: session allocation full, compact the session", llm.ErrSessionFull)
	}
	if parent == nil && f.full > 0 {
		f.full--
		return llm.PoolInfo{}, fmt.Errorf("%w: session allocation full, compact the session", llm.ErrSessionFull)
	}
	if parent != nil {
		// The engine's contiguous-prefix contract: a fork's prompt is its
		// whole prefix, and must start with the parent's, token for token.
		if *parent < 0 || *parent >= len(f.pools) || !strings.HasPrefix(prompt, f.pools[*parent].text) {
			return llm.PoolInfo{}, fmt.Errorf("fork of %d: contiguous-prefix contract violation", *parent)
		}
	}
	id := len(f.pools) // the first pool is 0, as on the engine
	f.pools = append(f.pools, fakePool{id: id, parent: parent, session: session, text: prompt})
	info := llm.PoolInfo{ID: id, Len: len(prompt)}
	if session != "" && f.ownerGone {
		info.Owner = json.RawMessage("null")
	}
	return info, nil
}

func (f *fakeKV) ReleasePool(_ context.Context, id int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.released = append(f.released, id)
	if f.councilRunner != nil && f.e != nil {
		f.e.mu.Lock()
		f.releasedAt = append(f.releasedAt, len(f.e.roles))
		f.e.mu.Unlock()
	}
	return nil
}

func (f *fakeKV) CloseSession(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = append(f.closed, id)
	return nil
}

func (f *fakeKV) KV(context.Context) (llm.KVStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	calls := 0
	if f.councilRunner != nil && f.e != nil {
		f.e.mu.Lock()
		calls = len(f.e.roles)
		f.e.mu.Unlock()
	}
	if f.liveAfter > 0 && f.grant == 0 && calls > 0 {
		f.grant = f.liveAfter
	}
	k := llm.KVStatus{Pressure: f.pressure, LargestAdmissible: f.admissible}
	if f.recurrent {
		k.RS = &llm.KVRecurrent{CellsCommitted: 4, CellsCap: 8}
	}
	if f.grant > 0 {
		id := f.session
		if id == "" {
			id = f.ownerLocked()
		}
		k.Allocations = []llm.KVAllocation{{SessionID: id, Window: f.grant, Used: f.used, Pressure: f.sessPressure}}
	}
	return k, nil
}

// ownerLocked reads the engine's calls under the engine's own lock: a turn's
// idle compaction asks KV while a member's call is still being recorded.
func (f *fakeKV) ownerLocked() string {
	if f.councilRunner == nil || f.e == nil {
		return ""
	}
	f.e.mu.Lock()
	defer f.e.mu.Unlock()
	for i, r := range f.e.roles {
		if r == "route" {
			return f.e.sessions[i]
		}
	}
	return ""
}

func (f *fakeKV) Resize(_ context.Context, id string, numCtx int, deferred bool) (llm.ResizeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resized = append(f.resized, fmt.Sprintf("%d deferred=%v", numCtx, deferred))
	if deferred {
		return llm.ResizeResult{Queued: true}, nil
	}
	if f.most > 0 && numCtx > f.most {
		numCtx = f.most
	}
	f.grant = numCtx
	return llm.ResizeResult{Applied: numCtx}, nil
}

func polykvCouncil(t *testing.T, e *councilEngine, kv *fakeKV, c *xollama.Council) *Server {
	t.Helper()
	kv.councilRunner = &councilRunner{mockRunner: &mockRunner{contextLength: 32768}, e: e}
	// These fixtures hold a default council in 16384 or 4096 tokens, less
	// than its roles may write. A council left on auto runs such a turn
	// without the tree (councilOutgrowsContext), so the fixtures state the
	// tree they are about.
	if c != nil && c.PolyKV == "" {
		on := *c
		on.PolyKV = xollama.CouncilPolyKVOn
		c = &on
	}
	return councilServerOn(t, kv, c, nil)
}

var polykvReq = api.ChatRequest{
	Model:    "council",
	Options:  map[string]any{"num_ctx": 16384},
	Messages: []api.Message{{Role: "user", Content: "Why is the sky blue?"}},
}

func TestACouncilOnPolyKVBuildsItsTreeOnce(t *testing.T) {
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{}
	s := polykvCouncil(t, e, kv, councilOn())
	_, content := joined(chatChunks(t, s, polykvReq))
	if !strings.HasPrefix(content, "The sky is blue") {
		t.Fatalf("answer %q", content)
	}

	kv.mu.Lock()
	defer kv.mu.Unlock()
	// P1 (the conversation), then P2r, P2f, P3s, each forking the last.
	if len(kv.pools) != 4 {
		t.Fatalf("pools built = %d, want 4 (the two researchers share one): %+v", len(kv.pools), kv.pools)
	}
	if kv.pools[0].parent != nil {
		t.Error("the conversation's layer is the root")
	}
	for i := 1; i < 4; i++ {
		p := kv.pools[i]
		if p.parent == nil || *p.parent != i-1 || !strings.HasPrefix(p.text, kv.pools[i-1].text) {
			t.Errorf("pool %d must fork pool %d and extend it", i, i-1)
		}
	}
	owner := kv.ownerLocked()
	for _, p := range kv.pools {
		if p.session != owner {
			t.Errorf("pool %d owned by %q, want the council's owner %q", p.id, p.session, owner)
		}
	}

	// Workers attach to their layer; the planner runs on the owner, booking
	// the window; nothing else states one.
	want := map[string]int{"researcher": 1, "critic": 2, "synthesizer": 3}
	for i, role := range e.roles {
		pl := e.placements[i]
		switch role {
		case "route", "planner":
			if e.sessions[i] != owner || pl == nil || pl.NumCtx != 16384 || pl.PoolID != nil {
				t.Errorf("%s: session %q placement %+v, want the owner booking 16384", role, e.sessions[i], pl)
			}
		case "builder":
			// It reads only the user's messages, so it shares nothing with the
			// owner's cache: its own session, and a window of its own.
			if e.sessions[i] != owner+"~builder" || pl == nil || pl.PoolID != nil || pl.NumCtx == 0 || pl.NumCtx >= 16384 {
				t.Errorf("builder: session %q placement %+v, want its own session and a small window", e.sessions[i], pl)
			}
		default:
			if pl == nil || pl.PoolID == nil || *pl.PoolID != want[role] || pl.NumCtx != 0 {
				t.Errorf("%s: placement %+v, want pool %d and no window", role, pl, want[role])
			}
		}
	}

	// No session closed: the council lives until its client leaves, and its
	// members resume from their own caches. The pools released newest first.
	if len(kv.closed) != 0 {
		t.Errorf("closed %v: want none, the owner %q included", kv.closed, owner)
	}
	if !slices.Equal(kv.released, []int{3, 2, 1, 0}) {
		t.Errorf("released %v, want [3 2 1 0]", kv.released)
	}
}

func TestARecurrentModelReleasesEachStageItHasFinished(t *testing.T) {
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{recurrent: true}
	s := polykvCouncil(t, e, kv, councilOn())
	_, content := joined(chatChunks(t, s, polykvReq))
	if !strings.HasPrefix(content, "The sky is blue") {
		t.Fatalf("answer %q", content)
	}

	kv.mu.Lock()
	defer kv.mu.Unlock()
	if len(kv.pools) != 4 {
		t.Fatalf("pools built = %d, want 4: %+v", len(kv.pools), kv.pools)
	}
	// Each stage forks the conversation, not the stage before it, which it
	// released once that stage's members were done: every pool holds one of
	// the engine's few state cells.
	for i := 1; i < 4; i++ {
		if p := kv.pools[i]; p.parent == nil || *p.parent != 0 {
			t.Errorf("pool %d parent %v, want the conversation's pool 0", i, p.parent)
		}
	}
	// P2r goes when P2f is built, P2f when P3s is; the turn's end frees the
	// rest, newest first, and nothing twice.
	if !slices.Equal(kv.released, []int{1, 2, 3, 0}) {
		t.Errorf("released %v, want [1 2 3 0]", kv.released)
	}
}

func TestADirectTurnOnPolyKVBuildsNothing(t *testing.T) {
	e := &councilEngine{route: `{"route":"direct"}`}
	kv := &fakeKV{}
	s := polykvCouncil(t, e, kv, councilOn())
	chatChunks(t, s, polykvReq)
	if len(kv.pools) != 0 || len(kv.closed) != 0 {
		t.Errorf("a direct turn built %d pools and closed %v", len(kv.pools), kv.closed)
	}
}

func TestPolyKVOffRunsTheMembersUnpooled(t *testing.T) {
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{}
	c := councilOn()
	c.PolyKV = xollama.CouncilPolyKVOff
	s := polykvCouncil(t, e, kv, c)
	chatChunks(t, s, polykvReq)
	if len(kv.pools) != 0 {
		t.Errorf("polykv off built %d pools", len(kv.pools))
	}
	for i, pl := range e.placements {
		if pl != nil {
			t.Errorf("%s carried a placement with polykv off: %+v", e.roles[i], pl)
		}
	}
}

// Under pressure the idle owner gives back what it does not use, deferred;
// once the pressure clears, the next turn grows it back to the ask.
func TestTheOwnerWindowFollowsThePressure(t *testing.T) {
	e := &councilEngine{route: `{"route":"direct"}`}
	kv := &fakeKV{grant: 16384, used: 900, pressure: &llm.KVPressure{WindowS: 60, Refused60s: 2, LastRefusalAgeS: 3}}
	// Small stated caps, so the turn's reserve leaves the idle owner room to
	// give back; the output budget, three quarters of the window per member,
	// booked, would take the whole window.
	off := func() *xollama.CouncilRole {
		return &xollama.CouncilRole{Think: xollama.CouncilThinkOff, MaxTokens: 1024}
	}
	s := polykvCouncil(t, e, kv, &xollama.Council{
		Enabled: councilOn().Enabled,
		Context: &xollama.CouncilContext{Window: 16384, Floor: 4096},
		Planner: off(), Researcher: off(), Critic: off(), Synthesizer: off(),
	})
	chatChunks(t, s, polykvReq)
	kv.mu.Lock()
	shrunk := slices.Clone(kv.resized)
	kv.grant, kv.pressure, kv.resized = 8192, nil, nil
	kv.mu.Unlock()
	if len(shrunk) != 1 || !strings.HasSuffix(shrunk[0], "deferred=true") {
		t.Fatalf("under pressure: resizes %v, want one deferred shrink", shrunk)
	}

	chatChunks(t, s, polykvReq)
	kv.mu.Lock()
	defer kv.mu.Unlock()
	if len(kv.resized) != 1 || kv.resized[0] != "16384 deferred=false" {
		t.Errorf("pressure clear: resizes %v, want the owner grown back to 16384", kv.resized)
	}
}

func TestCouncilSeatsFollowTheRounds(t *testing.T) {
	yes := true
	for _, tc := range []struct {
		c    *xollama.Council
		want int
	}{
		{nil, 0},
		{&xollama.Council{Enabled: &yes}, 6},
		{&xollama.Council{Enabled: &yes, MaxRounds: 3}, 10},
		{&xollama.Council{Enabled: &yes, PolyKV: xollama.CouncilPolyKVOff}, 0},
	} {
		m := &Model{Xollama: &xollama.Config{Version: 4, Council: tc.c}}
		if got := councilPoolSeats(m); got != tc.want {
			t.Errorf("%+v: seats %d, want %d", tc.c, got, tc.want)
		}
	}
}

// summaries counts the compaction writer's calls, from the conversation or
// from text, and whether any council member was sent the compacted
// conversation.
func (e *councilEngine) summaries() (calls int, compacted bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, p := range e.prompts {
		if e.roles[i] == "compaction-writer" || e.roles[i] == "compaction-text-writer" {
			calls++
		}
		if !strings.HasPrefix(e.roles[i], "compaction-") && strings.Contains(p, compactionSummaryHeading) {
			compacted = true
		}
	}
	return calls, compacted
}

// words is n words of w.
func words(n int, w string) string { return strings.TrimSpace(strings.Repeat(w+" ", n)) }

// A conversation long enough to fold, short of its size trigger at num_ctx
// 4096 (2048 tokens): two earlier exchanges of 300 words a message and a new
// question. Only pressure compacts it, and a fold of its first exchange
// shrinks it.
func longCouncilReq(session, last string) api.ChatRequest {
	return api.ChatRequest{
		Model: "council", SessionID: session,
		Options: map[string]any{"num_ctx": 4096},
		Messages: []api.Message{
			{Role: "user", Content: "What is Rayleigh scattering? " + words(300, "q1")},
			{Role: "assistant", Content: "Light scattered by small particles. " + words(300, "a1")},
			{Role: "user", Content: "Does it depend on wavelength? " + words(300, "q2")},
			{Role: "assistant", Content: "Yes, strongly: the fourth power. " + words(300, "a2")},
			{Role: "user", Content: last},
		},
	}
}

func TestATurnCompactsOnTheOwnersPressure(t *testing.T) {
	for _, tt := range []struct {
		pressure float64
		want     bool
	}{{0.9, true}, {0.85, true}, {0.5, false}} {
		councilCompactions.reset()
		e := &councilEngine{route: `{"route":"council"}`}
		kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", sessPressure: tt.pressure}
		s := polykvCouncil(t, e, kv, councilOn())
		chatChunks(t, s, longCouncilReq("conv-1", "Why is the sky blue?"))
		councilIdle.Wait()
		calls, compacted := e.summaries()
		if compacted != tt.want || (calls > 0) != tt.want {
			t.Errorf("pressure %v: %d writer calls, compacted %v; want compacted %v", tt.pressure, calls, compacted, tt.want)
		}
	}
}

func TestAnIdleCouncilSummarisesForTheNextMessage(t *testing.T) {
	councilCompactions.reset()
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	// Past idle_compact_at (0.75), below compact_at (0.85): this turn does not
	// compact, but the council folds once it has answered.
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", sessPressure: 0.8}
	s := polykvCouncil(t, e, kv, councilOn())
	req := longCouncilReq("conv-1", "Why is the sky blue?")
	_, answer := joined(chatChunks(t, s, req))
	if _, compacted := e.summaries(); compacted {
		t.Fatal("the turn compacted below compact_at")
	}
	councilIdle.Wait()
	if calls, _ := e.summaries(); calls != 1 {
		t.Fatalf("writer calls after the answer = %d, want the idle council's one", calls)
	}
	e.mu.Lock()
	for i, r := range e.roles {
		switch r {
		case "compaction-writer":
			// The next turn of the conversation, on the owner, attached to the
			// root the turn kept: the conversation is not held twice.
			if pl := e.placements[i]; e.sessions[i] != "conv-1" || pl == nil || pl.PoolID == nil || *pl.PoolID != 0 {
				t.Errorf("the writer: session %q placement %+v, want the owner on the kept root 0", e.sessions[i], pl)
			}
		case "compaction-critic-1", "compaction-critic-2", "compaction-synthesizer":
			if pl := e.placements[i]; pl == nil || pl.PoolID == nil || *pl.PoolID == 0 {
				t.Errorf("%s: placement %+v, want P′, the root forked after the writer", r, pl)
			}
		}
	}
	idleRoles := len(e.roles)
	e.mu.Unlock()

	// The next message applies the record: no fold before it, and its members
	// read the summary instead of the folded turns.
	next := req
	next.Messages = append(slices.Clone(req.Messages),
		api.Message{Role: "assistant", Content: answer},
		api.Message{Role: "user", Content: "And why are sunsets red?"})
	chatChunks(t, s, next)
	councilIdle.Wait()
	e.mu.Lock()
	defer e.mu.Unlock()
	if r := e.roles[idleRoles]; r != "route" {
		t.Errorf("the next message began with %s, want the council's own decision", r)
	}
	p := e.prompts[idleRoles]
	if !strings.Contains(p, compactionSummaryHeading) || !strings.Contains(p, fakeReplaySecond) {
		t.Error("the next message did not start from the idle summary")
	}
}

func wholePoolReq() api.ChatRequest {
	r := polykvReq
	r.Options = map[string]any{"num_ctx": 0}
	return r
}

// num_ctx 0 on an engine with unowned pools: the planner books no window and
// no pool is anyone's.
func TestNumCtxZeroBuildsUnownedPools(t *testing.T) {
	e := &councilEngine{route: `{"route":"council"}`}
	// A per-request booking smaller than the load: an owned tree would grow it.
	kv := &fakeKV{unowned: true, grant: 2, session: "conv-1"}
	s := polykvCouncil(t, e, kv, councilOn())
	req := wholePoolReq()
	req.SessionID = "conv-1"
	chatChunks(t, s, req)
	if len(kv.pools) == 0 {
		t.Fatal("no pools were built")
	}
	for _, p := range kv.pools {
		if p.session != "" {
			t.Errorf("pool %d is owned by %q", p.id, p.session)
		}
	}
	for i, r := range e.roles {
		pl := e.placements[i]
		if r == "route" && (pl == nil || pl.NumCtx != 0 || pl.NumCtxMin != 0 || pl.PoolID == nil || *pl.PoolID != 0) {
			t.Errorf("the planner: placement %+v, want the root pool 0 and no window", pl)
		}
	}
	if len(kv.resized) != 0 {
		t.Errorf("an unowned tree resized the owner: %v", kv.resized)
	}
}

// Under pressure, an owned idle council gives back what it does not use; an
// unowned one has no window of its own to give.
func TestAnUnownedCouncilShrinksNothingUnderPressure(t *testing.T) {
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{
		unowned: true, grant: 65536, used: 900, session: "conv-1",
		pressure: &llm.KVPressure{WindowS: 60, Refused60s: 2, LastRefusalAgeS: 3},
	}
	s := polykvCouncil(t, e, kv, councilOn())
	req := wholePoolReq()
	req.SessionID = "conv-1"
	chatChunks(t, s, req)
	councilIdle.Wait()
	if len(kv.resized) != 0 {
		t.Errorf("an unowned tree resized the owner: %v", kv.resized)
	}
}

// Without pool_unowned_v1, or with a stated window, the pools stay the owner's.
func TestTheOwnerKeepsItsPoolsWithoutUnownedPools(t *testing.T) {
	for name, tc := range map[string]struct {
		unowned bool
		req     api.ChatRequest
	}{
		"no feature":    {false, wholePoolReq()},
		"stated window": {true, polykvReq},
	} {
		t.Run(name, func(t *testing.T) {
			e := &councilEngine{route: `{"route":"council"}`}
			kv := &fakeKV{unowned: tc.unowned}
			s := polykvCouncil(t, e, kv, councilOn())
			chatChunks(t, s, tc.req)
			if len(kv.pools) == 0 {
				t.Fatal("no pools were built")
			}
			for _, p := range kv.pools {
				// With the feature, the first turn's conversation root is
				// built before the owner holds an allocation: it has no owner
				// and goes with the turn. Every layer after it is the owner's.
				if p.session == "" && (!tc.unowned || p.id != 0) {
					t.Errorf("pool %d has no owner", p.id)
				}
			}
		})
	}
}

func TestCouncilWholePoolReadsTheRequestFirst(t *testing.T) {
	for _, tc := range []struct {
		model, req map[string]any
		want       bool
	}{
		{nil, nil, false},
		{map[string]any{"num_ctx": 0}, nil, true},
		{map[string]any{"num_ctx": 0}, map[string]any{"num_ctx": 8192}, false},
		{map[string]any{"num_ctx": 8192}, map[string]any{"num_ctx": float64(0)}, true},
		{nil, map[string]any{"num_ctx": int64(0)}, true},
		{nil, map[string]any{"num_ctx": "0"}, false},
	} {
		if got := councilWholePool(tc.model, tc.req); got != tc.want {
			t.Errorf("councilWholePool(%v, %v) = %v, want %v", tc.model, tc.req, got, tc.want)
		}
	}
}

// On the first turn the owner holds no allocation yet: the conversation's root
// is built unowned, the planner attaches to it and asks only for its own part,
// and the root goes with the turn.
func TestThePlannerAttachesTheConversationRoot(t *testing.T) {
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{unowned: true}
	s := polykvCouncil(t, e, kv, councilOn())
	chatChunks(t, s, polykvReq)

	kv.mu.Lock()
	defer kv.mu.Unlock()
	if len(kv.pools) != 4 || kv.pools[0].parent != nil || kv.pools[0].session != "" {
		t.Fatalf("pools %+v: want an unowned root and three layers", kv.pools)
	}
	if p := kv.pools[1]; p.parent == nil || *p.parent != 0 {
		t.Errorf("the researchers' layer forks %v, want the root", p.parent)
	}
	cfgR := council.FromModel(councilOn(), 0.7)
	cfgR.Window = 16384
	reserve := councilReserve(cfgR)
	for i, r := range e.roles {
		pl := e.placements[i]
		if r != "route" && r != "planner" {
			continue
		}
		if pl == nil || pl.PoolID == nil || *pl.PoolID != 0 || pl.NumCtx != 16384 || pl.NumCtxMin != min(16384, max(4096, roundUp(reserve, 256)), 8192) {
			t.Errorf("%s: placement %+v, want the root, a 16384 window and its own part as the floor", r, pl)
		}
	}
	if !slices.Equal(kv.released, []int{3, 2, 1, 0}) {
		t.Errorf("released %v, want [3 2 1 0]", kv.released)
	}
}

// nextTurn is req followed by its answer and a new question.
func nextTurn(req api.ChatRequest, q string) api.ChatRequest {
	req.Messages = append(slices.Clone(req.Messages),
		api.Message{Role: "assistant", Content: "The sky is blue because air scatters blue light most."},
		api.Message{Role: "user", Content: q})
	return req
}

// A live owner keeps its conversation's root between turns; the next turn
// forks it and prefills only what is new, until the chain is as deep as
// councilRootChain, when the root is built afresh and the old ones let go.
func TestTheNextTurnExtendsTheKeptRoot(t *testing.T) {
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1"}
	s := polykvCouncil(t, e, kv, councilOn())
	req := polykvReq
	req.SessionID = "conv-1"

	roots := []int{}
	for turn, q := range []string{"", "And sunsets?", "And the moon?", "And Mars?"} {
		if q != "" {
			req = nextTurn(req, q)
		}
		kv.mu.Lock()
		first, released := len(kv.pools), len(kv.released)
		kv.mu.Unlock()
		chatChunks(t, s, req)
		councilIdle.Wait()

		kv.mu.Lock()
		root := kv.pools[first]
		if root.session != "conv-1" {
			t.Errorf("turn %d: root owned by %q, want the owner", turn, root.session)
		}
		rel := kv.released[released:]
		switch turn {
		case 0, 3:
			if root.parent != nil {
				t.Errorf("turn %d: root forks %v, want a fresh one", turn, *root.parent)
			}
		default:
			if root.parent == nil || *root.parent != roots[turn-1] {
				t.Errorf("turn %d: root parent %v, want the kept root %d", turn, root.parent, roots[turn-1])
			}
		}
		if turn == 3 {
			// The old chain goes first, newest first, then this turn's layers.
			if want := []int{roots[2], roots[1], roots[0]}; len(rel) < 3 || !slices.Equal(rel[:3], want) {
				t.Errorf("turn 3 released %v, want the old roots %v first", rel, want)
			}
			rel = rel[3:]
		}
		if slices.Contains(rel, root.id) {
			t.Errorf("turn %d released its root %d: %v", turn, root.id, rel)
		}
		roots = append(roots, root.id)
		kv.mu.Unlock()
	}
	for i, r := range e.roles {
		if pl := e.placements[i]; r == "route" && (pl == nil || pl.PoolID == nil || pl.NumCtx != 16384 || pl.NumCtxMin != 16384) {
			t.Errorf("the planner: placement %+v, want its grant, attached to the root", pl)
		}
	}
}

// On a recurrent-state model every pool holds a state cell: a kept root is
// not stood on, but let go before this turn's is built.
func TestARecurrentModelRebuildsTheRootEachTurn(t *testing.T) {
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", recurrent: true}
	s := polykvCouncil(t, e, kv, councilOn())
	req := polykvReq
	req.SessionID = "conv-1"
	chatChunks(t, s, req)
	kv.mu.Lock()
	first, released := len(kv.pools), len(kv.released)
	kv.mu.Unlock()
	chatChunks(t, s, nextTurn(req, "And sunsets?"))
	kv.mu.Lock()
	defer kv.mu.Unlock()
	if kv.pools[first].parent != nil {
		t.Errorf("the second root forks %v, want a fresh one", *kv.pools[first].parent)
	}
	if rel := kv.released[released:]; len(rel) == 0 || rel[0] != 0 {
		t.Errorf("second turn released %v, want the kept root 0 first", rel)
	}
}

// A kept root is the conversation's only while its owner's allocation lives:
// once it is gone, so are its pools, and the id may name another's. Nothing
// the next turn asks attaches to it -- not even the compaction's writer, which
// runs before the turn builds its own root.
func TestAStaleRootIsNeitherUsedNorReleased(t *testing.T) {
	councilRoots.reset()
	councilCompactions.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1"}
	s := polykvCouncil(t, e, kv, councilOn())
	req := longCouncilReq("conv-1", "Why is the sky blue?")
	chatChunks(t, s, req)
	councilIdle.Wait()
	kv.mu.Lock()
	kv.grant = 0 // the owner's allocation closed between turns
	first, released := len(kv.pools), len(kv.released)
	kv.mu.Unlock()
	e.mu.Lock()
	calls := len(e.placements)
	e.mu.Unlock()

	// A long new question takes the conversation past its size trigger.
	chatChunks(t, s, nextTurn(req, "And sunsets? "+words(1200, "q3")))
	councilIdle.Wait()
	if n, _ := e.summaries(); n == 0 {
		t.Fatal("the second turn did not compact")
	}
	kv.mu.Lock()
	defer kv.mu.Unlock()
	if slices.Contains(kv.released[released:], 0) {
		t.Errorf("released the stale root 0: %v", kv.released[released:])
	}
	for _, p := range kv.pools[first:] {
		if p.parent != nil && *p.parent == 0 {
			t.Errorf("pool %d forks the stale root", p.id)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := calls; i < len(e.placements); i++ {
		if pl := e.placements[i]; pl != nil && pl.PoolID != nil && *pl.PoolID == 0 {
			t.Errorf("%s attached the stale root", e.roles[i])
		}
	}
}

// An engine that refuses the root with "compact the session" gets exactly
// that: the conversation is folded and the root built on the short one.
func TestARefusedRootCompactsAndRetries(t *testing.T) {
	councilRoots.reset()
	councilCompactions.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", full: 1}
	s := polykvCouncil(t, e, kv, councilOn())
	chatChunks(t, s, longCouncilReq("conv-1", "Why is the sky blue?"))
	councilIdle.Wait()
	if _, compacted := e.summaries(); !compacted {
		t.Fatal("the turn did not compact after the refusal")
	}
	kv.mu.Lock()
	defer kv.mu.Unlock()
	if len(kv.pools) == 0 || kv.pools[0].parent != nil || !strings.Contains(kv.pools[0].text, compactionSummaryHeading) {
		t.Errorf("the root was not built on the compacted conversation: %+v", kv.pools)
	}
}

// The fold made after a refused root is of the conversation the members
// read (council.History), the same view every later request is applied to.
// One made of the client's raw messages never matched: the next apply dropped
// it, the root was refused again and the council folded again (native.sh
// 0428: three six-minute folds in its last twenty minutes, each dropped).
func TestARefusedRootsFoldIsOfTheMembersView(t *testing.T) {
	// suspended: the turn stops on the researchers' calls, so no idle fold
	// follows the answer and the record is the refused fold's own.
	for _, suspended := range []bool{false, true} {
		t.Run(fmt.Sprint("suspended=", suspended), func(t *testing.T) { refusedRootFold(t, suspended) })
	}
}

func refusedRootFold(t *testing.T, suspended bool) {
	councilRoots.reset()
	councilCompactions.reset()
	councilStateKeyIn(t, t.TempDir())
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", full: 1}
	s := polykvCouncil(t, e, kv, councilOn())
	req := longCouncilReq("conv-1", "Why is the sky blue?")
	// The client's tools ride every request of a task: one without them, in a
	// conversation tools worked in, is housekeeping and answered plainly.
	req.Tools = councilTestTools
	if suspended {
		e.tools = map[string]string{"researcher": "read_files"}
	}
	// An earlier turn's forwarded calls: History files them under their member.
	req.Messages = append(req.Messages[:2:2], append([]api.Message{
		{Role: "assistant", ToolCalls: []api.ToolCall{{ID: "r1:call_a", Function: api.ToolCallFunction{Name: "read_files"}}}},
		{Role: "tool", ToolCallID: "r1:call_a", Content: "notes " + words(300, "t1")},
		{Role: "assistant", Content: "So it is the wavelength. " + words(300, "a1b")},
	}, req.Messages[2:]...)...)
	chatChunks(t, s, req)
	councilIdle.Wait()
	rec := councilCompactions.get("conv-1")
	if rec == nil {
		t.Fatal("no compaction record after the refused root")
	}
	view := council.History(append([]api.Message{{Role: "system"}}, req.Messages...))
	if len(view)-1 < rec.n || compactionHash(view[1:1+rec.n]) != rec.hash {
		t.Errorf("the record (n=%d) does not apply to the members' view of the conversation", rec.n)
	}
}

// A refusal that no fold can relieve is not retried: the planner runs on its
// own copy, as without pools.
func TestARefusedRootThatCannotFoldIsNotRetried(t *testing.T) {
	councilRoots.reset()
	councilCompactions.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-1", full: 1}
	s := polykvCouncil(t, e, kv, councilOn())
	req := polykvReq
	req.SessionID = "conv-1"
	chatChunks(t, s, req)
	councilIdle.Wait()
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, r := range e.roles {
		if r == "route" && e.placements[i] != nil && e.placements[i].PoolID != nil {
			t.Errorf("the planner attached pool %d after a refusal nothing relieved", *e.placements[i].PoolID)
		}
	}
}

// A first turn's root has no owner and goes with the turn. Once the council
// is idle the owner has an allocation, and gets its own root: an idle fold is
// written on it, and the next turn forks it -- or, after a fold, the root the
// idle council built from the compacted conversation.
func TestTheIdleCouncilGivesTheOwnerItsRoot(t *testing.T) {
	for _, pressure := range []float64{0.8, 0} {
		councilRoots.reset()
		councilCompactions.reset()
		e := &councilEngine{route: `{"route":"council"}`}
		kv := &fakeKV{unowned: true, liveAfter: 16384, used: 900, session: "conv-1", sessPressure: pressure}
		s := polykvCouncil(t, e, kv, councilOn())
		req := longCouncilReq("conv-1", "Why is the sky blue?")
		chatChunks(t, s, req)
		councilIdle.Wait()

		kv.mu.Lock()
		if kv.pools[0].session != "" || !slices.Contains(kv.released, 0) {
			t.Fatalf("the first root %+v released %v: want it unowned and gone with the turn", kv.pools[0], kv.released)
		}
		promoted, rebuilt := -1, -1
		for _, p := range kv.pools[1:] {
			switch {
			case p.parent == nil && p.session == "conv-1" && p.text == kv.pools[0].text:
				promoted = p.id
			case p.parent == nil && p.session == "conv-1" && strings.Contains(p.text, compactionSummaryHeading):
				rebuilt = p.id
			}
		}
		first := len(kv.pools)
		kv.mu.Unlock()
		if promoted < 0 {
			t.Fatalf("pressure %v: the owner was not given its root", pressure)
		}
		e.mu.Lock()
		for i, r := range e.roles {
			if r == "compaction-writer" {
				if pl := e.placements[i]; pl == nil || pl.PoolID == nil || *pl.PoolID != promoted {
					t.Errorf("the idle writer's placement %+v, want the owner's root %d", pl, promoted)
				}
			}
		}
		e.mu.Unlock()
		if (rebuilt >= 0) != (pressure > 0) {
			t.Fatalf("pressure %v: root rebuilt from the compacted conversation = %d", pressure, rebuilt)
		}

		chatChunks(t, s, nextTurn(req, "And sunsets?"))
		councilIdle.Wait()
		kv.mu.Lock()
		want := promoted
		if pressure > 0 {
			want = rebuilt
		}
		if r := kv.pools[first]; r.parent == nil || *r.parent != want {
			t.Errorf("pressure %v: the second turn's root forks %v, want %d", pressure, r.parent, want)
		}
		kv.mu.Unlock()
	}
}

func TestARootRegistryLetsGoOfWhatItDisplaces(t *testing.T) {
	r := &rootRegistry{m: map[string]councilRoot{}}
	kv := &fakeKV{}
	if _, had := r.put("a", councilRoot{id: 1, kv: kv}); had {
		t.Error("an empty registry displaced a root")
	}
	if _, had := r.put("a", councilRoot{id: 1, kv: kv}); had {
		t.Error("the same root displaced itself")
	}
	if old, had := r.put("a", councilRoot{id: 2, kv: kv}); !had || old.id != 1 {
		t.Errorf("put over root 1 returned %v %v", old, had)
	}
}

// A promotion that lands after the next turn kept its own root displaces
// that one, which is let go rather than left holding a pool seat.
func TestKeepingARootReleasesTheOneItDisplaces(t *testing.T) {
	councilRoots.reset()
	defer councilRoots.reset()
	kv := &fakeKV{}
	councilRoots.put("conv-1", councilRoot{id: 7, kv: kv, chain: []int{5}})
	tr := &councilTree{kv: kv, owner: "conv-1", kept: &councilRoot{id: 9, kv: kv}}
	tr.mu.Lock()
	tr.keepRootLocked(t.Context())
	tr.mu.Unlock()
	if !slices.Equal(kv.released, []int{7, 5}) {
		t.Errorf("released %v, want the displaced root and its chain, newest first", kv.released)
	}
	if r, ok := councilRoots.take("conv-1"); !ok || r.id != 9 {
		t.Errorf("kept %v, want root 9", r)
	}
}

// A next message that arrives while the idle council is still building the
// owner's root waits for it, rather than build a second copy beside it.
func TestTheNextTurnWaitsForTheOwnersRoot(t *testing.T) {
	councilRoots.reset()
	kv := &fakeKV{councilRunner: &councilRunner{e: &councilEngine{}}}
	done := councilRoots.promotion("conv-1")
	tr := &councilTree{kv: kv, owner: "conv-1", layers: map[string]*councilLayer{}}
	began := make(chan struct{})
	go func() {
		tr.begin(t.Context())
		close(began)
	}()
	select {
	case <-began:
		t.Fatal("the turn began while the owner's root was being built")
	case <-time.After(50 * time.Millisecond):
	}
	done()
	select {
	case <-began:
	case <-time.After(5 * time.Second):
		t.Fatal("the turn did not begin once the root was built")
	}
}

// clientRootText is the root the council builds for req with no client pool.
func clientRootText(t *testing.T, req api.ChatRequest) string {
	t.Helper()
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: req.SessionID}
	chatChunks(t, polykvCouncil(t, e, kv, councilOn()), req)
	councilIdle.Wait()
	for _, p := range kv.pools {
		if p.parent == nil {
			return p.text
		}
	}
	t.Fatal("no root was built")
	return ""
}

func named(id int) *api.Placement { return &api.Placement{PoolID: &id} }

// A council turn that names the client's pool forks its root from it when
// the conversation starts with it, and never lets it go.
func TestACouncilRootStandsOnTheClientsPool(t *testing.T) {
	req := api.ChatRequest{Model: "council", SessionID: "conv-client", Messages: []api.Message{{Role: "user", Content: "Why is the sky blue?"}}}
	root := clientRootText(t, req)
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-client", pools: []fakePool{{id: 0, session: "cline", text: root[:len(root)/2]}}}
	s := polykvCouncil(t, e, kv, councilOn())
	req.Placement = named(0)
	chatChunks(t, s, req)
	councilIdle.Wait()
	kv.mu.Lock()
	defer kv.mu.Unlock()
	stood := false
	for _, p := range kv.pools[1:] {
		if p.parent == nil {
			t.Errorf("a root %d was built from nothing beside the client's pool", p.id)
		}
		if p.parent != nil && *p.parent == 0 && p.text == root {
			stood = true
		}
	}
	if !stood {
		t.Errorf("no root forked from the client's pool; pools %+v", kv.pools)
	}
	if slices.Contains(kv.released, 0) {
		t.Error("the council released the client's pool")
	}
}

// A client pool the conversation does not start with is refused by the
// engine; the council builds its own root beside it and answers.
func TestAClientPoolThatDoesNotMatchIsLeftAlone(t *testing.T) {
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-other", pools: []fakePool{{id: 0, session: "cline", text: "<something else entirely>"}}}
	s := polykvCouncil(t, e, kv, councilOn())
	_, content := joined(chatChunks(t, s, api.ChatRequest{Model: "council", SessionID: "conv-other", Placement: named(0), Messages: []api.Message{{Role: "user", Content: "Why is the sky blue?"}}}))
	councilIdle.Wait()
	if content == "" {
		t.Fatal("no answer")
	}
	kv.mu.Lock()
	defer kv.mu.Unlock()
	own := false
	for _, p := range kv.pools[1:] {
		own = own || p.parent == nil
	}
	if !own || slices.Contains(kv.released, 0) {
		t.Errorf("own root %v, released %v: want a root of its own and the client's pool kept", own, kv.released)
	}
}

// When the client names another pool, the root forked from the old one is
// released rather than extended, so the client can let its old pool go.
func TestANewClientPoolLetsTheOldRootGo(t *testing.T) {
	req := api.ChatRequest{Model: "council", SessionID: "conv-move", Messages: []api.Message{{Role: "user", Content: "Why is the sky blue?"}}}
	root := clientRootText(t, req)
	councilRoots.reset()
	e := &councilEngine{route: `{"route":"council"}`}
	kv := &fakeKV{grant: 16384, used: 900, session: "conv-move", pools: []fakePool{
		{id: 0, session: "cline", text: root[:len(root)/2]},
		{id: 1, session: "cline", text: root[:len(root)/3]},
	}}
	s := polykvCouncil(t, e, kv, councilOn())
	req.Placement = named(0)
	chatChunks(t, s, req)
	councilIdle.Wait()
	first := -1
	kv.mu.Lock()
	for _, p := range kv.pools[2:] {
		if p.parent != nil && *p.parent == 0 {
			first = p.id
		}
	}
	before := len(kv.pools)
	kv.mu.Unlock()
	if first < 0 {
		t.Fatalf("the first turn's root did not stand on pool 0: %+v", kv.pools)
	}
	next := nextTurn(req, "And sunsets?")
	next.Placement = named(1)
	chatChunks(t, s, next)
	councilIdle.Wait()
	kv.mu.Lock()
	defer kv.mu.Unlock()
	if !slices.Contains(kv.released, first) {
		t.Errorf("the root %d on the old client pool was kept; released %v", first, kv.released)
	}
	for _, p := range kv.pools[before:] {
		if p.parent != nil && *p.parent == first {
			t.Errorf("pool %d extends the old root under the new client pool", p.id)
		}
	}
	if slices.Contains(kv.released, 0) || slices.Contains(kv.released, 1) {
		t.Errorf("released a client pool: %v", kv.released)
	}
}

// A root the engine made unowned -- its session had ended -- is never kept:
// nothing releases an unowned pool when a session closes, so kept it would
// outlive the conversation (b133: three pinned orphans after a client closed
// its sessions while the council was idle).
func TestAnUnownedRootIsNeverKept(t *testing.T) {
	t.Run("promotion", func(t *testing.T) {
		councilRoots.reset()
		councilCompactions.reset()
		e := &councilEngine{route: `{"route":"council"}`}
		kv := &fakeKV{unowned: true, liveAfter: 16384, used: 900, session: "conv-gone", ownerGone: true}
		s := polykvCouncil(t, e, kv, councilOn())
		chatChunks(t, s, longCouncilReq("conv-gone", "Why is the sky blue?"))
		councilIdle.Wait()
		kv.mu.Lock()
		defer kv.mu.Unlock()
		promoted := -1
		for _, p := range kv.pools {
			if p.parent == nil && p.session == "conv-gone" {
				promoted = p.id
			}
		}
		if promoted < 0 {
			t.Fatal("the idle council did not try to give the owner its root")
		}
		if !slices.Contains(kv.released, promoted) {
			t.Errorf("the unowned root %d was not released: %v", promoted, kv.released)
		}
		if _, kept := councilRoots.m["conv-gone"]; kept {
			t.Error("the unowned root was kept for the next turn")
		}
	})
	t.Run("turn", func(t *testing.T) {
		councilRoots.reset()
		councilCompactions.reset()
		e := &councilEngine{route: `{"route":"council"}`}
		kv := &fakeKV{grant: 16384, used: 900, session: "conv-gone2", ownerGone: true}
		s := polykvCouncil(t, e, kv, councilOn())
		chatChunks(t, s, longCouncilReq("conv-gone2", "Why is the sky blue?"))
		councilIdle.Wait()
		kv.mu.Lock()
		defer kv.mu.Unlock()
		for _, p := range kv.pools {
			if p.parent == nil && !slices.Contains(kv.released, p.id) {
				t.Errorf("root %d outlived the turn: released %v", p.id, kv.released)
			}
		}
		if _, kept := councilRoots.m["conv-gone2"]; kept {
			t.Error("the unowned root was kept for the next turn")
		}
	})
}

// A client that leaves takes its council with it: every member session its
// turn ran on is closed, the owner's never.
func TestAClientThatLeavesClosesItsCouncilsSessions(t *testing.T) {
	kv := &fakeKV{}
	cm := &councilMembers{session: "conv-left", tree: &councilTree{kv: kv, owner: "conv-left"}}
	for _, id := range []string{"conv-left~researcher-2", "conv-left~researcher-1", "conv-left~synthesizer", "conv-left~researcher-1"} {
		cm.opened(id)
	}
	cm.closeSessions()
	if want := []string{"conv-left~researcher-1", "conv-left~researcher-2", "conv-left~synthesizer"}; !slices.Equal(kv.closed, want) {
		t.Errorf("closed %v, want %v", kv.closed, want)
	}
}
