//go:build agentapi

package agentapi_test

import (
	"os"
	"strings"
	"testing"
	"uuid"

	"github.com/trogonengine/agents/agentapi"
	"github.com/trogonengine/core/contracts/agent"
	store "github.com/trogonengine/core/world"
)

// Field writes sent straight to an open document are steps of its
// history: unsaved until saved, taken back by history.undo, and left alone
// by the human's Ctrl+Z.
func TestBatchOnOpenDocument(t *testing.T) {
	tokens := []agentapi.Token{{AgentID: "a", Token: tokenA, Scopes: append(allScopes(), agent.ScopeFiles)}}
	h := newHarness(t, agentapi.Config{Tokens: tokens}, store.New())
	d := openDoc(t, h)
	c := h.session("a", tokenA)
	const doc = "edit:room.scene"

	var set agent.BatchResult
	c.ok(agent.MethodCmdBatch, agent.BatchParams{World: doc, Commands: []agent.BatchCommand{setDoor(1.25)}}, &set)
	if set.Undo == 0 {
		t.Errorf("cmd.batch: %+v", set)
	}
	c.ok(agent.MethodDocSave, agent.DocSaveParams{World: doc}, nil)
	var path string
	onApp(t, h, func() { path = d.Source().Path })
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(strings.Join(strings.Fields(string(b)), ""), "[1.25,0,0]") {
		t.Errorf("doc.save left the batch out (%v):\n%s", err, b)
	}

	var moved agent.SelectionTransformResult
	c.ok(agent.MethodSelectionTransform, agent.SelectionTransformParams{World: doc, Entities: []uuid.UUID{uuid.MustParse(wsDoor)},
		Translate: [3]float32{2, 0, 0}, IdempotencyKey: "k"}, &moved)
	if moved.Undo <= set.Undo || doorX(t, h, d) != 3.25 {
		t.Fatalf("transform: %+v, door at %v", moved, doorX(t, h, d))
	}
	onApp(t, h, func() {
		if !d.Dirty() {
			t.Error("the document does not know it changed")
		}
		if err := d.UndoOwn(); err == nil {
			t.Error("the human's undo found something to take back")
		}
	})
	if x := doorX(t, h, d); x != 3.25 {
		t.Errorf("the human's undo moved the agent's door to %v", x)
	}
	var hist agent.HistoryResult
	c.ok(agent.MethodHistoryUndo, agent.HistoryUndoParams{World: doc, Revision: moved.Undo}, &hist)
	if hist.Reverted != 1 || doorX(t, h, d) != 1.25 {
		t.Fatalf("history.undo: %+v, door at %v", hist, doorX(t, h, d))
	}
}
