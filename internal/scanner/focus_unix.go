//go:build !windows

package scanner

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// FocusOrLaunchApp activates a macOS .app bundle or Linux desktop binary.
func FocusOrLaunchApp(pid uint32, exePath string) (string, error) {
	if runtime.GOOS == "darwin" && exePath != "" {
		norm := filepath.Clean(exePath)
		if idx := strings.Index(strings.ToLower(norm), ".app/"); idx > 0 {
			appBundle := norm[:idx+4]
			cmd := exec.Command("open", "-a", appBundle)
			if err := cmd.Start(); err != nil {
				return "", err
			}
			go func() { _ = cmd.Wait() }()
			return "focused", nil
		}
	}
	return "", fmt.Errorf("app focus not supported for this process on %s", runtime.GOOS)
}

func IsDesktopAppExecutable(exePath string) bool {
	if exePath == "" {
		return false
	}
	low := strings.ToLower(exePath)
	return strings.Contains(low, ".app/")
}
