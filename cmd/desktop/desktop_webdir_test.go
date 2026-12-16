//go:build !bindings

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeWebIndex(t *testing.T, dir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html>"), 0o644))
}

func TestResolveDesktopWebDirFindsWebNextToConfigRoot(t *testing.T) {
	root := t.TempDir()
	writeWebIndex(t, filepath.Join(root, "web"))
	t.Chdir(root)

	dir, ok := resolveDesktopWebDir(true)
	require.True(t, ok)
	require.Equal(t, filepath.Join(root, "web"), dir)
}

func TestResolveDesktopWebDirFindsRepoFrontendDistAfterChdir(t *testing.T) {
	// main 会先 chdir 到 configRoot（仓库根），旧实现用 cwd 的
	// ../../../../frontend/dist 会指到仓库外，导致 WEKNORA_WEB_DIR 未设置、首页 401。
	root := t.TempDir()
	writeWebIndex(t, filepath.Join(root, "frontend", "dist"))
	t.Chdir(root)

	dir, ok := resolveDesktopWebDir(true)
	require.True(t, ok)
	require.Equal(t, filepath.Join(root, "frontend", "dist"), dir)
}

func TestResolveDesktopWebDirMissingReturnsFalse(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)

	_, ok := resolveDesktopWebDir(true)
	require.False(t, ok)
}
