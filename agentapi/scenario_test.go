//go:build agentapi

package agentapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/trogonengine/agents/agentapi"
	"github.com/trogonengine/core"
	"github.com/trogonengine/core/contracts/agent"
	"github.com/trogonengine/playtest"
)

const tokenW = "token-wwwwwwwwwwwwwwww"

type scenarioResult struct {
	Case   playtest.Case   `json:"case"`
	Fault  *playtest.Fault `json:"fault"`
	Passed bool            `json:"passed"`
}

// testSuite is a scenario game: a scenario is {"ticks": n, "mutation": m}.
// A negative tick count fails; the mutation is detected when it is "break".
func testSuite() playtest.Suite[map[string]any] {
	return playtest.Suite[map[string]any]{
		Parse: func(r io.Reader) (map[string]any, error) {
			var v map[string]any
			err := json.NewDecoder(r).Decode(&v)
			return v, err
		},
		Simulate: func(_ context.Context, v map[string]any, c *playtest.Case) error {
			n, _ := v["ticks"].(float64)
			c.Step, c.Tick = 1, uint64(max(n, 0))
			if n < 0 {
				return errors.New("negative ticks")
			}
			return nil
		},
		CheckFault: func(_ context.Context, v map[string]any) playtest.Fault {
			switch v["mutation"] {
			case "break":
				return playtest.Fault{Status: playtest.Detected, Hook: "break"}
			case nil:
				return playtest.Fault{Status: playtest.Skipped, Detail: "no mutation"}
			}
			return playtest.Fault{Status: playtest.Failed, Detail: "the route still passes"}
		},
	}
}

func scenarioHarness(t *testing.T) (*client, string) {
	t.Helper()
	dir := t.TempDir()
	suite := testSuite()
	run := func(ctx context.Context, name string, data []byte, fault bool) (playtest.Case, *playtest.Fault, error) {
		s := suite
		if !fault {
			s.CheckFault = nil
		}
		if strings.Contains(string(data), "host-error") {
			return playtest.Case{}, nil, errors.New("host refused")
		}
		return s.RunData(ctx, name, data)
	}
	tokens := append(testTokens(), agentapi.Token{AgentID: "w", Token: tokenW, Scopes: []agent.Scope{agent.ScopeRead, agent.ScopeFiles}})
	h := newHarness(t, agentapi.Config{Tokens: tokens, Scenarios: &agentapi.Scenarios{Dir: dir, Run: run}})
	return h.session("w", tokenW), dir
}

func TestTestRun(t *testing.T) {
	c, dir := scenarioHarness(t)
	for name, body := range map[string]string{"ok": `{"ticks":5,"mutation":"break"}`, "bad": `{"ticks":-1}`} {
		if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("ok.json", filepath.Join(dir, "link.json")); err != nil {
		t.Fatal(err)
	}

	var out struct{ Results []scenarioResult }
	c.ok(agent.MethodTestRun, map[string]any{"names": []string{"ok", "bad", "missing", "link"}, "check_fault": true}, &out)
	if len(out.Results) != 4 {
		t.Fatalf("results %+v", out.Results)
	}
	ok, bad, missing, link := out.Results[0], out.Results[1], out.Results[2], out.Results[3]
	if !ok.Passed || ok.Case.Tick != 5 || ok.Case.ScenarioHash == "" || ok.Fault == nil || ok.Fault.Status != playtest.Detected {
		t.Errorf("ok %+v", ok)
	}
	if bad.Passed || bad.Case.Failure != "negative ticks" || bad.Fault == nil || bad.Fault.Status != playtest.Skipped {
		t.Errorf("bad %+v", bad)
	}
	if missing.Passed || missing.Case.Failure == "" || link.Passed || link.Case.Failure == "" {
		t.Errorf("missing %+v link %+v", missing, link)
	}

	// The same scenario inline gives the same case as the saved file.
	out.Results = nil
	c.ok(agent.MethodTestRun, map[string]any{"scenario": json.RawMessage(`{"ticks":5,"mutation":"break"}`), "name": "ok"}, &out)
	if len(out.Results) != 1 || out.Results[0].Case != ok.Case || out.Results[0].Fault != nil || !out.Results[0].Passed {
		t.Errorf("inline %+v, saved %+v", out.Results, ok)
	}
	out.Results = nil
	c.ok(agent.MethodTestRun, map[string]any{"scenario": json.RawMessage(`{"ticks":2}`)}, &out)
	if len(out.Results) != 1 || out.Results[0].Case.Name != "inline" {
		t.Errorf("unnamed inline %+v", out.Results)
	}

	c.fail(agent.MethodTestRun, map[string]any{}, core.CodeInvalid)
	c.fail(agent.MethodTestRun, map[string]any{"names": []string{"ok"}, "scenario": json.RawMessage(`{}`)}, core.CodeInvalid)
	c.fail(agent.MethodTestRun, map[string]any{"names": []string{"../ok"}}, core.CodeInvalid)
	c.fail(agent.MethodTestRun, map[string]any{"names": make([]string, 65)}, core.CodeQuota)
	c.fail(agent.MethodTestRun, map[string]any{"scenario": json.RawMessage(`"host-error"`)}, core.CodeInvalid)
	c.fail(agent.MethodTestRun, map[string]any{"bogus": 1}, core.CodeInvalid)
}

func TestTestSave(t *testing.T) {
	c, dir := scenarioHarness(t)
	good := json.RawMessage(`{"ticks":7,"mutation":"break"}`)
	var saved struct {
		Saved  string
		Result scenarioResult
	}
	c.ok(agent.MethodTestSave, map[string]any{"name": "new", "scenario": good}, &saved)
	b, err := os.ReadFile(filepath.Join(dir, "new.json"))
	if err != nil || string(b) != string(good) || saved.Saved != "new.json" || !saved.Result.Passed {
		t.Fatalf("saved %q %v, %+v", b, err, saved)
	}
	// Run by name, the saved file reports the hash the save reported.
	var out struct{ Results []scenarioResult }
	c.ok(agent.MethodTestRun, map[string]any{"names": []string{"new"}}, &out)
	if out.Results[0].Case.ScenarioHash != saved.Result.Case.ScenarioHash {
		t.Errorf("hash %s, saved %s", out.Results[0].Case.ScenarioHash, saved.Result.Case.ScenarioHash)
	}

	c.fail(agent.MethodTestSave, map[string]any{"name": "new", "scenario": good}, core.CodeConflict)
	c.ok(agent.MethodTestSave, map[string]any{"name": "new", "scenario": json.RawMessage(`{"ticks":8,"mutation":"break"}`), "replace": true}, nil)

	for _, tc := range []struct {
		scenario string
		want     string
	}{
		{`{"ticks":-1,"mutation":"break"}`, "fails at step 1"},
		{`{"ticks":3}`, "skipped"},
		{`{"ticks":3,"mutation":"weak"}`, "failed: the route still passes"},
	} {
		e := c.fail(agent.MethodTestSave, map[string]any{"name": "weak", "scenario": json.RawMessage(tc.scenario)}, core.CodeInvalid)
		if !strings.Contains(e.Message, tc.want) {
			t.Errorf("%s: %q, want %q", tc.scenario, e.Message, tc.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "weak.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused scenario was written: %v", err)
	}
	c.fail(agent.MethodTestSave, map[string]any{"name": "x/y", "scenario": good}, core.CodeInvalid)
	c.fail(agent.MethodTestSave, map[string]any{"name": "x"}, core.CodeInvalid)
	c.fail(agent.MethodTestSave, map[string]any{"name": "x", "scenario": json.RawMessage(`"host-error"`)}, core.CodeInvalid)
	c.fail(agent.MethodTestSave, map[string]any{"name": 1}, core.CodeInvalid)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("temporary file left: %s", e.Name())
		}
	}

	// A file in the way of the temporary name fails the save cleanly.
	if err := os.WriteFile(filepath.Join(dir, ".blocked.json.tmp"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	c.fail(agent.MethodTestSave, map[string]any{"name": "blocked", "scenario": good}, core.CodeInternal)
	// The corpus directory gone: the save cannot open it.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	c.fail(agent.MethodTestSave, map[string]any{"name": "gone", "scenario": good}, core.CodeInternal)
}

func TestTestScenarioAccess(t *testing.T) {
	h := newHarness(t, agentapi.Config{})
	a := h.session("a", tokenA)
	a.fail(agent.MethodTestRun, map[string]any{"scenario": json.RawMessage(`{}`)}, core.CodeNotFound)
	// test.save needs the files scope.
	a.fail(agent.MethodTestSave, map[string]any{"name": "x", "scenario": json.RawMessage(`{}`)}, core.CodeDenied)

	tokens := append(testTokens(), agentapi.Token{AgentID: "w", Token: tokenW, Scopes: []agent.Scope{agent.ScopeRead, agent.ScopeFiles}})
	h = newHarness(t, agentapi.Config{Tokens: tokens})
	h.session("w", tokenW).fail(agent.MethodTestSave, map[string]any{"name": "x", "scenario": json.RawMessage(`{}`)}, core.CodeNotFound)
}
