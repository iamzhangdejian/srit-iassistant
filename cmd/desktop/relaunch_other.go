//go:build !windows

package main

import (
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
)

func waitForProcessExit(pid int, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); err != nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func startDetached(target string) error {
	if runtime.GOOS == "darwin" {
		if idx := strings.Index(target, ".app/Contents/MacOS/"); idx >= 0 {
			bundle := target[:idx+len(".app")]
			cmd := exec.Command("/usr/bin/open", "-n", bundle)
			if err := cmd.Start(); err != nil {
				return err
			}
			return cmd.Process.Release()
		}
	}
	cmd := exec.Command(target)
	detachCommand(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
