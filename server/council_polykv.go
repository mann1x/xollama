package server

// xollama: a council turn on PolyKV -- plans/agentic-council-chat.md ("PolyKV
// layout for this flow", "Context, pressure and compaction"). Additive; reached
// from server/council.go when the runner can carry a pool tree.
//
// The planner runs on the council's OWNER session, which books the window,
// attached to the conversation's ROOT pool (guide §6.2, arm C), so the
// conversation is held once: in the root, charged to the owner, and never
// again in the planner's own cells. Every other member is a WORKER: it
// attaches to a pool holding everything it shares with the others and
// prefills only its own instruction, charged to the owner. The tree is not
// spelled out here; it falls out of the members' messages. A worker's layer is
// its conversation up to the opener of its last turn, and each layer forks the
// longest layer already built that it extends:
//
//	P1  the conversation (the root)       the planner
//	 └ P2r  + the plan                    researchers
//	    └ P2f  + the findings             critics
//	       └ P3s  + the critiques         synthesizer
//
// The layers live for one turn. The owner stays open between turns and keeps
// its root, which the idle council summarises on and the next turn forks, so
// only what is new is prefilled. The first turn's root has no owner yet (the
// owner books its window on the planner's first call): it needs
// pool_unowned_v1, and goes with the turn. The owner's booking follows the
// engine's pressure: shrunk while others are refused, grown back when they
// are not.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/internal/council"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/types/xollama"
)

// councilSentinel stands in for the next turn when a layer is rendered, so the
// layer ends exactly where the shared template stops: at the opener of the
// turn that differs.
const councilSentinel = "\u2063COUNCIL-SENTINEL\u2063"

// The owner pressures at which the conversation is compacted: before a turn
// (Cerebriline's threshold, guide §6.5), and after an answer while the
// council waits for the next message.
const (
	defaultCompactAt     = xollama.DefaultCouncilCompactAt
	defaultIdleCompactAt = xollama.DefaultCouncilIdleCompactAt
)

// councilReserve is the room a turn needs on top of the conversation, in
// tokens, for the plan and the members' replies to live in the owner's window.
// Only the roles on the council's own model live there: a role on another
// model, local, cloud or remote, runs on its own and books nothing here. A
// member may write its whole reply cap, its thinking inside it, so the cap is
// booked.
func councilReserve(cfg council.Config) int {
	n := 0
	for _, r := range []struct {
		role  council.Role
		count int
	}{{council.Planner, 1}, {council.Synthesizer, 1}, {council.Researcher, cfg.Researchers}, {council.Critic, cfg.Critics}} {
		if cfg.OnLead(r.role) {
			n += r.count * cfg.Cap(r.role)
		}
	}
	return n + 1024 // the role instructions and the templates around them
}

// councilTree places one council turn's calls on the engine.
type councilTree struct {
	// onOwner runs, one at a time, the workers that had no layer to attach
	// to and so run on the owner's session, inside its window (place).
	onOwner sync.Mutex

	kv     llm.PolyKV
	render func(ctx context.Context, msgs []api.Message) (string, error)
	// rendered keeps the segments of the latest renders, for a pool over a
	// prefix of one (poolSegments).
	rendered *renderedSegments
	tokenize func(ctx context.Context, s string) ([]int, error)
	owner    string
	// window and floor are the ask; grant is what the engine gave, once known.
	// floorStated is whether the model's settings name a floor: an unstated
	// one is the window for every later decision (the owner is never shrunk
	// below it), but the first booking does not insist on it (firstFloor).
	window, floor int
	floorStated   bool
	compactAt     float64
	idleCompactAt float64
	// unowned is the whole-pool council (num_ctx 0, pool_unowned_v1): the
	// planner books no window, and the layers belong to no session.
	unowned bool
	// canUnown is pool_unowned_v1: a pool may belong to no session. Without
	// it the first turn, whose owner holds no allocation yet, builds no root.
	canUnown bool
	// reserve is the turn's room on top of the conversation (councilReserve).
	reserve int
	// roomMu makes one member at a time ask the owner for room (roomFor).
	roomMu sync.Mutex
	// numCtx is the conversation's num_ctx, the loaded context for num_ctx 0.
	numCtx int
	// clientPool is the pool the client named (client_placement_v1). The
	// conversation's root forks from it when the council's prompt starts
	// with the pool's tokens; it is never released here.
	clientPool *int
	// refusing is set when /kv reports the engine refusing others.
	refusing bool

	// root is this turn's conversation pool, which the planner runs attached
	// to, so the conversation is held once: in the pool, never again in the
	// planner's own session. kept is the previous turn's root, still owned by
	// the owner's allocation, which this turn extends instead of prefilling
	// the conversation again.
	root *councilLayer
	kept *councilRoot
	// promote is the text of a first turn's unowned root, which the idle
	// council builds again for the owner (promoteRoot).
	promote  string
	promoted func() // ends the promotion's mark in councilRoots

	mu     sync.Mutex
	grant  int
	layers map[string]*councilLayer
	order  []*councilLayer // creation order, for release and for parents
	// recurrent is set when the engine keeps a recurrent state per sequence
	// (/kv reports an rs block). Every pool then holds one of a handful of
	// state cells, so a stage's layer is released once its members are done.
	recurrent bool
	workers   map[string]*councilLayer // worker session -> the layer it attached to
	// stashTurn is set when the request ends with the members' tool calls:
	// its layers are kept for the turn's next round trip (council_layers_kept.go).
	// stashed is the last round trip's, until the turn is known (adopt);
	// adopted is what adopt took, until the root is settled (buildRoot).
	stashTurn string
	stashed   *councilStash
	adopted   []*councilLayer
	// flying counts the owner-bound members in flight, landings those that
	// finished; landed is closed as each lands (council_owner_full.go).
	flying, landings int
	landed           chan struct{}
}

type councilLayer struct {
	text  string
	ready chan struct{}
	id    int
	err   error
	// Guarded by the tree's mu.
	users    int  // workers attached and not yet closed
	root     bool // the conversation's own layer, kept for the whole turn
	released bool
	used     bool          // asked for by this request (council_layers_kept.go)
	parent   *councilLayer // the layer it forks, nil for a root
	// keep outlives the turn: the conversation's root, owned by the owner,
	// for the next turn to extend. chain is the older roots it was forked
	// from, oldest first.
	keep  bool
	chain []int
	// clientPool is the pool the client named when this root was built
	// (client_placement_v1), whether or not the root could stand on it.
	clientPool *int
}

// councilRoot is a conversation's root pool, kept between turns. kv is the
// runner it lives on: a new runner has none of the old one's pools.
type councilRoot struct {
	id    int
	text  string
	kv    llm.PolyKV
	chain []int
	// clientPool is the pool the client named when the root was built. The
	// root is never extended under another: a root forked from a client's
	// pool is its child, and the engine releases no pool with a child, so
	// holding it would keep the client from letting its old pool go.
	clientPool *int
}

// samePool reports whether two named pools are the same, none being one.
func samePool(a, b *int) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// councilRoots holds each conversation's kept root, by owner session.
var councilRoots = &rootRegistry{m: map[string]councilRoot{}}

type rootRegistry struct {
	mu sync.Mutex
	m  map[string]councilRoot
	// promoting is the owners whose idle council is building their root; the
	// next turn waits for it rather than build a second copy beside it.
	promoting map[string]chan struct{}
}

// promotion marks owner's root as being built. done must be called.
func (r *rootRegistry) promotion(owner string) (done func()) {
	ch := make(chan struct{})
	r.mu.Lock()
	if r.promoting == nil {
		r.promoting = map[string]chan struct{}{}
	}
	r.promoting[owner] = ch
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		if r.promoting[owner] == ch {
			delete(r.promoting, owner)
		}
		r.mu.Unlock()
		close(ch)
	}
}

// wait returns once no root is being built for owner, or ctx ends.
func (r *rootRegistry) wait(ctx context.Context, owner string) {
	r.mu.Lock()
	ch := r.promoting[owner]
	r.mu.Unlock()
	if ch == nil {
		return
	}
	select {
	case <-ch:
	case <-ctx.Done():
	}
}

func (r *rootRegistry) take(owner string) (councilRoot, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[owner]
	delete(r.m, owner)
	return v, ok
}

// put keeps v for owner and returns the root it displaced, if any, which is
// the caller's to let go.
func (r *rootRegistry) put(owner string, v councilRoot) (councilRoot, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, had := r.m[owner]
	r.m[owner] = v
	return old, had && (old.id != v.id || old.kv != v.kv)
}

func (r *rootRegistry) reset() {
	r.mu.Lock()
	r.m, r.promoting = map[string]councilRoot{}, nil
	r.mu.Unlock()
}

// ownerPlacement is the planner's: the owner session and its window, attached
// to the conversation's root when its prompt extends it. Before the grant is
// known it asks [floor, window]; afterwards it states the grant, which is how
// a resumed booking continues rather than re-negotiating. A root with no
// owner yet sits outside the window (the first turn), so the window need only
// hold the planner's own tokens, and the floor comes down to that.
func (t *councilTree) ownerPlacement(ctx context.Context, msgs []api.Message) *llm.Placement {
	root := t.rootFor(ctx, msgs)
	t.mu.Lock()
	defer t.mu.Unlock()
	var p *llm.Placement
	switch {
	case t.unowned:
		if root == nil {
			return nil
		}
		p = &llm.Placement{}
	case t.grant > 0:
		p = &llm.Placement{NumCtx: t.grant, NumCtxMin: t.grant}
	default:
		p = &llm.Placement{NumCtx: t.window, NumCtxMin: t.firstFloor(root != nil && !root.keep)}
	}
	if root != nil {
		id := root.id
		p.PoolID = &id
	}
	return p
}

// ownerWindow is the owner's booking with no pool: what a call on the owner
// states when it does not read the conversation's root.
func (t *councilTree) ownerWindow() *llm.Placement {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.grant > 0 {
		return &llm.Placement{NumCtx: t.grant, NumCtxMin: t.grant}
	}
	return &llm.Placement{NumCtx: t.window, NumCtxMin: t.firstFloor(false)}
}

// firstFloor is the least window the owner's first booking accepts.
//
// A floor the model states is kept: the operator asked for all of it or
// nothing. Unstated, it used to be the whole window, and a model whose context
// is no larger than what its council asks for could then never be booked: the
// conversation's root pool is cut from the same cells, so the largest window
// the engine can give is the context less the pool (measured: a 16,384 model,
// a 13-cell root, "largest admissible 16371 < num_ctx_min 16384", refused
// every 2 s until the turn failed with a 503). An unstated floor is now the
// turn's reserve, never more than half the window nor less than 4096, and
// the engine grants the largest window it has above that.
//
// rootUnowned is a root no session owns yet (the first turn): it sits outside
// the window, so a stated floor comes down to the reserve too.
func (t *councilTree) firstFloor(rootUnowned bool) int {
	room := max(4096, roundUp(t.reserve, 256))
	if !t.floorStated {
		return min(t.window, room, max(4096, roundUp(t.window/2, 256)))
	}
	if rootUnowned {
		return min(t.floor, room)
	}
	return t.floor
}

// rootFor is the root pool msgs can attach to: this turn's, else the one kept
// from the last turn (the summary of the old turns is asked on it, before this
// turn builds its own). Nil when the prompt does not extend it.
func (t *councilTree) rootFor(ctx context.Context, msgs []api.Message) *councilLayer {
	t.mu.Lock()
	root := t.root
	if root == nil && t.kept != nil {
		root = &councilLayer{text: t.kept.text, id: t.kept.id, keep: true}
	}
	t.mu.Unlock()
	if root == nil {
		return nil
	}
	full, err := t.render(ctx, msgs)
	if err != nil || !strings.HasPrefix(full, root.text) {
		return nil
	}
	return root
}

// rootText is the conversation's root: what every planner prompt starts with.
// A decision and a plan continue the conversation with a user turn, a direct
// answer with the assistant's, so the root ends where those two part: after
// the next turn's opener token, before its role.
func (t *councilTree) rootText(ctx context.Context, conv []api.Message) (string, error) {
	user, err := t.cut(ctx, conv)
	if err != nil {
		return "", err
	}
	answer, err := t.render(ctx, conv)
	if err != nil {
		return "", err
	}
	n := 0
	for n < len(user) && n < len(answer) && user[n] == answer[n] {
		n++
	}
	return user[:n], nil
}

// buildRoot makes this turn's root pool before the planner's first call. It
// extends the root kept from the last turn when the conversation still starts
// with it -- prefilling only what is new -- and otherwise builds it afresh
// and lets the old one go. It belongs to the owner when the owner holds an
// allocation (so it counts in the owner's pressure, and outlives the turn);
// on the first turn there is none yet, so the root is unowned and released
// with the turn.
//
// The error is the engine's refusal of a new root, which the caller answers by
// compacting when it is llm.ErrSessionFull.
func (t *councilTree) buildRoot(ctx context.Context, conv []api.Message) error {
	text, err := t.rootText(ctx, conv)
	if err != nil {
		// Not the engine's refusal (the caller compacts on that): the root's
		// text could not be made, so no member shares the conversation.
		slog.Warn("council: could not render the conversation root; each member holds its own copy", "error", err)
		return nil
	}
	if text == "" {
		slog.Debug("council: no conversation root")
		return nil
	}
	t.mu.Lock()
	live := t.grant > 0 && !t.unowned
	prev := t.kept
	t.kept = nil
	t.mu.Unlock()
	if !live && !t.canUnown {
		return nil
	}
	owner := ""
	if live {
		owner = t.owner
	}

	var p llm.PoolInfo
	var chain []int
	built := false
	switch {
	case prev != nil && !samePool(prev.clientPool, t.clientPool):
		// The client named another pool: the old root goes (below), so the
		// client can let its old pool go.
	case prev != nil && prev.text == text:
		p, chain, built = llm.PoolInfo{ID: prev.id, Len: len(text)}, prev.chain, true
		prev = nil // the same pool: nothing to let go
	case prev != nil && !t.recurrent && len(prev.chain) < councilRootChain && strings.HasPrefix(text, prev.text):
		// The engine never releases a pool with a child, so the old root
		// stays as the new one's parent; each is charged only its own part.
		pid := prev.id
		if p, err = t.kv.CreatePool(ctx, owner, &pid, text, t.rendered.cut(text)); err == nil {
			chain, built = append(slices.Clone(prev.chain), prev.id), true
			prev = nil
		} else {
			slog.Debug("council: could not extend the conversation root", "pool", pid, "error", err)
		}
	}
	if prev != nil {
		// The layers adopted from the last round trip stand on the old
		// root: they go first, or the engine keeps it for its children.
		t.dropAdopted(ctx)
		// Let the old root go before building afresh: it counts against the
		// same allocation. Still the owner's: begin found its allocation live,
		// and nobody else books this session between turns.
		t.releaseRoot(ctx, prev)
	}
	var refused error
	if !built {
		if p, refused = t.createRoot(ctx, owner, text); refused != nil {
			slog.Info("council: conversation root not built; the planner holds its own copy", "error", refused)
			return refused
		}
	}
	// Kept only when the engine charged it to the owner: an unowned pool is
	// not released when the session ends, so kept it would outlive it.
	keep := live && p.OwnedBy(owner)
	l := &councilLayer{text: text, ready: make(chan struct{}), id: p.ID, root: true, keep: keep, chain: chain, clientPool: t.clientPool}
	close(l.ready)
	t.mu.Lock()
	if !live && !t.unowned && t.promoted == nil {
		// The idle council will build the owner its own (promoteRoot). Marked
		// now, while the turn runs, so a next message that arrives the moment
		// this answer ends waits for it.
		t.promoted = councilRoots.promotion(t.owner)
	}
	t.layers[layerKey(text)] = l
	t.order = append(t.order, l)
	t.root = l
	t.mu.Unlock()
	slog.Debug("council: conversation root", "pool", p.ID, "len", p.Len, "own", p.OwnLen, "kept", live)
	return nil
}

// createRoot makes a conversation root. It forks the client's pool when the
// client named one and the conversation starts with it -- the engine checks
// that token for token, and refuses a fork that does not -- and otherwise
// builds the root from nothing, beside the client's pool.
func (t *councilTree) createRoot(ctx context.Context, owner, text string) (llm.PoolInfo, error) {
	if t.clientPool != nil {
		p, err := t.kv.CreatePool(ctx, owner, t.clientPool, text, t.rendered.cut(text))
		if err == nil {
			return p, nil
		}
		slog.Info("council: the conversation root could not stand on the client's pool; building its own", "pool", *t.clientPool, "error", err)
	}
	return t.kv.CreatePool(ctx, owner, nil, text, t.rendered.cut(text))
}

// releaseRoot lets a kept root go, and the older roots it was forked from,
// newest first: the engine releases only a pool with no child.
func (t *councilTree) releaseRoot(ctx context.Context, r *councilRoot) {
	ids := append(slices.Clone(r.chain), r.id)
	for i := len(ids) - 1; i >= 0; i-- {
		if err := t.kv.ReleasePool(ctx, ids[i]); err != nil {
			unreleased("the last turn's root", ids[i], err)
			return
		}
	}
}

// unreleased names a pool the engine did not let go. Its cells stay booked in
// the owner's allocation until the session ends, and a later stage or the
// synthesizer may then not be seated (bug-118), so it is said at Warn: the
// line that explains a refusal minutes later.
func unreleased(what string, pool int, err error) {
	slog.Warn("council: could not release "+what+"; its cells stay booked in the owner", "pool", pool, "error", err)
}

// dropKept lets the kept root go before the conversation is compacted from
// text on the owner. The fold replaces what the root holds, and the text path
// does not read it; kept, it filled the owner's window beside the text pieces
// (measured on b133: "its pools and workers hold 12197, the prompt needs 9962
// private"). The idle fold builds the root again from the compacted
// conversation; a fold that fails costs the next turn a rebuild.
func (t *councilTree) dropKept(ctx context.Context) {
	t.dropAdopted(ctx) // they stand on the root
	t.mu.Lock()
	r := t.kept
	t.kept = nil
	t.mu.Unlock()
	if r == nil {
		if v, ok := councilRoots.take(t.owner); ok && v.kv == t.kv {
			r = &v
		}
	} else if v, ok := councilRoots.take(t.owner); ok && v.id != r.id {
		councilRoots.put(t.owner, v)
	}
	if r != nil {
		slog.Debug("council: kept root released for a fold from text", "session", t.owner, "pool", r.id)
		t.releaseRoot(ctx, r)
	}
}

// councilRootChain is how many older roots a kept root may stand on before
// the next turn builds it afresh: each is a pool seat, and a pool with a
// child can never be released.
const councilRootChain = 2

// ownerGrant is the window the engine granted the owner, when it is known
// and the owner holds one: an unowned tree's owner books per request.
func (t *councilTree) ownerGrant() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.unowned {
		return 0
	}
	return t.grant
}

// learnGrant reads the owner's booking from a /kv answer.
func (t *councilTree) learnGrant(k llm.KVStatus) (llm.KVAllocation, bool) {
	a, ok := k.Session(t.owner)
	if ok && a.Window > 0 {
		t.mu.Lock()
		t.grant = a.Window
		t.mu.Unlock()
	}
	return a, ok
}

// workerPlacement attaches a worker to the pool of its layer. Nil means the
// worker could not be pooled and runs on its own, sized booking.
func (t *councilTree) workerPlacement(ctx context.Context, msgs []api.Message, session string) *llm.Placement {
	// The layer is what precedes the member's own instruction: the stage
	// every member of its step shares. A member resumed
	// after tool calls (9.5) carries its turns and results after that; a
	// layer cut after them would be a pool of its own on every round trip,
	// and with two results in a row -- which a template may render as one
	// block -- no prefix at all (measured on b137: unpooled, it booked its
	// own cells beside an owner holding the whole cache, and waited out
	// admission).
	// The member's own part starts at its instruction, not at the last user
	// message: its mates' notes, the user's system prompt and the council's
	// nudges come after it, and a layer cut there held the member's own
	// instruction -- two researchers of one step built two layers (569747788,
	// hard: pools 13 and 14, one per researcher, each 6724 long).
	own := council.OwnPart(msgs)
	if own < 0 {
		own = len(msgs) - 1
		for own > 0 && msgs[own].Role != "user" {
			own--
		}
	}
	if own < 1 {
		return nil
	}
	layerMsgs := msgs[:own]
	text, err := t.cut(ctx, layerMsgs)
	if err != nil || text == "" {
		slog.Debug("council: no pool layer for a member", "error", err)
		return nil
	}
	full, err := t.render(ctx, msgs)
	if err != nil || !strings.HasPrefix(full, text) {
		// Rule 5 of the guide: attach only to a byte-prefix of what is sent.
		slog.Debug("council: a member's prompt does not extend its layer; not pooled")
		return nil
	}
	l, err := t.layer(ctx, text, layerMsgs)
	if err != nil {
		slog.Warn("council: pool not built, member runs unpooled and prefills its own copy", "session", session, "error", err)
		return nil
	}
	t.mu.Lock()
	l.users++
	if t.workers == nil {
		t.workers = map[string]*councilLayer{}
	}
	t.workers[session] = l
	t.mu.Unlock()
	id := l.id
	return &llm.Placement{PoolID: &id}
}

// cut renders msgs followed by a sentinel turn and keeps what precedes it.
func (t *councilTree) cut(ctx context.Context, msgs []api.Message) (string, error) {
	full, err := t.render(ctx, append(slices.Clone(msgs), api.Message{Role: "user", Content: councilSentinel}))
	if err != nil {
		return "", err
	}
	i := strings.Index(full, councilSentinel)
	if i <= 0 {
		return "", errors.New("the template does not carry the sentinel through")
	}
	return full[:i], nil
}

// layer returns the pool for text, building it once however many members ask.
// It forks the longest built layer that text extends; with none, it builds the
// conversation's own layer first when text extends that, so the conversation
// is prefilled once per turn rather than once per branch.
func (t *councilTree) layer(ctx context.Context, text string, msgs []api.Message) (*councilLayer, error) {
	key := layerKey(text)
	t.mu.Lock()
	if l, ok := t.layers[key]; ok {
		l.used = true
		t.mu.Unlock()
		select {
		case <-l.ready:
			return l, l.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	l := &councilLayer{text: text, ready: make(chan struct{}), used: true}
	t.layers[key] = l
	idle := t.idleLeavesLocked(text)
	t.mu.Unlock()
	t.releaseLayers(ctx, idle)
	t.mu.Lock()
	parent := t.parentLocked(text)
	t.mu.Unlock()

	if parent == nil {
		if root := t.conversationLayer(ctx, msgs, text); root != nil {
			parent = root
		}
	}
	var pid *int
	if parent != nil {
		pid = &parent.id
	}
	owner := t.owner
	if t.unowned {
		owner = ""
	}
	p, err := t.kv.CreatePool(ctx, owner, pid, text, t.rendered.cut(text))
	l.id, l.err = p.ID, err
	if err == nil {
		t.mu.Lock()
		l.parent = parent
		t.order = append(t.order, l)
		t.mu.Unlock()
		parentID := -1
		if pid != nil {
			parentID = *pid
		}
		slog.Debug("council: pool built", "pool", p.ID, "parent", parentID, "len", p.Len, "own", p.OwnLen, "key", key, "warning", p.Warn)
		t.logLayerText(l) // council_layer_log.go
	}
	close(l.ready)
	return l, err
}

// conversationLayer builds the layer of the conversation alone -- everything
// up to the first message the council itself added -- when text extends it.
func (t *councilTree) conversationLayer(ctx context.Context, msgs []api.Message, text string) *councilLayer {
	n := conversationEnd(msgs)
	if n <= 0 || n >= len(msgs) {
		return nil
	}
	root, err := t.cut(ctx, msgs[:n])
	if err != nil || root == "" || root == text || !strings.HasPrefix(text, root) {
		return nil
	}
	l, err := t.layer(ctx, root, msgs[:n])
	if err != nil {
		return nil
	}
	t.mu.Lock()
	l.root = true
	t.mu.Unlock()
	return l
}

// conversationEnd is the index of the first message the council added: the
// planner's instruction, which every council message sequence carries.
func conversationEnd(msgs []api.Message) int {
	for i, m := range msgs {
		if m.Role == "user" && council.IsPlannerRequest(m.Content) {
			return i
		}
	}
	return -1
}

// idleLeavesLocked is, on a recurrent-state engine, every layer a new one
// makes redundant: built, not the conversation's, no worker on it, and no
// child (the engine refuses to release a parent). Its members are done, and
// holding it would keep one of the engine's few state cells from the next
// stage: at 131k on the 3090 the elastic cache stayed at 4 cells, and a turn
// that kept all four layers could never seat its synthesizer (bug-118).
func (t *councilTree) idleLeavesLocked(text string) []*councilLayer {
	if !t.recurrent {
		return nil
	}
	var out []*councilLayer
	for _, l := range t.order {
		if l.err != nil || l.released || l.root || l.users > 0 || l.text == text {
			continue
		}
		if t.hasChildLocked(l) {
			continue
		}
		l.released = true
		out = append(out, l)
	}
	return out
}

func (t *councilTree) hasChildLocked(p *councilLayer) bool {
	for _, l := range t.order {
		if l != p && !l.released && len(l.text) > len(p.text) && strings.HasPrefix(l.text, p.text) {
			return true
		}
	}
	return false
}

func (t *councilTree) releaseLayers(ctx context.Context, ls []*councilLayer) {
	for _, l := range ls {
		if err := t.kv.ReleasePool(ctx, l.id); err != nil {
			unreleased("a finished layer", l.id, err)
			continue
		}
		slog.Debug("council: released a finished layer", "pool", l.id)
	}
}

func (t *councilTree) parentLocked(text string) *councilLayer {
	var best *councilLayer
	for _, l := range t.order {
		if l.err == nil && !l.released && len(l.text) < len(text) && strings.HasPrefix(text, l.text) {
			if best == nil || len(l.text) > len(best.text) {
				best = l
			}
		}
	}
	return best
}

func layerKey(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:8])
}

// release frees the turn's pools, newest first, so no child outlives its parent.
func (t *councilTree) release() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	t.mu.Lock()
	var order []*councilLayer
	var keep *councilLayer
	for _, l := range t.order {
		switch {
		case l.released:
		case l.keep:
			keep = l
		default:
			order = append(order, l)
		}
	}
	order = t.stashLocked(order, keep)
	t.order, t.layers = nil, map[string]*councilLayer{}
	if keep != nil {
		// The idle council summarises on it; the next turn extends it.
		t.kept = &councilRoot{id: keep.id, text: keep.text, kv: t.kv, chain: keep.chain, clientPool: keep.clientPool}
		t.keepRootLocked(ctx)
	} else if t.root != nil && !t.unowned {
		// A first turn's root had no owner and goes with the turn; promote
		// builds the owner its own once the council is idle.
		t.promote = t.root.text
	}
	t.root = nil
	t.mu.Unlock()
	for i := len(order) - 1; i >= 0; i-- {
		if err := t.kv.ReleasePool(ctx, order[i].id); err != nil {
			unreleased("a pool", order[i].id, err)
		}
	}
}

// keepRootLocked registers t.kept for the next turn, letting go of any root
// it displaces: a promotion that landed after the next turn began.
func (t *councilTree) keepRootLocked(ctx context.Context) {
	if old, had := councilRoots.put(t.owner, *t.kept); had && old.kv == t.kv {
		t.releaseRoot(ctx, &old)
	}
}

// promoteRoot runs while the council is idle after a first turn. That turn's
// root was built before the owner held an allocation, so it had none and went
// with the turn; now the owner has one, it gets its own root, charged to it.
// The idle council's pressure then counts the conversation, and the next turn
// forks the root instead of prefilling the conversation again.
func (t *councilTree) promoteRoot(ctx context.Context) {
	t.mu.Lock()
	text, done := t.promote, t.promoted
	t.promote, t.promoted = "", nil
	t.mu.Unlock()
	if done == nil {
		return
	}
	defer done()
	if text == "" {
		return
	}
	k, err := t.kv.KV(ctx)
	if err != nil {
		return
	}
	if a, ok := t.learnGrant(k); !ok || a.Window <= 0 {
		return
	}
	p, err := t.createRoot(ctx, t.owner, text)
	if err != nil {
		slog.Debug("council: could not give the owner its root", "error", err)
		return
	}
	if !p.OwnedBy(t.owner) {
		// The session ended while the council was idle, and the engine made
		// the root unowned: nothing would ever release it (measured on b133:
		// three pinned orphans, half of pools_max, after a client closed its
		// sessions).
		slog.Info("council: the owner's root came back unowned; releasing it", "session", t.owner, "pool", p.ID, "warning", p.Warn)
		if err := t.kv.ReleasePool(ctx, p.ID); err != nil {
			unreleased("an unowned root", p.ID, err)
		}
		return
	}
	t.mu.Lock()
	t.kept = &councilRoot{id: p.ID, text: text, kv: t.kv, clientPool: t.clientPool}
	t.keepRootLocked(ctx)
	t.mu.Unlock()
	slog.Debug("council: conversation root kept for the owner", "session", t.owner, "pool", p.ID, "len", p.Len)
}

// leaveWorker takes a worker off its layer. Its session stays open: the
// member comes back on it, and an open session prefix-matches its own
// continuation and rebases onto its pool when one is sent again (opencoti
// #526; cell membership, not the pool, holds its cells).
func (t *councilTree) leaveWorker(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if l, ok := t.workers[id]; ok {
		l.users--
		delete(t.workers, id)
	}
}

// closeSession ends a worker's session, once its client has left.
func (t *councilTree) closeSession(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := t.kv.CloseSession(ctx, id); err != nil {
		slog.Debug("council: could not close a worker session", "session", id, "error", err)
	}
}

// begin runs before a turn. It learns the owner's standing booking, grows it
// back toward the ask when nobody is being refused, and reports the pressure
// the conversation is under, so the caller can compact.
func (t *councilTree) begin(ctx context.Context) (pressure float64) {
	// A root the idle council is still building for this owner is waited
	// for, before the pressure is read: built beside this turn's own, the two
	// filled the owner's window and the planner was refused (measured on b128).
	councilRoots.wait(ctx, t.owner)
	k, err := t.kv.KV(ctx)
	if err != nil {
		return 0
	}
	// Read before the booking check: the first turn has no booking yet, and on
	// a recurrent model it is the turn whose layers must be pruned.
	t.mu.Lock()
	t.recurrent = k.RS != nil && k.RS.CellsCap > 0
	t.refusing = k.Pressure.Active()
	t.mu.Unlock()
	a, ok := t.learnGrant(k)
	// The root kept from the last turn is this conversation's only while the
	// owner's allocation lives: closing it releases its pools, and the id can
	// then name another conversation's pool. So it is adopted only while live,
	// and only on the runner that made it.
	var root *councilRoot
	if r, had := councilRoots.take(t.owner); had && ok && !t.unowned && r.kv == t.kv {
		t.mu.Lock()
		t.kept = &r
		t.mu.Unlock()
		root = &r
	}
	// The last round trip's layers stand on that root, under the same rule.
	t.takeStash(ctx, root)
	if !ok {
		return 0
	}
	// An unowned tree's owner books per request; there is no window to grow.
	if !t.unowned && a.Window < t.window && !k.Pressure.Active() {
		r, err := t.kv.Resize(ctx, t.owner, t.window, false)
		if err == nil && r.Refusal != "" && r.LargestAdmissible > a.Window {
			r, err = t.kv.Resize(ctx, t.owner, r.LargestAdmissible, false)
		}
		if err == nil && r.Applied > a.Window {
			slog.Info("council: owner window grown back", "session", t.owner, "from", a.Window, "to", r.Applied)
			t.mu.Lock()
			t.grant = r.Applied
			t.mu.Unlock()
		}
	}
	return a.Pressure
}

// finish runs after a turn: the pools go, and if others are being refused the
// idle owner gives back what it is not using. The shrink is deferred when the
// engine can defer it, so it lands whenever the owner is next idle.
func (t *councilTree) finish(reserve int) {
	t.release()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if t.unowned {
		return
	}
	k, err := t.kv.KV(ctx)
	if err != nil || !k.Pressure.Active() {
		return
	}
	a, ok := k.Session(t.owner)
	if !ok {
		return
	}
	target := roundUp(max(t.floor, a.Used+reserve), 256)
	if target >= a.Window || a.Window-target < max(4096, a.Window/10) {
		return
	}
	r, err := t.kv.Resize(ctx, t.owner, target, true)
	if err == nil && (r.Applied > 0 || r.Queued) {
		slog.Info("council: owner window shrunk under pressure", "session", t.owner, "from", a.Window, "to", target, "queued", r.Queued)
	}
}

func roundUp(n, to int) int { return (n + to - 1) / to * to }

// councilWindow resolves the owner's ask from the model's council settings:
// the window defaults to the request's context, the floor to the window (the
// owner is never shrunk below it; see firstFloor for the first booking),
// compaction to 0.85.
func councilWindow(cc *xollama.CouncilContext, numCtx int) (window, floor int, compactAt float64) {
	window, floor, compactAt = numCtx, 0, defaultCompactAt
	if cc != nil {
		if cc.Window > 0 {
			window = cc.Window
		}
		floor = cc.Floor
		if cc.CompactAt > 0 {
			compactAt = cc.CompactAt
		}
	}
	if floor <= 0 || floor > window {
		floor = window
	}
	return window, floor, compactAt
}

// councilWholePool reports a stated num_ctx 0, the request's over the model's.
func councilWholePool(model, request map[string]any) bool {
	for _, o := range []map[string]any{request, model} {
		if v, ok := o["num_ctx"]; ok {
			switch n := v.(type) {
			case int:
				return n == 0
			case int64:
				return n == 0
			case float64:
				return n == 0
			default:
				return false
			}
		}
	}
	return false
}

// councilIdleCompactAt is the idle threshold for a council's context.
func councilIdleCompactAt(cc *xollama.CouncilContext, compactAt float64) float64 {
	idle := defaultIdleCompactAt
	if cc != nil && cc.IdleCompactAt > 0 {
		idle = cc.IdleCompactAt
	}
	return min(idle, compactAt)
}

// councilTreeFor returns the pool tree for this turn, or nil when the members
// run unpooled: PolyKV off for this council, a runner that is not opencoti or
// has no seats, or an engine without the features. `polykv on` makes the last
// three an error rather than a quiet fallback.
func (s *Server) councilTreeFor(ctx context.Context, m *Model, req api.ChatRequest, session string) (*councilTree, error) {
	cc := m.Xollama.Council
	mode := cc.PolyKV
	if mode == xollama.CouncilPolyKVOff || session == "" {
		return nil, nil
	}
	r, m2, opts, err := s.scheduleRunnerForModel(ctx, m, []model.Capability{model.CapabilityCompletion}, req.Options, req.KeepAlive, req.Shift)
	if err != nil {
		return nil, err
	}
	kv, ok := r.(llm.PolyKV)
	if !ok || !kv.PolyKV(ctx) {
		if mode == xollama.CouncilPolyKVOn {
			return nil, errors.New("council.polykv is on, but this load has no PolyKV: it needs the opencoti engine with pools and session affinity")
		}
		return nil, nil
	}
	window, floor, compactAt := councilWindow(cc.Context, opts.NumCtx)
	// num_ctx 0 asks for the whole pool: no window for the planner, and pools
	// no session owns, where the engine can hold them. An engine without them
	// keeps the owner, booking the context the load took -- the whole pool.
	canUnown := kv.Features(ctx)["pool_unowned_v1"]
	unowned := councilWholePool(m.Options, req.Options) && canUnown
	var clientPool *int
	if req.Placement != nil && req.Placement.PoolID != nil && *req.Placement.PoolID >= 0 {
		clientPool = req.Placement.PoolID
	}
	rendered := &renderedSegments{}
	return &councilTree{
		clientPool:    clientPool,
		unowned:       unowned,
		canUnown:      canUnown,
		numCtx:        opts.NumCtx,
		kv:            kv,
		render:        councilRenderer(m2, r, opts, req.Tools, rendered),
		rendered:      rendered,
		tokenize:      r.Tokenize,
		owner:         session,
		window:        window,
		floor:         floor,
		floorStated:   cc.Context != nil && cc.Context.Floor > 0 && cc.Context.Floor <= window,
		compactAt:     compactAt,
		idleCompactAt: councilIdleCompactAt(cc.Context, compactAt),
		layers:        map[string]*councilLayer{},
	}, nil
}

// councilRenderer renders messages exactly as ChatHandler renders a member's:
// the model's own MESSAGE turns first, thinking off, the turn's tools (every
// member carries them), on whichever path -- the engine's template or
// ollama's -- the model's chats take.
func councilRenderer(m *Model, r llm.LlamaServer, opts *api.Options, tools api.Tools, rendered *renderedSegments) func(context.Context, []api.Message) (string, error) {
	off := &api.ThinkValue{Value: false}
	return func(ctx context.Context, msgs []api.Message) (string, error) {
		all := filterThinkTags(append(slices.Clone(m.Messages), msgs...), m)
		if chatModeForModel(m) == chatExecutionModeNative {
			return r.ApplyChatTemplate(ctx, llm.ChatRequest{Messages: all, Tools: tools, Options: opts, Think: off})
		}
		p, _, segments, err := chatPrompt(ctx, m, promptTokenizer(r), opts, all, tools, off, false)
		if err == nil {
			rendered.keep(p, segments) // prompt-segments: the pools tokenize as the members do
		}
		return p, err
	}
}

// tokens counts what the members would send for msgs.
func (t *councilTree) tokens(ctx context.Context, msgs []api.Message) (int, error) {
	p, err := t.render(ctx, msgs)
	if err != nil {
		return 0, err
	}
	toks, err := t.tokenize(ctx, p)
	return len(toks), err
}

// place decides where a member call runs and names its session. The planner
// runs on the owner; every other member on the council's model is a worker on
// its own session, pooled when its layer could be built and otherwise booked
// at its own size. A role on another model is left alone: it shares nothing.
func (cm *councilMembers) place(ctx context.Context, r council.Request, req *api.ChatRequest) (*llm.Placement, string, func()) {
	t := cm.tree
	none := func() {}
	if p := cm.ownWindow(ctx, r); p != nil && r.Model == "" {
		t.roomFor(ctx, p.NumCtxMin)
		return p, "", none
	}
	if t == nil || r.Model != "" {
		return nil, "", none
	}
	if r.Role == council.Planner || r.Role == council.Front || r.Role == roleCompactWriter {
		req.SessionID = t.owner
		return t.ownerPlacement(ctx, r.Messages), "", none
	}
	if compactionUnpooled(r.Role) && !t.unowned {
		// A compaction call that shares nothing with the tree still belongs to
		// the conversation: it runs on the owner, inside the owner's window.
		// On a session of its own it is booked beside the owner, and once the
		// owner has grown to the whole pool it is never admitted (measured on
		// b133: a 4,608-cell text piece waited out admission beside a
		// 16,384-cell owner).
		req.SessionID = t.owner
		return t.ownerWindow(), "", none
	}
	req.SessionID = cm.memberSession(r)
	if !compactionUnpooled(r.Role) {
		if p := t.workerPlacement(ctx, r.Messages, req.SessionID); p != nil {
			return p, req.SessionID, none
		}
	}
	if !t.unowned {
		// No layer to attach to: the member runs on the owner, inside its
		// window, as a compaction call does -- booked on a session of its
		// own it waits out admission beside an owner that has grown to the
		// whole pool (measured on b137: a resumed researcher refused, "base
		// 0/16384 free"). One at a time, so the owner never has two requests
		// in flight; the owner is not closed after it.
		t.onOwner.Lock()
		req.SessionID = t.owner
		return t.ownerWindow(), "", t.onOwner.Unlock
	}
	// Unpooled: state a window sized to this member, never the engine's
	// default, which books the whole session_ctx_max per request.
	n, err := t.tokens(ctx, r.Messages)
	if err != nil {
		n = t.window / 2
	}
	size := min(roundUp(n+r.MaxTokens+512, 256), t.window)
	return &llm.Placement{NumCtx: size, NumCtxMin: size}, req.SessionID, none
}

// councilSlots is the least live slots a council needs on this engine: its
// widest local step -- the researchers, or the synthesizer beside the critics
// reviewing its checks -- counting only the members served by this engine. A
// role with a host runs elsewhere and a role on a cloud model takes no slot
// here (council_cloud.go counts those). At least one for a council, zero for a
// model that is not one. The launch raises it to the engine's parallel
// ceiling; see llm/engine_council_slots.go.
func councilSlots(m *Model) int {
	if m == nil || m.Xollama == nil || !m.Xollama.Council.On() {
		return 0
	}
	cfg := council.FromModel(m.Xollama.Council, 0)
	local := func(r council.Role) bool {
		return cfg.Hosts[r] == "" && (cfg.Models[r] == "" || !councilModelIsCloud(cfg.Models[r]))
	}
	width := 1
	if local(council.Researcher) {
		width = max(width, cfg.Researchers)
	}
	if local(council.Critic) {
		width = max(width, cfg.Critics+1)
	}
	return width
}

// councilPoolSeats is the engine pool seats a council's tree needs: the
// conversation and the synthesizer's layer once, the researchers' and the
// critics' layers once per round, and the older roots a kept conversation
// stands on (councilRootChain). Zero for a model that is not a council or
// whose council does not use PolyKV, so its launch is unchanged.
func councilPoolSeats(m *Model) int {
	if m == nil || m.Xollama == nil || !m.Xollama.Council.On() || m.Xollama.Council.PolyKV == xollama.CouncilPolyKVOff {
		return 0
	}
	return 2 + 2*min(max(m.Xollama.Council.MaxRounds, 1), xollama.MaxCouncilRounds) + councilRootChain
}
