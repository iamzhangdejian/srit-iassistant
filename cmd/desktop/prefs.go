package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/Tencent/WeKnora/internal/localsandbox"
)

const desktopPrefsFileName = "desktop-prefs.json"

type desktopPrefs struct {
	HTTPPort        int      `json:"http_port"`
	HTTPBindPublic  bool     `json:"http_bind_public"`
	ProjectDirs     []string `json:"project_dirs,omitempty"`
	ApprovalMode    string   `json:"approval_mode,omitempty"`
	SessionRoot     string   `json:"session_root,omitempty"`
	FirstRunSkipped bool     `json:"first_run_skipped,omitempty"`
}

// Which stances exist, and which of them this build can serve, are decided by
// the sandbox itself (localsandbox.ApprovalMode). Keeping a second list here
// is how the two drift.

func desktopConfigDir() (string, error) {
	// 便携模式优先：WK_PORTABLE_DIR 下所有状态集中存放。
	//
	// 这是**运维逃生舱**，不是常规配置途径。双击 .app 启动时 macOS
	// 不会继承 shell 里的环境变量，用户也看不到终端，所以正常使用
	// 永远不会走到这条分支——数据目录必须能自己定下来。
	if portable := strings.TrimSpace(os.Getenv("WK_PORTABLE_DIR")); portable != "" {
		return portable, nil
	}
	// Tests (and some Unix setups) isolate via XDG_CONFIG_HOME. Darwin's
	// UserConfigDir ignores that variable, so honor it first or prefs tests
	// write into the real Application Support directory.
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return xdg, nil
	}
	// Windows / Linux 用系统约定的配置目录（%APPDATA%、~/.config），
	// 别再往 macOS 的 Library 路径里塞。
	if goruntime.GOOS != "darwin" {
		if dir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(dir) != "" {
			return dir, nil
		}
	}
	// 兜底也必须确定：显式拼出 ~/Library/Application Support，与
	// defaultMacAppSupportDir 保持同一个答案，避免两处各说各话。
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Library", "Application Support"), nil
	}
	return os.UserConfigDir()
}

func desktopPrefsDir() (string, error) {
	cfg, err := desktopConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "国研智研体")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func desktopPrefsFilePath() (string, error) {
	dir, err := desktopPrefsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, desktopPrefsFileName), nil
}

func loadDesktopPrefs() desktopPrefs {
	path, err := desktopPrefsFilePath()
	if err != nil {
		return desktopPrefs{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return desktopPrefs{}
	}
	var p desktopPrefs
	if json.Unmarshal(data, &p) != nil {
		return desktopPrefs{}
	}
	if p.HTTPPort < 0 || p.HTTPPort > 65535 {
		p.HTTPPort = 0
	}
	return p
}

func saveDesktopPrefs(p desktopPrefs) error {
	path, err := desktopPrefsFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// LoadDesktopPrefsHTTPPort returns http_port from prefs file, or 0 if unset / invalid (ephemeral port on each launch).
func LoadDesktopPrefsHTTPPort() int {
	return loadDesktopPrefs().HTTPPort
}

// LoadDesktopHTTPBindPublic returns whether the embedded API server should listen on all interfaces (0.0.0.0).
func LoadDesktopHTTPBindPublic() bool {
	return loadDesktopPrefs().HTTPBindPublic
}

// SaveDesktopHTTPPortPreference persists listen port preference. port 0 means use a random free port on each launch.
func SaveDesktopHTTPPortPreference(port int) error {
	if port < 0 || port > 65535 {
		return fmt.Errorf("invalid port")
	}
	cur := loadDesktopPrefs()
	cur.HTTPPort = port
	return saveDesktopPrefs(cur)
}

// SaveDesktopHTTPBindPublicPreference persists whether to listen on 0.0.0.0 for LAN/public access.
func SaveDesktopHTTPBindPublicPreference(v bool) error {
	cur := loadDesktopPrefs()
	cur.HTTPBindPublic = v
	return saveDesktopPrefs(cur)
}

// LoadFirstRunSkipped 报告用户是否显式跳过过首启引导。
// 跳过是永久的：与模型是否存在无关，之后都不再主动进入向导。
func LoadFirstRunSkipped() bool {
	return loadDesktopPrefs().FirstRunSkipped
}

// SaveFirstRunSkipped 记录用户已跳过首启引导（持久化在 desktop-prefs.json，
// 不随 WebView 缓存清理丢失）。
func SaveFirstRunSkipped() error {
	cur := loadDesktopPrefs()
	cur.FirstRunSkipped = true
	return saveDesktopPrefs(cur)
}

// LoadApprovalMode returns the stored default mode. Unknown values become
// "ask". Known-but-unshipped modes are returned unchanged so the sandbox can
// refuse them instead of silently widening access.
func LoadApprovalMode() string {
	return string(localsandbox.ParseApprovalMode(loadDesktopPrefs().ApprovalMode))
}

// SaveApprovalMode stores the default mode. Only shipped modes are accepted:
// "full" would promise an unsandboxed run the sandbox has no policy for.
func SaveApprovalMode(mode string) error {
	requested := localsandbox.ApprovalMode(mode)
	if !requested.Known() {
		return fmt.Errorf("invalid approval mode %q", mode)
	}
	if !requested.Shipped() {
		return fmt.Errorf("approval mode %q is not available yet", mode)
	}
	cur := loadDesktopPrefs()
	cur.ApprovalMode = mode
	return saveDesktopPrefs(cur)
}

// LoadProjectDirs returns the project directories the user picked. Only the UI
// writes this list: the agent must never widen its own reach.
func LoadProjectDirs() []string {
	return loadDesktopPrefs().ProjectDirs
}

func SaveProjectDirs(dirs []string) error {
	cleaned := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) {
			return fmt.Errorf("project directory must be absolute: %q", dir)
		}
		cleaned = append(cleaned, filepath.Clean(dir))
	}
	cur := loadDesktopPrefs()
	cur.ProjectDirs = cleaned
	return saveDesktopPrefs(cur)
}

// appendApprovedProjectDir adds an absolute directory the user just picked.
// Duplicate paths are ignored so opening the same folder twice does not
// grow the recent list.
func appendApprovedProjectDir(dir string) (string, error) {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" || dir == "." {
		return "", nil
	}
	existing := LoadProjectDirs()
	for _, item := range existing {
		if item == dir {
			return dir, nil
		}
	}
	if err := SaveProjectDirs(append(append([]string{}, existing...), dir)); err != nil {
		return "", err
	}
	return dir, nil
}

// removeApprovedProjectDir drops one previously picked directory. Missing
// paths are a no-op so clearing the same folder twice does not error.
func removeApprovedProjectDir(dir string) error {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" || dir == "." {
		return nil
	}
	existing := LoadProjectDirs()
	kept := make([]string, 0, len(existing))
	for _, item := range existing {
		if item != dir {
			kept = append(kept, item)
		}
	}
	return SaveProjectDirs(kept)
}
