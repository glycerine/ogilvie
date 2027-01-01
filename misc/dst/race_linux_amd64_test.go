// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/explore"
	"time"

	"github.com/glycerine/pont/dst/bugs"
)

func TestForkedRaceCampaign(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("race detector requires a C toolchain")
	}
	dir := t.TempDir()
	binary := filepath.Join(dir, "race.test")
	cmd := exec.Command("go", "test", "-race", "-c", "-tags=pontfixture", "-o", binary, "./test_vectors/race")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build race workload: %v\n%s", err, out)
	}
	db, err := bugs.Open(filepath.Join(dir, "bugs"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	opts := campaignOptions{workers: 2, report: filepath.Join(dir, "report")}
	if err := opts.runWorkload(db, "campaign", binary, "", "", 42, 8, time.Minute); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(opts.report)
	if err != nil {
		t.Fatal(err)
	}
	var results []testResult
	if err := json.Unmarshal(data, &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Test != "TestConflicting" || len(results[0].IDs) == 0 ||
		results[1].Test != "TestOrdered" || len(results[1].IDs) != 0 {
		t.Fatalf("unexpected findings: %s", data)
	}
	id := results[0].IDs[0]
	var out bytes.Buffer
	if err := findingQuery(&out, db, []string{"list"}, false); err != nil || strings.Count(out.String(), "data race:") != 1 {
		t.Fatalf("clustered list: %v\n%s", err, &out)
	}
	out.Reset()
	if err := findingQuery(&out, db, []string{"inspect", id}, false); err != nil {
		t.Fatal(err)
	}
	var rec struct{ Race *explore.RaceReport }
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil || rec.Race == nil ||
		!strings.Contains(rec.Race.Sites[0], "TestConflicting") || !strings.Contains(rec.Race.Sites[1], "TestConflicting") ||
		!strings.Contains(rec.Race.Report, "created at:") {
		t.Fatalf("inspect: %v\n%s", err, &out)
	}
	for _, op := range []string{"replay", "reduce"} {
		if err := (campaignOptions{}).runWorkload(db, op, binary, "", id, 42, 8, time.Minute); err != nil {
			t.Fatalf("%s: %v", op, err)
		}
	}
}
