// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

//go:build pontfixture && race

package racefixture

import (
	"sync"
	"testing"
)

func TestConflicting(t *testing.T) {
	var x int
	var wg sync.WaitGroup
	wg.Go(func() { x = 1 })
	wg.Go(func() { x = 2 })
	wg.Wait()
	if x != 1 && x != 2 {
		t.Fatal(x)
	}
}

func TestOrdered(t *testing.T) {
	var x int
	var wg sync.WaitGroup
	wg.Go(func() { x = 1 })
	wg.Wait()
	if x != 1 {
		t.Fatal(x)
	}
}
