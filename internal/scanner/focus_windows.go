//go:build windows

package scanner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32                    = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = modUser32.NewProc("BringWindowToTop")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procAttachThreadInput        = modUser32.NewProc("AttachThreadInput")
	procGetWindowTextLengthW     = modUser32.NewProc("GetWindowTextLengthW")
	procAllowSetForegroundWindow = modUser32.NewProc("AllowSetForegroundWindow")
	procGetCurrentThreadId       = modKernel32.NewProc("GetCurrentThreadId")
)

const (
	swRestore = 9
	swShow    = 5
	asfwAny   = ^uintptr(0)
)

// Reuse a single Win32 callback slot so repeated window activations never exhaust
// Go's fixed-size Windows syscall callback table.
var (
	enumMu        sync.Mutex
	enumTargets   map[uint32]bool
	enumFoundHwnd uintptr
	enumWindowsCB = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		titleLen, _, _ := procGetWindowTextLengthW.Call(hwnd)
		if titleLen == 0 {
			return 1
		}
		var winPID uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&winPID)))
		if enumTargets[winPID] {
			enumFoundHwnd = hwnd
			return 0 // stop enumeration
		}
		return 1
	})
)

func findVisibleWindowByPIDs(targetPIDs map[uint32]bool) uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumTargets = targetPIDs
	enumFoundHwnd = 0
	_, _, _ = procEnumWindows.Call(enumWindowsCB, 0)
	found := enumFoundHwnd
	enumTargets = nil
	enumFoundHwnd = 0
	return found
}

// FocusOrLaunchApp brings an existing desktop application's window to the foreground on Windows
// (matching PID, ancestor PID, or executable name/path), or activates its desktop .exe if tray-minimized/closed.
func FocusOrLaunchApp(pid uint32, exePath string) (string, error) {
	byPID, _ := SnapshotProcesses()

	// Collect candidate PIDs: target PID + its non-shell ancestor PIDs + all live PIDs sharing the main desktop executable
	targetPIDs := make(map[uint32]bool)
	if pid > 0 {
		targetPIDs[pid] = true
		cur := pid
		for depth := 0; depth < 6; depth++ {
			e, ok := byPID[cur]
			if !ok || e.PPID == 0 || e.PPID == cur {
				break
			}
			p, pok := byPID[e.PPID]
			if !pok || isGenericRuntimeProc(p.Name) {
				break
			}
			targetPIDs[p.PID] = true
			cur = p.PID
		}
	}

	// Resolve the main desktop GUI executable (e.g. walk up from MediaEngine.exe -> MediaStudio.exe, language_server.exe -> Antigravity.exe)
	desktopExe := resolveDesktopExecutable(exePath)
	if desktopExe != "" {
		wantBase := strings.ToLower(filepath.Base(desktopExe))
		for p, entry := range byPID {
			if strings.EqualFold(entry.Name, wantBase) {
				targetPIDs[p] = true
			}
		}
	}

	// 1. Search visible top-level windows belonging to any candidate PID
	foundHwnd := findVisibleWindowByPIDs(targetPIDs)

	if foundHwnd != 0 {
		bringWindowToFront(foundHwnd)
		return "focused", nil
	}

	// 2. No visible window (for example, minimized to system tray or closed):
	//    activate or launch the desktop executable directly.
	if desktopExe != "" {
		if st, err := os.Stat(desktopExe); err == nil && !st.IsDir() {
			cmd := exec.Command(desktopExe)
			cmd.Dir = filepath.Dir(desktopExe)
			if err := cmd.Start(); err != nil {
				return "", fmt.Errorf("launch %s failed: %w", filepath.Base(desktopExe), err)
			}
			return "launched", nil
		}
	}

	return "", fmt.Errorf("no visible desktop window or executable found to activate")
}

func bringWindowToFront(hwnd uintptr) {
	_, _, _ = procAllowSetForegroundWindow.Call(asfwAny)
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
	} else {
		_, _, _ = procShowWindow.Call(hwnd, swShow)
	}

	fgHwnd, _, _ := procGetForegroundWindow.Call()
	curTid, _, _ := procGetCurrentThreadId.Call()
	var fgPid uint32
	fgTid, _, _ := procGetWindowThreadProcessId.Call(fgHwnd, uintptr(unsafe.Pointer(&fgPid)))

	if fgTid != 0 && fgTid != curTid {
		_, _, _ = procAttachThreadInput.Call(curTid, fgTid, 1)
		defer procAttachThreadInput.Call(curTid, fgTid, 0)
	}
	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
}

func resolveDesktopExecutable(exePath string) string {
	if exePath == "" || isGenericRuntimeProc(filepath.Base(exePath)) {
		return ""
	}
	clean := filepath.Clean(exePath)
	// If this is a helper/service/core binary (e.g. AppHelperService.exe, MediaEngine.exe,
	// language_server.exe, ollama.exe), walk sibling/parent dirs to find the main desktop GUI .exe.
	if !IsHelperOrDaemonBinary(clean) {
		return clean
	}

	cur := filepath.Dir(clean)
	for depth := 0; depth < 5; depth++ {
		if cur == "" || isGenericSystemDir(cur) {
			break
		}
		entries, err := os.ReadDir(cur)
		if err == nil {
			dirBase := strings.ToLower(filepath.Base(cur))
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				name := ent.Name()
				l := strings.ToLower(name)
				if !strings.HasSuffix(l, ".exe") || strings.Contains(l, "unins") || strings.Contains(l, "crash") || strings.Contains(l, "update") {
					continue
				}
				full := filepath.Join(cur, name)
				if strings.EqualFold(full, clean) || IsHelperOrDaemonBinary(full) {
					continue
				}
				stem := strings.TrimSuffix(l, ".exe")
				if stem == dirBase || strings.Contains(stem, "app") || strings.Contains(stem, dirBase) {
					return full
				}
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return clean
}

// IsDesktopAppExecutable returns true when exePath belongs to a native installed desktop application
// rather than a CLI script runtime (node/python/go/java/etc.).
func IsDesktopAppExecutable(exePath string) bool {
	if exePath == "" {
		return false
	}
	base := filepath.Base(exePath)
	if isGenericRuntimeProc(base) {
		return false
	}
	low := strings.ToLower(strings.ReplaceAll(exePath, `\`, `/`))
	if strings.Contains(low, "/windows/system32/") || strings.Contains(low, "/windows/syswow64/") {
		return false
	}
	// Check for typical desktop GUI install roots or helper binaries inside a desktop bundle
	if strings.Contains(low, "/program files/") ||
		strings.Contains(low, "/program files (x86)/") ||
		strings.Contains(low, "/appdata/local/programs/") ||
		strings.Contains(low, "/resources/bin/") ||
		strings.Contains(low, "/payload/") {
		return true
	}
	// Check if a sibling uninstall.exe or resources/ dir sits in the same folder (e.g. portable desktop apps)
	dir := filepath.Dir(exePath)
	for _, marker := range []string{"resources", "uninstall.exe", "locales", "LICENSE.electron.txt"} {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return true
		}
	}
	return false
}
