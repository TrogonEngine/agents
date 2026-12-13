//go:build agentapi

package agentapi

import (
	"testing"
	"time"

	"github.com/trogonengine/core"
)

// TestForkQuotaBeforeAllocating: a fork whose copy would pass the 512 MiB
// workspace quota is refused from its size estimate alone, before any
// world is created or copied.
func TestForkQuotaBeforeAllocating(t *testing.T) {
	if err := (&Plugin{}).forkQuota(100<<20, 400<<20); err != nil {
		t.Errorf("a 500 MiB total was refused: %v", err)
	}
	err := (&Plugin{}).forkQuota(200<<20, 400<<20)
	if core.CodeOf(err) != core.CodeQuota {
		t.Fatalf("a 600 MiB total: %v", err)
	}
}

// TestDeficitRoundRobin drives the scheduler directly: a session whose
// calls cost 3 ms and one whose calls cost 0.5 ms, both always waiting.
// No frame admits more than 4 ms unless it ran a single call, and each
// session gets about half of the agent time.
func TestDeficitRoundRobin(t *testing.T) {
	p := &Plugin{}
	cost := map[uint32]time.Duration{1: 3 * time.Millisecond, 2: 500 * time.Microsecond}
	used := map[uint32]time.Duration{}
	queue := []uint32{1, 2}
	for range 1000 {
		p.newFrame()
		var spent time.Duration
		calls := 0
		var next []uint32
		// Each session keeps one call queued, FIFO, as connections do; a
		// call that ran queues the session's next one behind the others.
		for len(queue) > 0 {
			sid := queue[0]
			queue = queue[1:]
			if !p.admit(sid) {
				next = append(next, sid)
				continue
			}
			p.charge(sid, cost[sid])
			used[sid] += cost[sid]
			spent += cost[sid]
			calls++
			if spent < 8*time.Millisecond { // one more call of this session this frame at most
				queue = append(queue, sid)
			} else {
				next = append(next, sid)
			}
		}
		if calls > 1 && spent > agentBudget {
			t.Fatalf("a frame admitted %v in %d calls", spent, calls)
		}
		queue = next
	}
	ratio := float64(used[1]) / float64(used[2])
	if ratio < 0.6 || ratio > 1.7 {
		t.Errorf("agent time %v vs %v: unfair", used[1], used[2])
	}
}
