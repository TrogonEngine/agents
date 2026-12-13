//go:build agentapi

package agentapi

// Fair scheduling and workspace limits (blueprint §10, "Fair scheduling
// and quotas"; M5.9).
//
// Agent work reaches the App through app.Do, whose safe point runs before
// the frame's systems, so human input is served by the same frame however
// busy the agents are. On top of that, agent thunks share a budget of
// agentBudget a frame by deficit round-robin per session: a thunk is
// admitted while the frame's agent time plus the session's estimated cost
// stays within the budget, and a session that used more than its share
// waits while another session with credit is waiting. A thunk that is not
// admitted goes back to the queue for the next frame. The first thunk of a
// frame always runs, so a lone call larger than the budget still
// progresses; the per-batch limits keep such calls small.
//
// Workspaces idle for workspaceTTL are discarded, and the next call
// naming one is told it expired. A fork is checked against the memory
// quota before anything is allocated (forkQuota).

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/trogonengine/core"
)

const (
	// agentBudget is the agent work a frame admits (proposal).
	agentBudget = 4 * time.Millisecond
	// workspaceTTL discards a workspace no call has named for this long
	// (proposal).
	workspaceTTL = 2 * time.Hour
)

// defaultWorkspaceQuota is a session's workspace memory quota (proposal).
const defaultWorkspaceQuota int64 = 512 << 20

// scheduler is the per-frame deficit round-robin. Its fields are used on
// the App goroutine only, except where noted.
type scheduler struct {
	frame   uint64 // frames seen, counted by the frame marker
	spent   time.Duration
	jobs    int
	deficit map[uint32]time.Duration
	est     map[uint32]time.Duration
	waiting map[uint32]bool // sessions deferred this frame
	last    map[uint32]bool // sessions deferred in the previous frame

	mu     sync.Mutex // guards marker and the stats
	marker bool       // a frame marker is posted
	stats  FrameStats
}

// FrameStats summarise the agent work admitted per frame, for the bench
// and tests.
type FrameStats struct {
	Frames   int           // frames that ran agent work
	Max      time.Duration // the most agent work in one frame
	MaxMulti time.Duration // the most in a frame that ran two or more thunks
	Deferred int           // thunks sent to a later frame
}

// SchedulerStats returns the agent work admitted per frame so far.
func (p *Plugin) SchedulerStats() FrameStats {
	p.sched.mu.Lock()
	defer p.sched.mu.Unlock()
	return p.sched.stats
}

// sessionKey carries the calling session's id in a call's context.
type sessionKey struct{}

func sessionOfCtx(ctx context.Context) uint32 {
	id, _ := ctx.Value(sessionKey{}).(uint32)
	return id
}

// runScheduled runs fn at the safe point once the scheduler admits it.
func (p *Plugin) runScheduled(ctx context.Context, fn func() error) error {
	sid := sessionOfCtx(ctx)
	for {
		deferred := false
		err := p.app.Do(ctx, func() error {
			p.schema.Store(fmt.Sprintf("%016x", p.app.Schemas().Hash()))
			// The marker that starts the next frame's budget, posted from
			// the safe point so it runs first in the next one.
			p.ensureMarker()
			if !p.admit(sid) {
				deferred = true
				return nil
			}
			start := time.Now()
			defer func() { p.charge(sid, time.Since(start)) }()
			if err := p.commitCheck(ctx); err != nil {
				return err
			}
			return fn()
		})
		if !deferred {
			return err
		}
	}
}

// ensureMarker posts the frame marker unless one is waiting. The marker
// runs first in the next safe point (anything posted after the current
// drain started runs after it) and starts the scheduler's new frame.
func (p *Plugin) ensureMarker() {
	sc := &p.sched
	sc.mu.Lock()
	if sc.marker {
		sc.mu.Unlock()
		return
	}
	sc.marker = true
	sc.mu.Unlock()
	if err := p.app.Post(p.frameMarker); err != nil {
		sc.mu.Lock()
		sc.marker = false
		sc.mu.Unlock()
	}
}

// frameMarker starts a frame: the budget is renewed and every session
// that waited gets its share of credit.
func (p *Plugin) frameMarker() {
	sc := &p.sched
	sc.mu.Lock()
	sc.marker = false
	sc.mu.Unlock()
	p.newFrame()
}

func (p *Plugin) newFrame() {
	sc := &p.sched
	if sc.jobs > 0 {
		sc.mu.Lock()
		sc.stats.Frames++
		sc.stats.Max = max(sc.stats.Max, sc.spent)
		if sc.jobs > 1 {
			sc.stats.MaxMulti = max(sc.stats.MaxMulti, sc.spent)
		}
		sc.mu.Unlock()
	}
	sc.frame++
	sc.spent, sc.jobs = 0, 0
	sc.last, sc.waiting = sc.waiting, map[uint32]bool{}
	if n := len(sc.last); n > 0 {
		share := agentBudget / time.Duration(n)
		for id := range sc.last {
			sc.deficit[id] = min(sc.deficit[id]+share, agentBudget)
		}
	}
	if sc.deficit == nil {
		sc.deficit, sc.est = map[uint32]time.Duration{}, map[uint32]time.Duration{}
	}
}

// admit decides whether a session's thunk runs in this frame.
func (p *Plugin) admit(sid uint32) bool {
	sc := &p.sched
	if sc.deficit == nil {
		p.newFrame()
	}
	// The first thunk of a frame runs; later ones while they fit.
	ok := sc.jobs == 0 || sc.spent+sc.est[sid] <= agentBudget
	if ok && sc.deficit[sid] < 0 {
		// Over its share: it waits while a session with credit waits.
		for id := range sc.last {
			if id != sid && sc.deficit[id] > 0 {
				ok = false
				break
			}
		}
	}
	if !ok {
		sc.waiting[sid] = true
		sc.mu.Lock()
		sc.stats.Deferred++
		sc.mu.Unlock()
	}
	return ok
}

// charge records a thunk's cost against its session.
func (p *Plugin) charge(sid uint32, d time.Duration) {
	sc := &p.sched
	sc.spent += d
	sc.jobs++
	sc.deficit[sid] = max(sc.deficit[sid]-d, -agentBudget)
	// The estimate is a decaying peak, not a mean: after a slow call the
	// session's next calls are admitted only where a call as slow fits,
	// and the estimate falls back by an eighth per call.
	sc.est[sid] = max(d, sc.est[sid]-sc.est[sid]/8)
}

// workspaceState is the workspaces' idle tracking, guarded by Plugin.mu.
type workspaceState struct {
	used    map[string]time.Time // workspace -> last call naming it
	expired map[string]uint32    // discarded idle workspace -> its session
}

// touchWorld notes a call naming world, for the idle TTL, and reports a
// workspace of s that expired.
func (p *Plugin) touchWorld(s *session, world string) error {
	if world == "" {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if owner, gone := p.wsState.expired[world]; gone && owner == s.id {
		delete(p.wsState.expired, world)
		return errorf(core.CodeNotFound, "workspace %s was discarded after %v idle; create it again", world, workspaceTTL)
	}
	if slices.Contains(s.workspaces, world) {
		if p.wsState.used == nil {
			p.wsState.used = map[string]time.Time{}
		}
		p.wsState.used[world] = p.now()
	}
	return nil
}

// expireWorkspaces discards the workspaces idle for workspaceTTL.
func (p *Plugin) expireWorkspaces() {
	now := p.now()
	var gone []string
	p.mu.Lock()
	for _, s := range p.sessions {
		for _, w := range s.workspaces {
			if p.wsState.used == nil {
				p.wsState.used = map[string]time.Time{}
			}
			used, ok := p.wsState.used[w]
			if !ok {
				p.wsState.used[w] = now // first seen: start its clock
				continue
			}
			if now.Sub(used) >= workspaceTTL {
				gone = append(gone, w)
				if p.wsState.expired == nil {
					p.wsState.expired = map[string]uint32{}
				}
				p.wsState.expired[w] = s.id
				delete(p.wsState.used, w)
				s.workspaces = slices.DeleteFunc(s.workspaces, func(x string) bool { return x == w })
			}
		}
	}
	p.mu.Unlock()
	if len(gone) == 0 || p.app == nil {
		return
	}
	for _, w := range gone {
		p.log.Info("agentapi: discarded an idle workspace", "world", w, "idle", workspaceTTL)
	}
	_ = p.app.Post(func() {
		for _, name := range gone {
			if w, ok := p.app.World(name); ok {
				_ = p.app.DestroyWorld(w)
			}
		}
	})
}

// forkQuota refuses, before anything is allocated, a fork whose copy
// would take s past its workspace memory quota. size is the estimated
// bytes of the copy (the source world's serialized size); held is what
// s's workspaces hold now.
func (p *Plugin) forkQuota(size, held int64) error {
	quota := p.wsQuota
	if quota == 0 {
		quota = defaultWorkspaceQuota
	}
	if size+held > quota {
		return errorf(core.CodeQuota, "the fork would hold %d MiB; the workspace quota is %d MiB (%d MiB in use): discard a workspace or fork a smaller scene",
			(size+held)>>20, quota>>20, held>>20)
	}
	return nil
}
