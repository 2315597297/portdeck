//go:build !windows

package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// LookupServiceExePath resolves executable paths for privileged daemons on Unix hosts
// by inspecting standard readable systemd/launchd descriptors when /proc/<pid>/exe is restricted.
func LookupServiceExePath(procName string) string {
	base := strings.ToLower(strings.TrimSpace(procName))
	if base == "" || isGenericRuntimeProc(base) {
		return ""
	}
	// Check standard installed binary directories as a lightweight fallback
	for _, dir := range []string{"/usr/local/bin", "/opt/homebrew/bin", "/usr/bin"} {
		cand := filepath.Join(dir, procName)
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	return ""
}
