//go:build !windows

package scanner

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/2315597297/portdeck/internal/model"
)

type procEntry struct {
	PID  uint32
	PPID uint32
	Name string
}

// RawListener is a single OS-discovered listening TCP socket.
type RawListener struct {
	Port     int
	BindAddr string
	PID      uint32
}

// ListListeningTCP discovers TCP listeners on macOS / Linux using lsof or ss.
func ListListeningTCP() ([]RawListener, error) {
	if runtime.GOOS == "linux" {
		if list, err := listLinuxSS(); err == nil && len(list) > 0 {
			return list, nil
		}
	}
	return listLsof()
}

func listLinuxSS() ([]RawListener, error) {
	out, err := exec.Command("ss", "-ltnpH").Output()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]RawListener)
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		addrPort := fields[3]
		idx := strings.LastIndex(addrPort, ":")
		if idx < 0 {
			continue
		}
		port, err := strconv.Atoi(addrPort[idx+1:])
		if err != nil || port <= 0 {
			continue
		}
		addr := strings.Trim(addrPort[:idx], "[]")
		pid := extractPIDFromSS(line)
		if pid == 0 {
			continue
		}
		key := fmt.Sprintf("%d:%d", port, pid)
		seen[key] = RawListener{Port: port, BindAddr: addr, PID: pid}
	}
	var res []RawListener
	for _, r := range seen {
		res = append(res, r)
	}
	return res, nil
}

func extractPIDFromSS(line string) uint32 {
	idx := strings.Index(line, "pid=")
	if idx < 0 {
		return 0
	}
	rest := line[idx+4:]
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	v, _ := strconv.Atoi(rest[:end])
	return uint32(v)
}

func listLsof() ([]RawListener, error) {
	out, err := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-F", "pn").Output()
	if err != nil && len(out) == 0 {
		return nil, err
	}
	seen := make(map[string]RawListener)
	var curPID uint32
	for _, line := range strings.Split(string(out), "\n") {
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			v, _ := strconv.Atoi(line[1:])
			curPID = uint32(v)
		case 'n':
			if curPID == 0 {
				continue
			}
			addrPort := line[1:]
			idx := strings.LastIndex(addrPort, ":")
			if idx < 0 {
				continue
			}
			port, err := strconv.Atoi(addrPort[idx+1:])
			if err != nil || port <= 0 {
				continue
			}
			addr := strings.Trim(addrPort[:idx], "[]")
			if addr == "*" {
				addr = "0.0.0.0"
			}
			key := fmt.Sprintf("%d:%d", port, curPID)
			seen[key] = RawListener{Port: port, BindAddr: addr, PID: curPID}
		}
	}
	var res []RawListener
	for _, r := range seen {
		res = append(res, r)
	}
	return res, nil
}

func SnapshotProcesses() (map[uint32]procEntry, map[uint32][]uint32) {
	byPID := make(map[uint32]procEntry)
	children := make(map[uint32][]uint32)
	out, err := exec.Command("ps", "-axo", "pid=,ppid=,comm=").Output()
	if err != nil {
		return byPID, children
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pid, err1 := strconv.Atoi(fields[0])
		ppid, err2 := strconv.Atoi(fields[1])
		if err1 != nil || err2 != nil {
			continue
		}
		name := filepath.Base(fields[2])
		byPID[uint32(pid)] = procEntry{PID: uint32(pid), PPID: uint32(ppid), Name: name}
		children[uint32(ppid)] = append(children[uint32(ppid)], uint32(pid))
	}
	return byPID, children
}

func InspectProcessTree(rootPID uint32, byPID map[uint32]procEntry, children map[uint32][]uint32) (float64, []model.ProcessNode) {
	return InspectProcessTreeExclusive(rootPID, byPID, children, nil)
}

func InspectProcessTreeExclusive(rootPID uint32, byPID map[uint32]procEntry, children map[uint32][]uint32, stopPIDs map[uint32]bool) (float64, []model.ProcessNode) {
	visited := make(map[uint32]bool)
	queue := []uint32{rootPID}
	var pids []uint32
	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if visited[pid] || pid == 0 {
			continue
		}
		if pid != rootPID && stopPIDs != nil && stopPIDs[pid] {
			continue
		}
		visited[pid] = true
		pids = append(pids, pid)
		for _, c := range children[pid] {
			if visited[c] {
				continue
			}
			if stopPIDs != nil && stopPIDs[c] {
				continue
			}
			queue = append(queue, c)
		}
	}
	rssMap := readUnixRSSMap(pids)
	var nodes []model.ProcessNode
	var totalMB float64
	for _, pid := range pids {
		entry := byPID[pid]
		mb := rssMap[pid]
		totalMB += mb
		nodes = append(nodes, model.ProcessNode{
			PID:      pid,
			PPID:     entry.PPID,
			Name:     entry.Name,
			MemoryMB: round1(mb),
		})
	}
	return round1(totalMB), nodes
}

func readUnixRSSMap(pids []uint32) map[uint32]float64 {
	res := make(map[uint32]float64)
	if len(pids) == 0 {
		return res
	}
	args := make([]string, len(pids))
	for i, p := range pids {
		args[i] = strconv.Itoa(int(p))
	}
	out, err := exec.Command("ps", "-o", "pid=,rss=", "-p", strings.Join(args, ",")).Output()
	if err != nil {
		return res
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		kb, _ := strconv.ParseFloat(f[1], 64)
		res[uint32(pid)] = kb / 1024.0
	}
	return res
}

func ReadProcessDetails(pid uint32) (exePath, cwd, cmdLine string) {
	if runtime.GOOS == "linux" {
		if target, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil {
			exePath = target
		}
		if target, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid)); err == nil {
			cwd = target
		}
		if raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); err == nil {
			parts := bytes.Split(raw, []byte{0})
			if exePath == "" && len(parts) > 0 {
				arg0 := strings.TrimSpace(string(parts[0]))
				if strings.HasPrefix(arg0, "/") && !strings.Contains(arg0, " ") {
					exePath = arg0
				}
			}
			cmdLine = strings.TrimSpace(string(bytes.ReplaceAll(raw, []byte{0}, []byte{' '})))
		}
		return exePath, cwd, cmdLine
	}
	// macOS fallback via ps + lsof
	if out, err := exec.Command("ps", "-o", "args=", "-p", strconv.Itoa(int(pid))).Output(); err == nil {
		cmdLine = strings.TrimSpace(string(out))
		fields := strings.Fields(cmdLine)
		if len(fields) > 0 {
			exePath = fields[0]
		}
	}
	if out, err := exec.Command("lsof", "-a", "-d", "cwd", "-Fn", "-p", strconv.Itoa(int(pid))).Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "n/") {
				cwd = strings.TrimSpace(line[1:])
				break
			}
		}
	}
	return exePath, cwd, cmdLine
}

func HostMemoryMB() (totalMB float64, usedMB float64) {
	if runtime.GOOS == "linux" {
		raw, err := os.ReadFile("/proc/meminfo")
		if err == nil {
			var totalKB, availKB float64
			for _, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(line, "MemTotal:") {
					f := strings.Fields(line)
					if len(f) >= 2 {
						totalKB, _ = strconv.ParseFloat(f[1], 64)
					}
				} else if strings.HasPrefix(line, "MemAvailable:") {
					f := strings.Fields(line)
					if len(f) >= 2 {
						availKB, _ = strconv.ParseFloat(f[1], 64)
					}
				}
			}
			if totalKB > 0 {
				return round1(totalKB / 1024.0), round1((totalKB - availKB) / 1024.0)
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
			bytesVal, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
			return round1(bytesVal / (1024 * 1024)), 0
		}
	}
	return 0, 0
}

func KillProcessTree(pid uint32) error {
	if pid == 0 {
		return fmt.Errorf("invalid pid")
	}
	// Walk descendants so child workers are also terminated even when pid is not a process group leader.
	_, children := SnapshotProcesses()
	var targets []uint32
	visited := map[uint32]bool{pid: true}
	queue := []uint32{pid}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		targets = append(targets, cur)
		for _, c := range children[cur] {
			if c > 0 && !visited[c] {
				visited[c] = true
				queue = append(queue, c)
			}
		}
	}
	_ = syscall.Kill(-int(pid), syscall.SIGTERM)
	for i := len(targets) - 1; i >= 1; i-- {
		_ = syscall.Kill(int(targets[i]), syscall.SIGKILL)
	}
	return syscall.Kill(int(pid), syscall.SIGKILL)
}

func OpenFolder(dir string) error {
	if dir == "" {
		return fmt.Errorf("empty directory")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", dir)
	} else {
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func IsSystemNoiseProcess(procName, exePath string, port int) bool {
	lower := strings.ToLower(procName)
	noise := map[string]bool{
		"launchd":        true,
		"systemd":        true,
		"systemd-resolv": true,
		"rapportd":       true,
		"controlcenter":  true,
		"airplayxpchel":  true,
		"mdnsresponder":  true,
		"cupsd":          true,
		"avahi-daemon":   true,
	}
	if noise[lower] {
		return true
	}
	if port == 5000 && strings.Contains(lower, "control") {
		return true
	}
	return false
}
