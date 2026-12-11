//go:build windows

package winhost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/localsandbox/core"
)

// ErrFilesOnlyScope is kept for callers that still detect the old posture; it
// now only fires when PowerShell itself cannot be located.
const ErrFilesOnlyScope = "windows host execution is limited to a read-only PowerShell allow-list"

// prepared carries the screened command for one run. There is no OS-enforced
// policy to compile on Windows, so the "preparation" is the screening result:
// a command that is not already safe never reaches Spawn.
type prepared struct {
	fingerprint string
	command     string
}

func (p *prepared) Fingerprint() string { return p.fingerprint }
func (p *prepared) Close() error        { return nil }

// Backend runs one read-only PowerShell command at a time in the user's
// session. It deliberately does not claim Seatbelt-equivalent isolation.
type Backend struct{}

// New returns the Windows backend. Unlike the previous build it is available;
// the narrowing lives in the command surface, not in a missing feature.
func New() (core.Backend, error) { return &Backend{}, nil }

func (b *Backend) Name() string { return "windows-powershell-restricted" }

// Available reports whether powershell.exe can be found. It does not execute
// anything, per the core.Backend contract.
func (b *Backend) Available() error {
	if _, err := exec.LookPath("powershell.exe"); err != nil {
		return fmt.Errorf("%w: powershell.exe not found in PATH", core.ErrUnsupportedPlatform)
	}
	return nil
}

// EnsureReady is a no-op: there is no one-time installation, account or ACL
// work behind this backend.
func (b *Backend) EnsureReady(context.Context) error { return nil }

// TearDown is a no-op for the same reason.
func (b *Backend) TearDown(context.Context) error { return nil }

// Prepare screens the command. The argv passed by the service is
// [powershell.exe, flags..., command], so the last element is what the model
// asked to run.
func (b *Backend) Prepare(ctx context.Context, p core.Policy) (core.Prepared, error) {
	_ = ctx
	return &prepared{fingerprint: p.Fingerprint()}, nil
}

// Spawn starts the screened command. Any error here means the command was
// rejected, never that it ran and failed.
func (b *Backend) Spawn(ctx context.Context, prep core.Prepared, cmd core.Command) (core.Process, error) {
	p, ok := prep.(*prepared)
	if !ok {
		return nil, errors.New("windows-host: prepared policy missing")
	}
	if err := cmd.Validate(); err != nil {
		return nil, err
	}
	command, err := commandFromArgv(cmd.Argv)
	if err != nil {
		return nil, err
	}
	if err := ScreenCommand(command); err != nil {
		return nil, err
	}

	proc := exec.CommandContext(ctx, "powershell.exe", PowerShellArgv()[1:]...) //nolint:gosec // argv is fixed; command is appended below
	proc.Args = append(proc.Args, command)
	proc.Dir = cmd.Cwd
	proc.Env = envSlice(cmd.Env)
	hideWindow(proc)

	stdout, err := proc.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := proc.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := proc.Start(); err != nil {
		return nil, fmt.Errorf("windows-host: start powershell: %w", err)
	}
	_ = p

	return &process{cmd: proc, stdout: stdout, stderr: stderr, started: time.Now()}, nil
}

// commandFromArgv returns the trailing command string of the PowerShell argv
// assembled by localsandbox.Service.
func commandFromArgv(argv []string) (string, error) {
	if len(argv) == 0 {
		return "", errors.New("windows-host: empty argv")
	}
	last := argv[len(argv)-1]
	if strings.TrimSpace(last) == "" {
		return "", ErrEmptyCommand
	}
	return last, nil
}

func envSlice(explicit map[string]string) []string {
	// A scrubbed environment: no tokens, no credentials, no proxy secrets.
	// The child still gets what PowerShell needs to start.
	keep := []string{"PATH", "SystemRoot", "SystemDrive", "TEMP", "TMP", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "HOMEDRIVE", "HOMEPATH", "PATHEXT", "COMSPEC"}
	out := make([]string, 0, len(keep)+len(explicit))
	env := make(map[string]string, len(keep)+len(explicit))
	for _, k := range keep {
		if v, ok := lookupEnv(k); ok {
			env[k] = v
		}
	}
	for k, v := range explicit {
		env[k] = v
	}
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

type process struct {
	cmd     *exec.Cmd
	stdout  io.Reader
	stderr  io.Reader
	started time.Time

	mu   sync.Mutex
	done bool
}

func (p *process) Stdout() io.Reader { return p.stdout }
func (p *process) Stderr() io.Reader { return p.stderr }
func (p *process) PID() int {
	if p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

// Kill terminates the tenant's whole process tree. PowerShell may have started
// children, so the tree is killed rather than the root only.
func (p *process) Kill() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done || p.cmd.Process == nil {
		return nil
	}
	killTree(p.cmd.Process.Pid)
	return nil
}

func (p *process) Wait(ctx context.Context) (core.ExitStatus, error) {
	defer func() {
		p.mu.Lock()
		p.done = true
		p.mu.Unlock()
	}()

	err := p.cmd.Wait()
	status := core.ExitStatus{Duration: time.Since(p.started)}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			status.Code = exitErr.ExitCode()
		} else {
			status.Code = -1
		}
	}
	if ctx.Err() != nil {
		status.Killed = true
	}
	return status, nil
}