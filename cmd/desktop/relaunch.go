package main

import (
	"os"
	"os/exec"
	"strconv"
	"time"
)

// 与自身 exe 约定的重启助手参数：新进程以
//
//	<exe> --wails-relaunch-helper <旧PID> <目标exe>
//
// 启动时，在 main 的最前面就分流到 runRelaunchHelperIfRequested：
// 等旧进程彻底退出（释放端口、数据库句柄）后再启动目标 exe。
// 用同一个可执行文件做助手，不依赖 PowerShell / sh 等外部工具。
const relaunchHelperArg = "--wails-relaunch-helper"

// runRelaunchHelperIfRequested 处理重启助手进程；返回 true 表示本进程
// 只做重启助手，不应继续走正常启动流程。
func runRelaunchHelperIfRequested(args []string) (bool, int) {
	if len(args) < 4 || args[1] != relaunchHelperArg {
		return false, 0
	}
	pid, err := strconv.Atoi(args[2])
	if err != nil || pid <= 0 {
		return true, 2
	}
	target := args[3]
	waitForProcessExit(pid, 15*time.Second)
	// 旧进程刚退出时监听端口/锁文件可能还没完全释放，稍等片刻再拉起。
	time.Sleep(350 * time.Millisecond)
	if err := startDetached(target); err != nil {
		return true, 1
	}
	return true, 0
}

// spawnRelaunchHelper 拉起一个与当前进程脱离的重启助手，然后返回。
func spawnRelaunchHelper(exe string) error {
	cmd := exec.Command(exe, relaunchHelperArg, strconv.Itoa(os.Getpid()), exe)
	detachCommand(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
