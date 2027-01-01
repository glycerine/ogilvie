// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

//go:build race

package explore

import (
	"internal/runtime/branch"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// Observe that the writer has run without acquiring its clock. The mutex
// orders its write only in suffixes that choose to acquire it.
func TestPromotedRaceHistory(t *testing.T) {
	if !branch.ForkRaceConfigured || !branch.RaceFork {
		t.Skip("requires a race-only binary and GORACE=" + ForkRaceOptions)
	}
	cooperative(t, 2)
	t.Setenv("PONT_CHECKPOINT_KIB", "65536")
	var x int
	var mu sync.Mutex
	ready := make(chan bool, 1)
	go func() {
		mu.Lock()
		x = 1
		mu.Unlock()
		ready <- true
	}()
	for len(ready) == 0 {
		runtime.Gosched()
	}
	c, err := Freeze(func() {
		Buggify("prefix")
		Boundary()
		if !Buggify("omit lock") {
			mu.Lock()
			defer mu.Unlock()
		}
		x = 2
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s := &quantumSearch{stats: quantumStats{Quantum: c.quantum}}
	g := stages{budgetKiB: 65536, stats: &costStats{}}
	defer g.release(c)
	clean := campaignTrial{overrides: []Override{{Index: 0, Kind: Fault, Pick: 1}}}
	r, err := c.RunChoices(nil, clean.overrides)
	if err != nil || r.Failed() {
		t.Fatal(r, err)
	}
	if err := g.admit(c, newStage(s, clean, r, c.box, prices(r, c.box)[0], true, 0)); err != nil {
		t.Fatal(err)
	}
	racy := campaignTrial{overrides: []Override{clean.overrides[0], {Index: 1, Kind: Fault, Pick: 1}}}
	for _, trials := range [][]campaignTrial{{racy, clean}, {clean, racy}} {
		round := []reservation{{search: s, trial: trials[0]}, {search: s, trial: trials[1]}}
		if err := g.dispatchRound(c, round); err != nil {
			t.Fatal(err)
		}
		var finding Result
		for _, item := range round {
			r, err := c.slot(item.slot).result(nil, item.trial.overrides, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(item.trial.overrides) == 1 {
				if r.Failed() || r.Race != nil {
					t.Fatalf("synchronized sibling: %v", r)
				}
				continue
			}
			if r.Status.ExitStatus() != 66 || r.Race == nil || !strings.Contains(r.Race.Report, "created at:") ||
				!strings.Contains(r.Race.Sites[0], "TestPromotedRaceHistory") || !strings.Contains(r.Race.Sites[1], "TestPromotedRaceHistory") {
				t.Fatalf("missing pre-fork and suffix access stacks: status=%v race=%+v", r.Status, r.Race)
			}
			finding = r
		}
		if err := c.Replay(finding); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if g.stats.Resumes != 4 || runtime.RaceErrors() != 0 || x != 1 {
		t.Fatalf("resumes=%d controller races=%d value=%d", g.stats.Resumes, runtime.RaceErrors(), x)
	}
}
