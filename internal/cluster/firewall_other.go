//go:build !windows

package cluster

// FirewallStatus reports whether the host firewall is blocking inbound LAN connections.
type FirewallStatus struct {
	Blocked bool   `json:"blocked"`
	Code    string `json:"code,omitempty"`
	Reason  string `json:"reason,omitempty"`
	FixCmd  string `json:"fix_cmd,omitempty"`
}

func CheckHostFirewall(port int) FirewallStatus {
	return FirewallStatus{Blocked: false}
}

func BuildFirewallFixCommand(port int) string {
	return ""
}

func PromptFirewallAllow(port int) error {
	return nil
}
