//go:build agentapi

package main

import (
	"context"
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/trogonengine/agents/agentapi"
	"github.com/trogonengine/core"
	"github.com/trogonengine/core/contracts/agent"
	"github.com/trogonengine/playtest"
	"github.com/trogonengine/render/null"
)

// waitFarm is the test engine's farm: every run lasts until it is stopped,
// except on seed 1.
func waitFarm() *agentapi.Farm {
	return &agentapi.Farm{Run: func(ctx context.Context, _ string, _ []byte, seeds []uint64, _ int) (playtest.FarmReport, error) {
		if seeds[0] != 1 {
			<-ctx.Done()
			return playtest.FarmReport{}, ctx.Err()
		}
		return playtest.FarmReport{Workers: 1, Results: []playtest.SeedResult{{Seed: 1}}}, nil
	}}
}

// TestBridgeQueriesJobsReloads: the query, performance, job and reload
// methods are ops of the bridge's tools, and their answers and error codes
// come through.
func TestBridgeQueriesJobsReloads(t *testing.T) {
	if runtime.GOOS == "js" || runtime.GOOS == "wasip1" {
		t.Skip("no processes or sockets")
	}
	c := startBridge(t, startEngine(t, null.NewPlugin(null.Config{})))
	c.send("initialize", map[string]any{"protocolVersion": "2024-11-05"}, false)
	var list struct {
		Tools []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(c.send("tools/list", nil, false), &list); err != nil {
		t.Fatal(err)
	}
	for tool, ops := range map[string][]string{"entity": {"get", "find"}, "perf": {"stats", "hitch"}, "job": {"status", "cancel"}, "scene": {"reload"}, "assets": {"reload"}} {
		i := slices.IndexFunc(list.Tools, func(tl struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}) bool {
			return tl.Name == tool
		})
		if i < 0 {
			t.Errorf("no tool %s", tool)
			continue
		}
		for _, op := range ops {
			if !strings.Contains(list.Tools[i].Description, op+": ") {
				t.Errorf("tool %s lacks op %s: %s", tool, op, list.Tools[i].Description)
			}
		}
	}

	c.ok("world", "create", map[string]any{"world": "edit:room1"}, nil)
	c.ok("cmd", "batch", map[string]any{"world": "edit:room1", "commands": roomCommands()}, nil)
	var found agent.EntityFindResult
	c.ok("entity", "find", map[string]any{"world": "edit:room1", "name": "WALL NORTH", "with": []string{"room.shape"},
		"bounds": map[string]any{"min": []int{-1, 0, -4}, "max": []int{1, 1, -2}}}, &found)
	if len(found.Entities) != 1 || found.Entities[0].ID.String() != uid(2) {
		t.Errorf("find: %+v", found.Entities)
	}
	var got agent.EntityGetResult
	c.ok("entity", "get", map[string]any{"world": "edit:room1", "entity": uid(2)}, &got)
	if len(got.Entity.Values) != 2 {
		t.Errorf("get: %+v", got.Entity)
	}

	farm := func(seed int) (res agent.JobResult) {
		c.ok("sim", "farm", map[string]any{"scenario": map[string]any{}, "seeds": []int{seed}, "job": true}, &res)
		return res
	}
	done := farm(1)
	for i := 0; done.Job.State == agent.JobRunning && i < 2000; i++ {
		time.Sleep(time.Millisecond)
		c.ok("job", "status", map[string]any{"job": done.Job.ID}, &done)
	}
	if done.Job.State != agent.JobDone || !strings.Contains(string(done.Result), `"seed":1`) {
		t.Errorf("job: %+v %s", done.Job, done.Result)
	}
	var stopped agent.JobResult
	c.ok("job", "cancel", map[string]any{"job": farm(2).Job.ID}, &stopped)
	if stopped.Job.State != agent.JobCancelled {
		t.Errorf("cancel: %+v", stopped.Job)
	}
	c.fail("job", "status", map[string]any{"job": "job-99"}, core.CodeNotFound)

	// The engine has no diagnostics plugin, and the token no files scope.
	c.fail("perf", "stats", nil, core.CodeNotFound)
	c.fail("perf", "hitch", nil, core.CodeNotFound)
	c.fail("scene", "reload", map[string]any{"world": "edit:room1"}, core.CodeDenied)
	c.fail("assets", "reload", nil, core.CodeDenied)
}
