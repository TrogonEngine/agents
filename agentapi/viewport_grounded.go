//go:build agentapi

package agentapi

import (
	"github.com/trogonengine/core"
	"github.com/trogonengine/core/contracts/agent"
	"github.com/trogonengine/core/contracts/gfx"
	"uuid"
)

// groundBoxes fills the boxes' visible bounds, pixel counts, centroids
// and prefab roots from a capture's ID buffer (blueprint §15.9: ID boxes
// for occluded, transparent and prefab-child entities).
func (p *Plugin) groundBoxes(w *core.World, boxes []agent.ScreenBox, ids *gfx.IDBuffer) {
	visibleBounds(boxes, ids)
	byID := make(map[uuid.UUID]int, len(boxes))
	for i := range boxes {
		byID[boxes[i].Entity] = i
	}
	type sum struct {
		n    int
		x, y float64
	}
	sums := make([]sum, len(boxes))
	for y := range ids.Height {
		for x := range ids.Width {
			i, ok := byID[ids.At(x, y)]
			if !ok {
				continue
			}
			s := &sums[i]
			s.n++
			s.x += float64(x) + .5
			s.y += float64(y) + .5
		}
	}
	for i, s := range sums {
		b := &boxes[i]
		if s.n > 0 {
			b.VisiblePixels = s.n
			b.VisibleCentroid = &[2]float32{float32(s.x / float64(s.n)), float32(s.y / float64(s.n))}
		}
		if p.cfg.PrefabRoot != nil {
			if root, ok := p.cfg.PrefabRoot(w, b.Entity); ok {
				b.PrefabRoot = &root
			}
		}
	}
}
