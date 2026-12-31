// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package internal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The dev event loop owns the app. Only Wait runs in another goroutine.
type goApp struct {
	target string
	cmd    *exec.Cmd
	done   <-chan error
}

// Compile into a separate directory so a bad edit leaves the current app running.
func (a *goApp) restart(ctx context.Context) error {
	dir, err := os.MkdirTemp(".orbit", "dev-")
	if err != nil {
		return err
	}
	binary := filepath.Join(dir, "server")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, a.target)
	if output, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		return fmt.Errorf("go build %s failed (%w)\n%s", a.target, err, strings.TrimSpace(string(output)))
	}

	a.stop()
	if err := ctx.Err(); err != nil {
		os.RemoveAll(dir)
		return err
	}
	// Start the binary directly so we own the server process and can wait
	// for it to release its listening port before starting the next one.
	cmd := exec.Command(binary)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	prepareApp(cmd)
	if err := cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return fmt.Errorf("start Go app %s: %w", a.target, err)
	}
	done := make(chan error, 1)
	a.cmd, a.done = cmd, done
	go func() { done <- cmd.Wait() }()
	return nil
}

func (a *goApp) stop() {
	if a.cmd == nil {
		return
	}
	stopApp(a.cmd.Process, false)
	select {
	case <-a.done:
	case <-time.After(2 * time.Second):
		stopApp(a.cmd.Process, true)
		<-a.done
	}
	a.cleanup()
}

func (a *goApp) cleanup() {
	// Also clean up children such as the Node renderer if the server exited
	// on its own or a child ignored the graceful shutdown signal.
	stopApp(a.cmd.Process, true)
	os.RemoveAll(filepath.Dir(a.cmd.Path))
	a.cmd, a.done = nil, nil
}
