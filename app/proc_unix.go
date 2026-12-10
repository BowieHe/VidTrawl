//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// configureProcess puts the command in its own process group, so the engine
// and the ffmpeg children it starts can be stopped together.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killCommand kills the command's process group, children included.
func killCommand(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}
