// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

//go:build amd64 || arm64

package explore

import (
	"strings"
	"syscall"
	"testing"
)

func TestRaceReportIdentity(t *testing.T) {
	const read = "Read at 0xaaa by goroutine 8:\n  example.load()\n      example.go:11 +0xa\n"
	const write = "Write at 0xaaa by goroutine 9:\n  example.save()\n      example.go:17 +0xb\n"
	report := func(a, b string) string {
		return "==================\nWARNING: DATA RACE\n" + a + "\nPrevious " + strings.ToLower(b[:1]) + b[1:] + "\n==================\n"
	}
	original := report(read, write)
	first, err := parseRaceReport(original)
	if err != nil || first.Report != original {
		t.Fatal(first, err)
	}
	reversed := strings.NewReplacer("0xaaa", "0xfff", "goroutine 9", "goroutine 23", "+0xa", "+0x18").Replace(report(write, read))
	second, err := parseRaceReport(reversed)
	if err != nil {
		t.Fatal(err)
	}
	want, got := Result{Race: first, Status: 66 << 8}, Result{Race: second, Status: 66 << 8}
	if err := compareReport(want, got); err != nil {
		t.Fatal(err)
	}
	second.Sites[0] += " different line"
	if err := compareReport(want, got); err == nil {
		t.Fatal("replay accepted different access sites")
	}
	fd, err := newMemfd()
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.Close(fd)
	got.Race, err = readRaceReport(fd)
	if err != nil || got.Race != nil || compareReport(want, got) == nil {
		t.Fatal("ordinary exit(66) identified as a race", got.Race, err)
	}
	if _, err := parseRaceReport(original[:len(original)-8]); err == nil {
		t.Fatal("accepted incomplete report")
	}
}
