//go:build windows

package winhost

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// lookupEnv reads one variable from the parent process environment.
func lookupEnv(key string) (string, bool) { return os.LookupEnv(key) }

// hideWindow keeps a console window from flashing on every tool call.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}

// killTree kills the process and everything it spawned. Powershell may have
// started child processes; killing only the root would leave them running with
// no supervisor.
func killTree(pid int) {
	if pid <= 0 {
		return
	}
	// taskkill /T /F walks the tree; failure (already exited) is not an error
	// for the caller because Wait still reports the real exit status.
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
}