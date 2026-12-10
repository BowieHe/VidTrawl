//go:build windows

package main

import (
	"os/exec"
	"strconv"
	"syscall"
)

// createNewProcessGroup is CREATE_NEW_PROCESS_GROUP from the Windows API.
const createNewProcessGroup = 0x00000200

// configureProcess puts the command in its own process group, so taskkill can
// stop the engine together with the ffmpeg children it starts.
func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewProcessGroup,
		HideWindow:    true, // VidTrawl is a GUI app; no console flashes.
	}
}

// killCommand kills the command's process tree: Windows has no process group
// signal, so taskkill walks the child processes.
func killCommand(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = kill.Run()
	_ = cmd.Process.Kill()
}
