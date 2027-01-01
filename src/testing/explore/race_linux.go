// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

//go:build amd64 || arm64

package explore

import (
	"errors"
	"fmt"
	"internal/runtime/branch"
	"strings"
	"syscall"
)

// ForkRaceOptions stops a trial at its first race, before the worker can
// promote that state or run exit handlers. dst sets it before process startup.
const ForkRaceOptions = branch.ForkRaceOptions

// RaceReport preserves the detector's complete report (including both access
// and goroutine creation stacks). Sites identify the two accesses across runs.
type RaceReport struct {
	Sites  [2]string
	Report string
}

func (r *RaceReport) signature() string {
	a, b := r.Sites[0], r.Sites[1]
	if b < a {
		a, b = b, a
	}
	return "data race: " + a + " / " + b
}

func (c *Checkpoint) closeRaceFiles(count int) {
	for i := range count {
		syscall.Close(c.slot(i).raceFD)
	}
}

// The controller reads after wait4. Keep the file until its slot is reused so
// reading a result twice is harmless. No report means an ordinary exit(66).
func readRaceReport(fd int) (*RaceReport, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return nil, err
	}
	if st.Size == 0 {
		return nil, nil
	}
	if st.Size > archiveLimit/2 {
		return nil, fmt.Errorf("explore: race report exceeds archive budget (%d bytes)", st.Size)
	}
	data := make([]byte, int(st.Size))
	for pos := 0; pos < len(data); {
		n, err := syscall.Pread(fd, data[pos:], int64(pos))
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, errors.New("explore: short race report")
		}
		pos += n
	}
	return parseRaceReport(string(data))
}

func parseRaceReport(report string) (*RaceReport, error) {
	r := &RaceReport{Report: report}
	lines := strings.Split(report, "\n")
	count := 0
	for i, line := range lines {
		header := strings.ToLower(strings.TrimPrefix(line, "Previous "))
		kind, _, ok := strings.Cut(header, " at 0x")
		if !ok || (kind != "read" && kind != "write" && kind != "atomic read" && kind != "atomic write") {
			continue
		}
		if count >= len(r.Sites) || i+2 >= len(lines) {
			break
		}
		fn := strings.TrimSpace(lines[i+1])
		loc, _, _ := strings.Cut(strings.TrimSpace(lines[i+2]), " +0x")
		if fn == "" || loc == "" {
			break
		}
		r.Sites[count] = kind + " " + fn + " " + loc
		count++
	}
	if count != 2 || !strings.Contains(report, "WARNING: DATA RACE\n") || !strings.HasSuffix(strings.TrimSpace(report), "==================") {
		return nil, fmt.Errorf("explore: unrecognized sanitizer report: %s", report)
	}
	return r, nil
}
