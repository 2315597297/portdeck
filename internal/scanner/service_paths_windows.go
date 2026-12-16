//go:build windows

package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

var (
	svcPathMu      sync.RWMutex
	svcPathMap     map[string]string
	svcPathUpdated time.Time
)

// LookupServiceExePath resolves the real executable path of an elevated Windows Service
// (e.g. AppHelperService.exe, tunnel-service.exe, tailscaled.exe) without admin rights
// by reading HKLM\SYSTEM\CurrentControlSet\Services\*\ImagePath via native Win32 Registry APIs.
func LookupServiceExePath(procName string) string {
	key := strings.ToLower(strings.TrimSpace(procName))
	if key == "" {
		return ""
	}
	if !strings.HasSuffix(key, ".exe") {
		key += ".exe"
	}
	if isGenericRuntimeProc(key) {
		return ""
	}

	svcPathMu.RLock()
	fresh := svcPathMap != nil && time.Since(svcPathUpdated) < 60*time.Second
	if fresh {
		p := svcPathMap[key]
		svcPathMu.RUnlock()
		return p
	}
	svcPathMu.RUnlock()

	rebuilt := scanWindowsServiceImagePaths()
	svcPathMu.Lock()
	svcPathMap = rebuilt
	svcPathUpdated = time.Now()
	p := svcPathMap[key]
	svcPathMu.Unlock()
	return p
}

func scanWindowsServiceImagePaths() map[string]string {
	out := make(map[string]string)
	ambiguous := make(map[string]bool)

	root, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services`, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return out
	}
	defer root.Close()

	names, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return out
	}

	for _, name := range names {
		sub, err := registry.OpenKey(root, name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		raw, _, err := sub.GetStringValue("ImagePath")
		sub.Close()
		if err != nil || strings.TrimSpace(raw) == "" {
			continue
		}
		exe := parseWindowsServiceImagePath(raw)
		if exe == "" {
			continue
		}
		lowExe := strings.ToLower(exe)
		// Skip kernel drivers, OS infrastructure binaries, and generic script interpreters
		if !strings.HasSuffix(lowExe, ".exe") ||
			strings.Contains(lowExe, `\windows\system32\`) ||
			strings.Contains(lowExe, `\windows\syswow64\`) {
			continue
		}
		base := strings.ToLower(filepath.Base(exe))
		if isGenericRuntimeProc(base) {
			continue
		}
		if prev, exists := out[base]; exists && !strings.EqualFold(filepath.Dir(prev), filepath.Dir(exe)) {
			// Ambiguous basename installed in two distinct directories -> never guess
			ambiguous[base] = true
			delete(out, base)
			continue
		}
		if !ambiguous[base] {
			out[base] = exe
		}
	}

	return out
}

// parseWindowsServiceImagePath extracts the executable path from a Windows Service ImagePath value,
// expanding environment variables and handling both quoted paths and unquoted paths containing spaces.
func parseWindowsServiceImagePath(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if expanded, err := registry.ExpandString(s); err == nil && expanded != "" {
		s = strings.TrimSpace(expanded)
	}
	// Strip NT object prefix like \??\C:\...
	s = strings.TrimPrefix(s, `\??\`)

	// Quoted path: "C:\Program Files\Foo\BarService.exe" --flag
	if strings.HasPrefix(s, `"`) {
		if end := strings.Index(s[1:], `"`); end > 0 {
			cand := filepath.Clean(strings.TrimSpace(s[1 : end+1]))
			if strings.HasSuffix(strings.ToLower(cand), ".exe") {
				return cand
			}
			return ""
		}
	}

	// Unquoted path (may contain spaces like C:\Program Files\Foo\BarService.exe --arg):
	// locate the first ".exe" token boundary.
	low := strings.ToLower(s)
	idx := 0
	for {
		pos := strings.Index(low[idx:], ".exe")
		if pos < 0 {
			break
		}
		end := idx + pos + 4
		if end == len(s) || s[end] == ' ' || s[end] == '\t' || s[end] == '"' {
			cand := filepath.Clean(strings.TrimSpace(s[:end]))
			if filepath.IsAbs(cand) {
				if _, err := os.Stat(cand); err == nil || len(cand) > 6 {
					return cand
				}
			}
		}
		idx = end
	}
	return ""
}
