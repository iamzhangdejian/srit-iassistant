// Package winhost holds the Windows host execution backend.
//
// Windows has no per-process sandbox in this product: there is no Seatbelt
// equivalent we can ship for a single-user desktop install, and running an
// agent's shell with the user's own token would be worse than not shipping the
// feature at all. Instead the command surface is screened hard before anything
// spawns (see policy.go): a small read-only PowerShell verb allow-list, no
// pipelines, no redirection, no absolute paths, no interpreters. That is a
// weaker guarantee than macOS Seatbelt, so it is documented as such rather
// than presented as equivalent.
package winhost

import (
	"errors"
	"strings"
)

// Screen reasons. They are stable strings because the shell tool shows them
// to the model and the regression checklist asserts on them.
var (
	ErrEmptyCommand   = errors.New("windows-host: command is empty")
	ErrCommandTooLong = errors.New("windows-host: command too long (max 8192 bytes)")
	ErrShellSyntax    = errors.New("windows-host: shell operators (| ; & > < ` $( ) are not allowed")
	ErrVerb           = errors.New("windows-host: command is not on the read-only allow-list")
	ErrDeniedToken    = errors.New("windows-host: command contains a denied verb or path")
)

// allowedVerbs is deliberately read-only. Anything that can create, modify or
// delete state stays out; if a workflow needs it, that is a product decision to
// make explicitly (and to ship an OS-enforced backend for), not a silent switch.
var allowedVerbs = map[string]bool{
	"get-childitem":     true,
	"get-content":       true,
	"select-string":     true,
	"get-item":          true,
	"test-path":         true,
	"get-itemproperty":  true,
	"get-filehash":      true,
	"get-date":          true,
	"get-location":      true,
	"get-command":       true,
	"get-help":          true,
	"resolve-path":      true,
	"join-path":         true,
	"split-path":        true,
	"measure-object":    true,
	"where-object":      true,
	"sort-object":       true,
	"select-object":     true,
	"format-table":      true,
	"format-list":       true,
	"convertfrom-json":  true,
	"convertto-json":    true,
	"out-string":        true,
	"gci":               true,
	"gc":                true,
	"select-str":        true,
	"gi":                true,
	"gp":                true,
	"gl":                true,
	"sls":               true,
}

// deniedSubstrings catches the dangerous words wherever they appear, including
// after aliases or wrapped in a variable-free string. Over-blocking is the
// correct failure direction here.
var deniedSubstrings = []string{
	"remove-item", "rm ", "del ", "erase ", "rd ", "rmdir",
	"set-content", "add-content", "out-file", "new-item", "set-item",
	"set-itemproperty", "clear-content", "rename-item", "move-item",
	"copy-item", "new-object", "add-type", "invoke-expression", "iex",
	"invoke-webrequest", "invoke-restmethod", "start-process", "start-job",
	"stop-process", "stop-service", "start-service", "restart-service",
	"register-scheduledtask", "unregister-scheduledtask", "schtasks",
	"reg add", "reg delete", "reg import", "net user", "net localgroup",
	"shutdown", "restart-computer", "stop-computer", "diskpart", "format ",
	"wmic", "cmd.exe", "cmd /c", "powershell", "pwsh", "cscript", "wscript",
	"mshta", "rundll32", "regsvr32", "bitsadmin", "certutil", "curl ",
	"wget ", "ssh ", "scp ", "ftp ", "telnet", "python", "node ", "java ",
	"$env:", "convertto-securestring", "get-credential", "export-csv",
	"import-csv", "install-module", "import-module", "save-module",
}

// ScreenCommand validates a command line against the allow-list. It returns nil
// only when the command is a single read-only PowerShell verb with plain
// arguments confined to the current workspace.
func ScreenCommand(command string) error {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return ErrEmptyCommand
	}
	if len(cmd) > 8192 {
		return ErrCommandTooLong
	}
	for _, r := range cmd {
		if r < 0x20 && r != '\t' {
			return ErrShellSyntax
		}
	}
	// Multi-line commands are pipelines in disguise; PowerShell -Command would
	// happily run the second line.
	if strings.ContainsAny(cmd, "\r\n") {
		return ErrShellSyntax
	}
	if strings.ContainsAny(cmd, "|;&<>`") {
		return ErrShellSyntax
	}
	if strings.Contains(cmd, "$(") || strings.Contains(cmd, "${") {
		return ErrShellSyntax
	}

	lower := strings.ToLower(cmd)
	for _, bad := range deniedSubstrings {
		if strings.Contains(lower, bad) {
			return ErrDeniedToken
		}
	}

	// 绝对路径与父目录跳转让命令可以离开工作区；相对路径 + 当前目录是唯一
	// 允许的寻址方式。
	if strings.Contains(cmd, "..") {
		return ErrDeniedToken
	}
	if strings.Contains(cmd, ":\\") || strings.Contains(cmd, ":/") || strings.Contains(cmd, "\\\\") {
		return ErrDeniedToken
	}

	verb := strings.ToLower(firstToken(cmd))
	if !allowedVerbs[verb] {
		return ErrVerb
	}
	return nil
}

// firstToken returns the leading word of a command line.
func firstToken(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	for i, r := range cmd {
		if r == ' ' || r == '\t' {
			return cmd[:i]
		}
	}
	return cmd
}

// PowerShellArgv is the argv prefix used to run one screened command. The
// command string itself is appended by the caller as the final argument, so
// nothing is ever concatenated into a shell.
func PowerShellArgv() []string {
	return []string{
		"powershell.exe",
		"-NoLogo", "-NoProfile", "-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-OutputFormat", "Text",
		"-Command",
	}
}