//go:build !bindings

package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFirstRunSkippedPersistsInDesktopPrefs(t *testing.T) {
	t.Setenv("WK_PORTABLE_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	require.False(t, LoadFirstRunSkipped())
	require.NoError(t, SaveFirstRunSkipped())
	require.True(t, LoadFirstRunSkipped())
}

func TestRelaunchHelperIgnoresNormalArgs(t *testing.T) {
	handled, _ := runRelaunchHelperIfRequested([]string{"app"})
	require.False(t, handled)
	handled, _ = runRelaunchHelperIfRequested([]string{"app", "--some-flag"})
	require.False(t, handled)
}

func TestRelaunchHelperRejectsBadPid(t *testing.T) {
	handled, code := runRelaunchHelperIfRequested([]string{"app", relaunchHelperArg, "not-a-pid", "target.exe"})
	require.True(t, handled)
	require.NotZero(t, code)
}
