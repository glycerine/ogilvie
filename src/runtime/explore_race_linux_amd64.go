// Copyright 2027 The Ogilvie Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license.

//go:build race

package runtime

import "internal/runtime/branch"

func setForkRaceReportFD(fd int)

func init() {
	// An injected native library is outside the linker's inventory.
	if gogetenv("LD_PRELOAD") != "" || gogetenv("LD_AUDIT") != "" {
		branch.RaceFork = false
	}
	branch.ForkRaceConfigured = gogetenv("GORACE") == branch.ForkRaceOptions
	branch.SetRaceReportFD = setForkRaceReportFD
}
