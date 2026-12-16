//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const (
	detachedProcess     = 0x00000008
	createNewProcessGrp = 0x00000200
)

func waitForProcessExit(pid int, timeout time.Duration) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	ms := uint32(timeout / time.Millisecond)
	if ms == 0 {
		ms = 15000
	}
	_, _ = windows.WaitForSingleObject(h, ms)
}

func detachCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: detachedProcess | createNewProcessGrp,
	}
}

func startDetached(target string) error {
	cmd := exec.Command(target)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGrp}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
