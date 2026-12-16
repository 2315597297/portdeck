//go:build windows

package cluster

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modShell32       = windows.NewLazySystemDLL("shell32.dll")
	procShellExecute = modShell32.NewProc("ShellExecuteW")
	// GBK (CP936) byte sequences for Chinese Windows netsh.exe output ("允许" / "阻止")
	gbkAllow = []byte{0xd4, 0xca, 0xd0, 0xed}
	gbkBlock = []byte{0xd7, 0xe8, 0xd6, 0xb9}
)

func containsFirewallAllow(out []byte) bool {
	lower := strings.ToLower(string(out))
	return strings.Contains(lower, "allow") || strings.Contains(lower, "允许") || bytes.Contains(out, gbkAllow)
}

func containsFirewallBlock(out []byte) bool {
	lower := strings.ToLower(string(out))
	return strings.Contains(lower, "block") || strings.Contains(lower, "阻止") || bytes.Contains(out, gbkBlock)
}

// FirewallStatus reports whether Windows Firewall is currently blocking inbound LAN access to PortDeck.
type FirewallStatus struct {
	Blocked bool   `json:"blocked"`
	Code    string `json:"code,omitempty"`
	Reason  string `json:"reason,omitempty"`
	FixCmd  string `json:"fix_cmd,omitempty"`
}

// CheckHostFirewall inspects Windows Firewall rules via netsh.exe (read-only, zero elevation, zero PowerShell).
func CheckHostFirewall(port int) FirewallStatus {
	fixCmd := BuildFirewallFixCommand(port)

	// Check for auto-generated Block inbound rule on portdeck.exe
	blkCmd := exec.Command("netsh.exe", "advfirewall", "firewall", "show", "rule", "name=portdeck.exe", "dir=in")
	blkCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := blkCmd.Output(); err == nil {
		if containsFirewallBlock(out) || !containsFirewallAllow(out) {
			return FirewallStatus{
				Blocked: true,
				Code:    "block_rule",
				Reason:  fmt.Sprintf("Windows Firewall has an auto-generated inbound block rule for portdeck.exe blocking LAN access on port %d.", port),
				FixCmd:  fixCmd,
			}
		}
	}

	// Check if our explicit Allow rule exists (exit code 0 means rule matched)
	allowCmd := exec.Command("netsh.exe", "advfirewall", "firewall", "show", "rule", "name=PortDeck Hub LAN", "dir=in")
	allowCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := allowCmd.Output(); err == nil {
		if containsFirewallAllow(out) || !containsFirewallBlock(out) {
			return FirewallStatus{Blocked: false, FixCmd: fixCmd}
		}
	}

	return FirewallStatus{
		Blocked: true,
		Code:    "missing_allow",
		Reason:  fmt.Sprintf("Windows Firewall has not allowed inbound LAN connections on port %d yet.", port),
		FixCmd:  fixCmd,
	}
}

// BuildFirewallFixCommand returns a clean admin netsh command (no PowerShell needed).
func BuildFirewallFixCommand(port int) string {
	return fmt.Sprintf(
		`netsh advfirewall firewall delete rule name="portdeck.exe" dir=in & netsh advfirewall firewall delete rule name="PortDeck Hub LAN" dir=in & netsh advfirewall firewall add rule name="PortDeck Hub LAN" dir=in action=allow protocol=TCP localport=%d profile=any`,
		port,
	)
}

// PromptFirewallAllow uses the standard Windows ShellExecuteW("runas") UAC prompt to run netsh advfirewall.
func PromptFirewallAllow(port int) error {
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString("cmd.exe")
	args, _ := syscall.UTF16PtrFromString("/c " + BuildFirewallFixCommand(port))
	ret, _, err := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(args)),
		0,
		1, // SW_SHOWNORMAL
	)
	if ret <= 32 {
		return fmt.Errorf("UAC elevation declined or failed: %v", err)
	}
	return nil
}
