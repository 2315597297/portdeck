//go:build windows

package scanner

import (
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/2315597297/portdeck/internal/model"
	"golang.org/x/sys/windows"
)

var (
	modIphlpapi = windows.NewLazySystemDLL("iphlpapi.dll")
	modNtdll    = windows.NewLazySystemDLL("ntdll.dll")
	modPsapi    = windows.NewLazySystemDLL("psapi.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetExtendedTcpTable    = modIphlpapi.NewProc("GetExtendedTcpTable")
	procNtQueryInformationProc = modNtdll.NewProc("NtQueryInformationProcess")
	procGetProcessMemoryInfo   = modPsapi.NewProc("GetProcessMemoryInfo")
	procGlobalMemoryStatusEx   = modKernel32.NewProc("GlobalMemoryStatusEx")
)

const (
	afInet                   = 2
	afInet6                  = 23
	tcpTableOwnerPIDListener = 3
	processBasicInformation  = 0
)

type mibTCPRowOwnerPID struct {
	State      uint32
	LocalAddr  uint32
	LocalPort  uint32
	RemoteAddr uint32
	RemotePort uint32
	OwningPid  uint32
}

type mibTCP6RowOwnerPID struct {
	LocalAddr     [16]byte
	LocalScopeID  uint32
	LocalPort     uint32
	RemoteAddr    [16]byte
	RemoteScopeID uint32
	RemotePort    uint32
	State         uint32
	OwningPid     uint32
}

type procBasicInfo struct {
	Reserved1       uintptr
	PebBaseAddress  uintptr
	Reserved2       [2]uintptr
	UniqueProcessID uintptr
	Reserved3       uintptr
}

type unicodeString struct {
	Length        uint16
	MaximumLength uint16
	_             uint32
	Buffer        uintptr
}

type processMemoryCountersEx struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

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

func htonsPort(raw uint32) int {
	return int(((raw & 0xff) << 8) | ((raw >> 8) & 0xff))
}

// ListListeningTCP queries the Windows kernel TCP table directly (<1ms, zero admin rights, zero subprocess).
func ListListeningTCP() ([]RawListener, error) {
	seen := make(map[string]RawListener)
	var out []RawListener

	add := func(port int, addr string, pid uint32) {
		if port <= 0 || pid == 0 {
			return
		}
		key := fmt.Sprintf("%d:%d", port, pid)
		if existing, ok := seen[key]; ok {
			// Prefer explicit IPv4 loopback or 0.0.0.0 over ::
			if existing.BindAddr == "::" && addr != "::" {
				existing.BindAddr = addr
				seen[key] = existing
			}
			return
		}
		seen[key] = RawListener{Port: port, BindAddr: addr, PID: pid}
	}

	// IPv4 listeners
	if buf, err := getExtendedTCPBuf(afInet); err == nil && len(buf) >= 4 {
		count := *(*uint32)(unsafe.Pointer(&buf[0]))
		rowSize := unsafe.Sizeof(mibTCPRowOwnerPID{})
		offset := uintptr(4)
		for i := uint32(0); i < count; i++ {
			if offset+rowSize > uintptr(len(buf)) {
				break
			}
			row := *(*mibTCPRowOwnerPID)(unsafe.Pointer(&buf[offset]))
			offset += rowSize
			ip := net.IPv4(
				byte(row.LocalAddr),
				byte(row.LocalAddr>>8),
				byte(row.LocalAddr>>16),
				byte(row.LocalAddr>>24),
			).String()
			add(htonsPort(row.LocalPort), ip, row.OwningPid)
		}
	}

	// IPv6 listeners
	if buf, err := getExtendedTCPBuf(afInet6); err == nil && len(buf) >= 4 {
		count := *(*uint32)(unsafe.Pointer(&buf[0]))
		rowSize := unsafe.Sizeof(mibTCP6RowOwnerPID{})
		offset := uintptr(4)
		for i := uint32(0); i < count; i++ {
			if offset+rowSize > uintptr(len(buf)) {
				break
			}
			row := *(*mibTCP6RowOwnerPID)(unsafe.Pointer(&buf[offset]))
			offset += rowSize
			ip := net.IP(row.LocalAddr[:]).String()
			add(htonsPort(row.LocalPort), ip, row.OwningPid)
		}
	}

	for _, r := range seen {
		out = append(out, r)
	}
	return out, nil
}

func getExtendedTCPBuf(family uintptr) ([]byte, error) {
	var size uint32
	ret, _, _ := procGetExtendedTcpTable.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		family,
		tcpTableOwnerPIDListener,
		0,
	)
	if size == 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable size=0 ret=%d", ret)
	}
	// Allocate with slack in case new sockets appeared between calls
	size += 4096
	buf := make([]byte, size)
	ret, _, _ = procGetExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		family,
		tcpTableOwnerPIDListener,
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("GetExtendedTcpTable failed ret=%d", ret)
	}
	if int(size) > len(buf) {
		size = uint32(len(buf))
	}
	return buf[:size], nil
}

// SnapshotProcesses captures all running PIDs, PPIDs, and executable names via Toolhelp32.
func SnapshotProcesses() (map[uint32]procEntry, map[uint32][]uint32) {
	byPID := make(map[uint32]procEntry)
	children := make(map[uint32][]uint32)

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return byPID, children
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return byPID, children
	}
	for {
		name := windows.UTF16ToString(pe.ExeFile[:])
		byPID[pe.ProcessID] = procEntry{
			PID:  pe.ProcessID,
			PPID: pe.ParentProcessID,
			Name: name,
		}
		children[pe.ParentProcessID] = append(children[pe.ParentProcessID], pe.ProcessID)
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	return byPID, children
}

// InspectProcessTree calculates total process-tree RAM (WorkingSet/Private) and returns tree nodes.
func InspectProcessTree(rootPID uint32, byPID map[uint32]procEntry, children map[uint32][]uint32) (float64, []model.ProcessNode) {
	return InspectProcessTreeExclusive(rootPID, byPID, children, nil)
}

// InspectProcessTreeExclusive calculates exclusive process-tree RAM for rootPID, stopping
// descent at any child PID present in stopPIDs (i.e. another independently tracked TCP listener).
// This prevents a multi-site launcher or parent IDE from swallowing child servers' RAM.
func InspectProcessTreeExclusive(rootPID uint32, byPID map[uint32]procEntry, children map[uint32][]uint32, stopPIDs map[uint32]bool) (float64, []model.ProcessNode) {
	visited := make(map[uint32]bool)
	queue := []uint32{rootPID}
	var nodes []model.ProcessNode
	var totalMB float64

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

		entry, ok := byPID[pid]
		name := entry.Name
		if !ok {
			name = fmt.Sprintf("pid-%d", pid)
		}
		wsMB, privMB := readProcessMemoryMB(pid)
		// WorkingSet gives true resident physical footprint; fall back to PrivateUsage if needed
		mem := wsMB
		if mem == 0 {
			mem = privMB
		}
		totalMB += mem
		nodes = append(nodes, model.ProcessNode{
			PID:       pid,
			PPID:      entry.PPID,
			Name:      name,
			MemoryMB:  round1(mem),
			PrivateMB: round1(privMB),
		})

		for _, child := range children[pid] {
			if visited[child] {
				continue
			}
			if stopPIDs != nil && stopPIDs[child] {
				continue
			}
			queue = append(queue, child)
		}
	}

	return round1(totalMB), nodes
}

func readProcessMemoryMB(pid uint32) (float64, float64) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, 0
	}
	defer windows.CloseHandle(h)

	var pmc processMemoryCountersEx
	pmc.CB = uint32(unsafe.Sizeof(pmc))
	ret, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&pmc)),
		uintptr(pmc.CB),
	)
	if ret == 0 {
		return 0, 0
	}
	ws := float64(pmc.WorkingSetSize) / (1024 * 1024)
	priv := float64(pmc.PrivateUsage) / (1024 * 1024)
	return ws, priv
}

// ReadProcessDetails reads executable path, CWD, and CommandLine for same-user processes without elevation.
func ReadProcessDetails(pid uint32) (exePath, cwd, cmdLine string) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		// Fallback to limited query for exe path only
		if hLim, err2 := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid); err2 == nil {
			defer windows.CloseHandle(hLim)
			exePath = queryImagePath(hLim)
		}
		return exePath, "", ""
	}
	defer windows.CloseHandle(h)

	exePath = queryImagePath(h)

	var pbi procBasicInfo
	var retLen uint32
	status, _, _ := procNtQueryInformationProc.Call(
		uintptr(h),
		processBasicInformation,
		uintptr(unsafe.Pointer(&pbi)),
		unsafe.Sizeof(pbi),
		uintptr(unsafe.Pointer(&retLen)),
	)
	if status != 0 || pbi.PebBaseAddress == 0 {
		return exePath, "", ""
	}

	// Read PEB.ProcessParameters pointer at offset 0x20 (64-bit Windows)
	var procParamsPtr uintptr
	if !readRemoteMem(h, pbi.PebBaseAddress+0x20, unsafe.Pointer(&procParamsPtr), unsafe.Sizeof(procParamsPtr)) || procParamsPtr == 0 {
		return exePath, "", ""
	}

	// CurrentDirectory.DosPath is at offset 0x38, CommandLine is at offset 0x70
	var cwdUS, cmdUS unicodeString
	if readRemoteMem(h, procParamsPtr+0x38, unsafe.Pointer(&cwdUS), unsafe.Sizeof(cwdUS)) {
		cwd = readRemoteUnicodeString(h, cwdUS)
		cwd = strings.TrimRight(cwd, `\/`)
		if len(cwd) == 2 && cwd[1] == ':' {
			cwd += `\`
		}
	}
	if readRemoteMem(h, procParamsPtr+0x70, unsafe.Pointer(&cmdUS), unsafe.Sizeof(cmdUS)) {
		cmdLine = readRemoteUnicodeString(h, cmdUS)
	}

	return exePath, cwd, cmdLine
}

func queryImagePath(h windows.Handle) string {
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil && size > 0 {
		return windows.UTF16ToString(buf[:size])
	}
	return ""
}

func readRemoteMem(h windows.Handle, addr uintptr, dst unsafe.Pointer, size uintptr) bool {
	var read uintptr
	err := windows.ReadProcessMemory(h, addr, (*byte)(dst), size, &read)
	return err == nil && read == size
}

func readRemoteUnicodeString(h windows.Handle, us unicodeString) string {
	if us.Length == 0 || us.Buffer == 0 || us.Length > 32768 {
		return ""
	}
	byteLen := int(us.Length)
	buf := make([]byte, byteLen)
	var read uintptr
	if err := windows.ReadProcessMemory(h, us.Buffer, &buf[0], uintptr(byteLen), &read); err != nil || read == 0 {
		return ""
	}
	u16 := make([]uint16, int(read)/2)
	for i := range u16 {
		u16[i] = uint16(buf[i*2]) | (uint16(buf[i*2+1]) << 8)
	}
	return strings.TrimSpace(string(utf16.Decode(u16)))
}

// HostMemoryMB returns total and used physical memory of this Windows host in MB.
func HostMemoryMB() (totalMB float64, usedMB float64) {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	ret, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if ret == 0 {
		return 0, 0
	}
	total := float64(ms.TotalPhys) / (1024 * 1024)
	used := float64(ms.TotalPhys-ms.AvailPhys) / (1024 * 1024)
	return round1(total), round1(used)
}

// KillProcessTree terminates a PID and its descendant process tree safely.
func KillProcessTree(pid uint32) error {
	if pid == 0 {
		return fmt.Errorf("invalid pid")
	}
	// Use taskkill /PID <pid> /T /F so any orphaned external dev tree dies cleanly
	cmd := exec.Command("taskkill", "/PID", fmt.Sprintf("%d", pid), "/T", "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		// Fallback to direct Win32 TerminateProcess
		h, openErr := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
		if openErr != nil {
			return fmt.Errorf("kill pid %d failed: %v (%s)", pid, err, strings.TrimSpace(string(out)))
		}
		defer windows.CloseHandle(h)
		return windows.TerminateProcess(h, 1)
	}
	return nil
}

// OpenFolder opens a directory in Windows Explorer.
func OpenFolder(dir string) error {
	if dir == "" {
		return fmt.Errorf("empty directory")
	}
	clean := filepath.Clean(dir)
	cmd := exec.Command("explorer.exe", clean)
	return cmd.Start()
}

// IsSystemNoiseProcess classifies Windows core OS, security, and kernel infrastructure listeners
// so they collapse into the System section while keeping user localhost apps visible.
func IsSystemNoiseProcess(procName, exePath string, port int) bool {
	lower := strings.ToLower(procName)
	noiseNames := map[string]bool{
		"system":            true,
		"svchost.exe":       true,
		"lsass.exe":         true,
		"services.exe":      true,
		"wininit.exe":       true,
		"spoolsv.exe":       true,
		"searchindexer.exe": true,
		"dashost.exe":       true,
		"msdtc.exe":         true,
		"wlanext.exe":       true,
		"iphlpsvc":          true,
		"registry":          true,
		"idle":              true,
		"msiexec.exe":       true,
		"vmms.exe":          true,
		"hipsdaemon.exe":    true,
		"hipsmain.exe":      true,
		"msmpeng.exe":       true,
		"wslrelay.exe":      false,
	}
	if isNoise, exists := noiseNames[lower]; exists {
		return isNoise
	}
	// Well-known Windows RPC/SMB/NetBIOS/DNS/Hyper-V infrastructure ports
	if port == 53 || port == 135 || port == 139 || port == 445 || port == 2179 || port == 5040 || port == 5357 || port == 7680 {
		return true
	}
	// Windows System32 / SysWOW64 OS infrastructure binaries
	lowerExe := strings.ToLower(exePath)
	if strings.Contains(lowerExe, `\windows\system32\`) || strings.Contains(lowerExe, `\windows\syswow64\`) {
		return true
	}
	return false
}
