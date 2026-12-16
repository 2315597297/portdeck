//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func spawnDetachedHub(exe string, port int) error {
	args := []string{"serve"}
	if port > 0 && port != 19800 {
		args = append(args, "--port", strconv.Itoa(port))
	}
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
		HideWindow:    true,
	}
	var logFile *os.File
	if home, err := os.UserHomeDir(); err == nil {
		logDir := filepath.Join(home, ".portdeck")
		_ = os.MkdirAll(logDir, 0o755)
		if f, err := os.OpenFile(filepath.Join(logDir, "hub.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			logFile = f
			cmd.Stdout = f
			cmd.Stderr = f
		}
	}
	err := cmd.Start()
	if logFile != nil {
		_ = logFile.Close()
	}
	if err == nil {
		go func() { _ = cmd.Wait() }()
	}
	return err
}
