//go:build !windows

package localsandbox

// shellArgv is what service.Run and Start prepend to a command. There is no
// login profile and no rc file, so a developer's dotfiles cannot change what
// the agent sees.
func shellArgv() []string { return []string{"/bin/bash", "--noprofile", "--norc", "-c"} }
