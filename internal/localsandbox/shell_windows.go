//go:build windows

package localsandbox

import "github.com/Tencent/WeKnora/internal/localsandbox/winhost"

// shellArgv is what service.Run and Start prepend to a command. On Windows the
// "shell" is PowerShell in a screened, non-interactive form; winhost screens
// the command again before it spawns, and nothing is ever concatenated into a
// cmd.exe string.
func shellArgv() []string { return winhost.PowerShellArgv() }
