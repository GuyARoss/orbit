// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris || aix)

package internal

import (
	"os"
	"os/exec"
)

func prepareApp(cmd *exec.Cmd) {}

func stopApp(process *os.Process, force bool) {
	if force || process.Signal(os.Interrupt) != nil {
		process.Kill()
	}
}
