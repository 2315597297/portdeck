package model

import "time"

// ServiceMode describes how PortDeck tracks a service.
type ServiceMode string

const (
	ModeBookmark   ServiceMode = "bookmark"   // Pure URL or local service shortcut saved by user/AI
	ModeManaged    ServiceMode = "managed"    // Legacy persisted record (treated passively, never intercepted)
	ModeRegistered ServiceMode = "registered" // Legacy announced record (treated passively, direct jump only)
	ModeDiscovered ServiceMode = "discovered" // Auto-discovered via OS TCP table scan
)

// ServiceStatus represents the runtime lifecycle state.
type ServiceStatus string

const (
	StatusRunning  ServiceStatus = "running"
	StatusSleeping ServiceStatus = "sleeping" // Reserved for legacy/remote status display
	StatusStarting ServiceStatus = "starting"
	StatusStopped  ServiceStatus = "stopped"
	StatusError    ServiceStatus = "error"
)

// ProcessNode captures a single process in a service's process tree.
type ProcessNode struct {
	PID       uint32  `json:"pid"`
	PPID      uint32  `json:"ppid"`
	Name      string  `json:"name"`
	MemoryMB  float64 `json:"memory_mb"`
	PrivateMB float64 `json:"private_mb,omitempty"`
	Command   string  `json:"command,omitempty"`
}

// MemorySample stores a lightweight history tick for the inspector sparkline.
type MemorySample struct {
	Timestamp int64   `json:"ts"`
	MemoryMB  float64 `json:"mb"`
}

// Service represents a unified service card (bookmarked, saved, or auto-discovered).
type Service struct {
	ID       string        `json:"id"`
	Slug     string        `json:"slug"`
	Name     string        `json:"name"`
	NodeID   string        `json:"node_id"`
	NodeName string        `json:"node_name"`
	Mode     ServiceMode   `json:"mode"`
	Status   ServiceStatus `json:"status"`
	IsSystem bool          `json:"is_system"`
	Pinned   bool          `json:"pinned"`
	Hidden   bool          `json:"hidden"`

	// Networking & Routing
	Port            int    `json:"port"`
	BindAddr        string `json:"bind_addr,omitempty"`
	Protocol        string `json:"protocol"` // http, tcp
	IsHTTP          bool   `json:"is_http"`
	HasWebUI        bool   `json:"has_web_ui"`
	LaunchKind      string `json:"launch_kind,omitempty"` // web, desktop_app, api, tcp
	PortRole        string `json:"port_role,omitempty"`
	DefaultPath     string `json:"default_path,omitempty"`
	TargetURL       string `json:"target_url,omitempty"`
	DirectURL       string `json:"direct_url,omitempty"`
	PageTitle       string `json:"page_title,omitempty"`
	PageDescription string `json:"page_description,omitempty"`
	FaviconURL      string `json:"favicon_url,omitempty"`
	IconURL         string `json:"icon_url,omitempty"`

	// Project, Session & Grouping Metadata
	Collection      string   `json:"collection,omitempty"` // User-defined deck group ID (top-level grouping)
	SortOrder       int      `json:"sort_order,omitempty"`
	Group           string   `json:"group,omitempty"`
	AutoGroup       string   `json:"auto_group,omitempty"`
	AutoGroupReason string   `json:"auto_group_reason,omitempty"` // custom, same_app, same_project, same_process
	Project         string   `json:"project,omitempty"`
	Session         string   `json:"session,omitempty"`
	Agent           string   `json:"agent,omitempty"`
	JumpURL         string   `json:"jump_url,omitempty"`
	CWD             string   `json:"cwd,omitempty"`
	ExePath         string   `json:"exe_path,omitempty"`
	GitBranch       string   `json:"git_branch,omitempty"`
	IsWorktree      bool     `json:"is_worktree,omitempty"`
	Framework       string   `json:"framework,omitempty"`
	AppKind         string   `json:"app_kind,omitempty"` // vite, next, fastapi, openclaw, ollama, comfyui, go, etc.
	Tags            []string `json:"tags,omitempty"`
	Note            string   `json:"note,omitempty"`

	// Visual Customization
	CoverURL    string `json:"cover_url,omitempty"`
	CoverPreset string `json:"cover_preset,omitempty"`
	AccentColor string `json:"accent_color,omitempty"`

	// Optional Command Hint (used to disambiguate multi-bind listeners across restarts)
	Command string `json:"command,omitempty"`

	// Process & Resource Telemetry (exclusive process-tree RAM, stopping at child listeners)
	PID             uint32         `json:"pid,omitempty"`
	ProcessName     string         `json:"process_name,omitempty"`
	CommandLine     string         `json:"command_line,omitempty"`
	MemoryMB        float64        `json:"memory_mb"`
	ProcessCount    int            `json:"process_count"`
	SharedPortCount int            `json:"shared_port_count,omitempty"`
	ProcessTree     []ProcessNode  `json:"process_tree,omitempty"`
	MemoryHistory   []MemorySample `json:"memory_history,omitempty"`

	// Uptime & Idle Signals
	StartedAt    *time.Time `json:"started_at,omitempty"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	TotalUptimeS int64      `json:"total_uptime_s"`
	IdleSeconds  int64      `json:"idle_seconds"`
	LastError    string     `json:"last_error,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Node represents a physical or virtual machine in the PortDeck cluster.
type Node struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	OS            string    `json:"os"`
	Arch          string    `json:"arch"`
	Role          string    `json:"role"` // hub, agent
	Address       string    `json:"address,omitempty"`
	Online        bool      `json:"online"`
	IsLocal       bool      `json:"is_local"`
	TotalMemoryMB float64   `json:"total_memory_mb,omitempty"`
	UsedMemoryMB  float64   `json:"used_memory_mb,omitempty"`
	ServiceCount  int       `json:"service_count"`
	TotalSvcRAMMB float64   `json:"total_svc_ram_mb"`
	LastSeenAt    time.Time `json:"last_seen_at"`
	Version       string    `json:"version"`
}

// UIThemeInfo describes an available UI theme (built-in or hot-swapped external folder).
type UIThemeInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Source      string `json:"source"` // builtin, external
	Path        string `json:"path,omitempty"`
	Description string `json:"description,omitempty"`
}

// JoinToken is a short-lived one-time pairing credential for adding a remote machine.
type JoinToken struct {
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
	Label     string    `json:"label,omitempty"`
}

// DeckGroup represents a user-defined top-level collection/group of project cards on the deck.
type DeckGroup struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color,omitempty"` // orange, emerald, amber, rose, cyan, zinc
	Collapsed bool      `json:"collapsed,omitempty"`
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"created_at"`
}

// Snapshot is the canonical state tree emitted over GET /api/v1/snapshot and SSE.
type Snapshot struct {
	Version      string        `json:"version"`
	HubPort      int           `json:"hub_port"`
	HubHost      string        `json:"hub_host"`
	ActiveUI     string        `json:"active_ui"`
	AvailableUIs []UIThemeInfo `json:"available_uis"`
	Nodes        []Node        `json:"nodes"`
	Services     []Service     `json:"services"`
	Groups       []DeckGroup   `json:"groups"`
	CardOrder    []string      `json:"card_order,omitempty"`
	Stats        ClusterStats  `json:"stats"`
	Timestamp    time.Time     `json:"timestamp"`
}

// ClusterStats summarizes high-level counts and total RAM across nodes.
type ClusterStats struct {
	TotalServices      int     `json:"total_services"`
	RunningServices    int     `json:"running_services"`
	SleepingServices   int     `json:"sleeping_services"`
	ManagedServices    int     `json:"managed_services"`
	DiscoveredServices int     `json:"discovered_services"`
	SystemServices     int     `json:"system_services"`
	TotalMemoryMB      float64 `json:"total_memory_mb"`
	HeavyIdleCount     int     `json:"heavy_idle_count"`
	OnlineNodes        int     `json:"online_nodes"`
}

// PersistedRecord holds user/AI-defined service metadata & customizations saved to disk.
type PersistedRecord struct {
	ID           string      `json:"id"`
	Slug         string      `json:"slug"`
	Name         string      `json:"name"`
	NodeID       string      `json:"node_id"`
	Mode         ServiceMode `json:"mode"`
	Port         int         `json:"port"`
	MatchKey     string      `json:"match_key,omitempty"` // e.g. "port:5173" or "cwd:..." for matching discovered services across restarts
	TargetURL    string      `json:"target_url,omitempty"`
	DefaultPath  string      `json:"default_path,omitempty"`
	Collection   string      `json:"collection,omitempty"` // DeckGroup.ID
	SortOrder    int         `json:"sort_order,omitempty"`
	Group        string      `json:"group,omitempty"`
	AutoGroup    string      `json:"auto_group,omitempty"`
	Project      string      `json:"project,omitempty"`
	Session      string      `json:"session,omitempty"`
	Agent        string      `json:"agent,omitempty"`
	JumpURL      string      `json:"jump_url,omitempty"`
	CWD          string      `json:"cwd,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	Note         string      `json:"note,omitempty"`
	CoverURL     string      `json:"cover_url,omitempty"`
	CoverPreset  string      `json:"cover_preset,omitempty"`
	AccentColor  string      `json:"accent_color,omitempty"`
	Command      string      `json:"command,omitempty"`
	Pinned       bool        `json:"pinned,omitempty"`
	Hidden       bool        `json:"hidden,omitempty"`
	TotalUptimeS int64       `json:"total_uptime_s,omitempty"`
	LastActiveAt *time.Time  `json:"last_active_at,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// PairedNode stores persistent credentials for an authenticated remote Agent machine.
type PairedNode struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Secret   string    `json:"secret"`
	OS       string    `json:"os"`
	Arch     string    `json:"arch"`
	PairedAt time.Time `json:"paired_at"`
}

// OrganizeAction describes a batch metadata update applied to a service card (via REST API or MCP).
type OrganizeAction struct {
	Target          string `json:"target"` // service ID, slug, name, or port
	Name            string `json:"name,omitempty"`
	Group           string `json:"group,omitempty"`
	ClearGroup      bool   `json:"clear_group,omitempty"`
	Collection      string `json:"collection,omitempty"`       // Deck group ID or name
	ClearCollection bool   `json:"clear_collection,omitempty"` // Remove from deck group
	Project         string `json:"project,omitempty"`
	Session         string `json:"session,omitempty"`
	Note            string `json:"note,omitempty"`
	CoverURL        string `json:"cover_url,omitempty"`
	CoverPreset     string `json:"cover_preset,omitempty"`
	AccentColor     string `json:"accent_color,omitempty"`
	Pinned          *bool  `json:"pinned,omitempty"`
	Hidden          *bool  `json:"hidden,omitempty"`
}

// StoreData is the root JSON persisted to ~/.portdeck/state.json.
type StoreData struct {
	NodeID      string                     `json:"node_id"`
	ActiveUI    string                     `json:"active_ui"`
	Groups      []DeckGroup                `json:"groups,omitempty"`
	CardOrder   []string                   `json:"card_order,omitempty"`
	Records     map[string]PersistedRecord `json:"records"`
	PairedNodes map[string]PairedNode      `json:"paired_nodes"`
}
