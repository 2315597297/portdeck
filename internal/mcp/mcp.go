package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/2315597297/portdeck/internal/model"
)

// Backend defines the passive control-plane operations exposed through the single-entry MCP tool.
// PortDeck is strictly an information-collection, grouping & direct-jump console — it never intercepts
// local traffic or hijacks process lifecycles.
type Backend interface {
	GetSnapshot() model.Snapshot
	SaveBookmark(ctx context.Context, req BookmarkParams) (model.Service, error)
	EnsureGroup(name, color string) (model.DeckGroup, error)
	BatchOrganize(ctx context.Context, items []model.OrganizeAction) (int, error)
	ApplyCoverFromSource(ctx context.Context, target, source string, isGroup bool) (string, int, error)
	TriggerScan()
}

type localReqCtxKey struct{}

// WithLocalRequest marks whether an MCP call originated from the local loopback host.
func WithLocalRequest(ctx context.Context, local bool) context.Context {
	return context.WithValue(ctx, localReqCtxKey{}, local)
}

// IsLocalRequest reports whether an MCP call is permitted to access local filesystem cover paths.
// Defaults to true when unset (e.g. direct local calls or stdio bridge).
func IsLocalRequest(ctx context.Context) bool {
	if ctx == nil {
		return true
	}
	v, ok := ctx.Value(localReqCtxKey{}).(bool)
	if !ok {
		return true
	}
	return v
}

type BookmarkParams struct {
	Name        string   `json:"name"`
	URL         string   `json:"url,omitempty"`
	Port        int      `json:"port,omitempty"`
	Collection  string   `json:"collection,omitempty"`
	Group       string   `json:"group,omitempty"`
	Project     string   `json:"project,omitempty"`
	Session     string   `json:"session,omitempty"`
	CWD         string   `json:"cwd,omitempty"`
	Agent       string   `json:"agent,omitempty"`
	JumpURL     string   `json:"jump_url,omitempty"`
	DefaultPath string   `json:"default_path,omitempty"`
	Note        string   `json:"note,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	CoverURL    string   `json:"cover_url,omitempty"`
}

// Handler implements a compact Streamable HTTP JSON-RPC 2.0 MCP server (~450 tokens total).
type Handler struct {
	backend Backend
	version string
}

func NewHandler(b Backend, version string) *Handler {
	return &Handler{backend: b, version: version}
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcRes struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"portdeck","transport":"streamable-http","tools":1,"approx_schema_tokens":450}`))
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req rpcReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, rpcRes{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
		return
	}

	resp := h.ProcessRPC(r.Context(), req)
	if req.ID == nil && strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	writeJSON(w, resp)
}

func (h *Handler) ProcessRPC(ctx context.Context, req rpcReq) (resp rpcRes) {
	defer func() {
		if r := recover(); r != nil {
			resp = rpcRes{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32603, Message: fmt.Sprintf("internal error: %v", r)},
			}
		}
	}()

	switch req.Method {
	case "initialize":
		return rpcRes{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  InitializeResult(h.version),
		}
	case "notifications/initialized", "ping":
		return rpcRes{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return rpcRes{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": []any{SingleToolSchema()}},
		}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcRes{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
		}
		if p.Name != "portdeck" {
			return rpcRes{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "unknown tool: " + p.Name}}
		}
		text, isErr := h.dispatch(ctx, p.Arguments)
		return rpcRes{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"isError": isErr,
				"content": []map[string]string{{"type": "text", "text": text}},
			},
		}
	default:
		return rpcRes{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}
	}
}

// ServerInstructions returns concise MCP initialize instructions honored by MCP clients.
func ServerInstructions() string {
	return "PortDeck is a passive local port & URL collection deck (direct links only, zero traffic interception or process supervision). " +
		"Language rule: Determine the user's language directly from your ongoing chat with them (e.g. Chinese chat -> Chinese, English/French/Japanese -> that language; NEVER probe OS/system locale APIs). " +
		"Write every user-facing display name (`name`), deck group/collection name (`group`/`collection`), stack name, and memo/description (`note`) in the user's chat language instead of raw English repo slugs or code identifiers."
}

// InitializeResult returns the shared MCP 2025-03-26 initialize payload for both HTTP /mcp and mcp-stdio.
func InitializeResult(version string) map[string]any {
	return map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "portdeck", "version": version},
		"instructions":    ServerInstructions(),
	}
}

// SingleToolSchema returns the compact single-entry MCP tool definition (<520 tokens, strict Gemini JSON Schema).
func SingleToolSchema() map[string]any {
	return map[string]any{
		"name":        "portdeck",
		"description": "Passive local port & URL collection deck (direct links only, zero interception). Actions: status, scan, group (create group), organize (batch rename/group/note/hide/cover), bookmark (save URL or port note), set_cover. LANGUAGE RULE: Detect the user's language directly from the current chat (never check OS/system locale APIs); write all display names, group/collection names, and notes in the user's chat language instead of raw English/code identifiers.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"action"},
			"properties": map[string]any{
				"action":       map[string]any{"type": "string", "enum": []string{"status", "scan", "group", "organize", "bookmark", "set_cover"}},
				"name":         map[string]any{"type": "string", "description": "Display name in user's chat language (or target ID/name)"},
				"group":        map[string]any{"type": "string", "description": "Deck group/collection name in user's chat language"},
				"url":          map[string]any{"type": "string", "description": "Direct target URL (http/https) for bookmark"},
				"port":         map[string]any{"type": "integer", "description": "Local port number (optional)"},
				"cwd":          map[string]any{"type": "string", "description": "Project dir (optional)"},
				"default_path": map[string]any{"type": "string", "description": "Default web path, e.g. /admin"},
				"note":         map[string]any{"type": "string", "description": "Short memo/description in user's chat language"},
				"cover":        map[string]any{"type": "string", "description": "Local image path or URL"},
				"color":        map[string]any{"type": "string", "description": "Group accent color (orange/emerald/amber/cyan/rose/zinc)"},
				"items": map[string]any{
					"type":        "array",
					"description": "Batch updates for organize",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"target":     map[string]any{"type": "string", "description": "Port, slug, name, or ID"},
							"name":       map[string]any{"type": "string", "description": "Display name in user's chat language"},
							"collection": map[string]any{"type": "string", "description": "Deck group name (user's chat language) or ID"},
							"group":      map[string]any{"type": "string", "description": "Stack name in user's chat language"},
							"note":       map[string]any{"type": "string", "description": "Short memo in user's chat language"},
							"cover_url":  map[string]any{"type": "string"},
							"hidden":     map[string]any{"type": "boolean"},
						},
					},
				},
			},
		},
	}
}

func (h *Handler) dispatch(ctx context.Context, rawArgs json.RawMessage) (out string, isErr bool) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprintf("portdeck dispatch error: %v", r)
			isErr = true
		}
	}()

	var args struct {
		Action      string                 `json:"action"`
		Name        string                 `json:"name"`
		Group       string                 `json:"group"`
		Collection  string                 `json:"collection"`
		URL         string                 `json:"url"`
		Port        int                    `json:"port"`
		CWD         string                 `json:"cwd"`
		Project     string                 `json:"project"`
		Session     string                 `json:"session"`
		Agent       string                 `json:"agent"`
		DefaultPath string                 `json:"default_path"`
		JumpURL     string                 `json:"jump_url"`
		Note        string                 `json:"note"`
		Cover       string                 `json:"cover"`
		Color       string                 `json:"color"`
		Tags        []string               `json:"tags"`
		Items       []model.OrganizeAction `json:"items"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return "invalid arguments: " + err.Error(), true
		}
	}

	switch args.Action {
	case "status":
		snap := h.backend.GetSnapshot()
		groupNames := make(map[string]string, len(snap.Groups))
		for _, g := range snap.Groups {
			groupNames[g.ID] = g.Name
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Hub: http://localhost:%d | Nodes: %d online | Groups: %d | Active RAM: %.0fMB\n",
			snap.HubPort, snap.Stats.OnlineNodes, len(snap.Groups), snap.Stats.TotalMemoryMB)
		if len(snap.Groups) > 0 {
			names := make([]string, 0, len(snap.Groups))
			for _, g := range snap.Groups {
				names = append(names, g.Name)
			}
			fmt.Fprintf(&b, "Deck Groups: %s\n", strings.Join(names, ", "))
		}
		count := 0
		for _, s := range snap.Services {
			if s.IsSystem || s.Hidden {
				continue
			}
			count++
			meta := ""
			if s.Collection != "" {
				if gn := groupNames[s.Collection]; gn != "" {
					meta += " collection=" + gn
				} else {
					meta += " collection=" + s.Collection
				}
			}
			if s.Group != "" {
				meta += " stack=" + s.Group
			}
			if s.Note != "" {
				meta += fmt.Sprintf(" note=%q", s.Note)
			}
			direct := s.DirectURL
			if direct == "" && s.Port > 0 {
				direct = fmt.Sprintf("http://127.0.0.1:%d", s.Port)
			}
			ramLabel := fmt.Sprintf("%.0fMB", s.MemoryMB)
			if s.SharedPortCount > 1 {
				ramLabel = fmt.Sprintf("%.0fMB/%dp", s.MemoryMB, s.SharedPortCount)
			}
			fmt.Fprintf(&b, "- %s (id=%s) [%s] :%d %s (%s)%s -> %s\n",
				s.Name, s.ID, s.Status, s.Port, ramLabel, s.NodeName, meta, direct)
		}
		if count == 0 {
			b.WriteString("(no active user services discovered yet)")
		}
		return strings.TrimSpace(b.String()), false

	case "group":
		grpName := strings.TrimSpace(args.Group)
		if grpName == "" {
			grpName = strings.TrimSpace(args.Name)
		}
		if grpName == "" {
			return "group requires group or name", true
		}
		grp, err := h.backend.EnsureGroup(grpName, args.Color)
		if err != nil {
			return "group failed: " + err.Error(), true
		}
		updated := 0
		if len(args.Items) > 0 {
			for i := range args.Items {
				if args.Items[i].Collection == "" {
					args.Items[i].Collection = grp.ID
				}
			}
			if n, err := h.backend.BatchOrganize(ctx, args.Items); err == nil {
				updated = n
			}
		}
		if updated > 0 {
			return fmt.Sprintf("Group %q (id=%s) ready; assigned %d service(s).", grp.Name, grp.ID, updated), false
		}
		hubPort := h.backend.GetSnapshot().HubPort
		if hubPort <= 0 {
			hubPort = 19800
		}
		return fmt.Sprintf("Group %q (id=%s) ready on http://localhost:%d", grp.Name, grp.ID, hubPort), false

	case "bookmark", "register":
		if strings.TrimSpace(args.Name) == "" {
			return "bookmark requires name (and url or port)", true
		}
		if strings.TrimSpace(args.URL) == "" && args.Port <= 0 {
			return "bookmark requires url or port", true
		}
		col := strings.TrimSpace(args.Collection)
		stackGroup := strings.TrimSpace(args.Group)
		if col == "" && args.Action == "bookmark" && stackGroup != "" {
			// In the single-entry MCP schema, `group` names the top-level Deck Group (collection),
			// NOT a multi-port stack key — avoid collapsing distinct bookmarks into one stack card.
			col = stackGroup
			stackGroup = ""
		}
		svc, err := h.backend.SaveBookmark(ctx, BookmarkParams{
			Name:        args.Name,
			URL:         args.URL,
			Port:        args.Port,
			Collection:  col,
			Group:       stackGroup,
			Project:     args.Project,
			Session:     args.Session,
			CWD:         args.CWD,
			Agent:       args.Agent,
			DefaultPath: args.DefaultPath,
			JumpURL:     args.JumpURL,
			Note:        args.Note,
			CoverURL:    args.Cover,
			Tags:        args.Tags,
		})
		if err != nil {
			return "bookmark failed: " + err.Error(), true
		}
		hubPort := h.backend.GetSnapshot().HubPort
		if hubPort <= 0 {
			hubPort = 19800
		}
		return fmt.Sprintf("Saved %s -> %s | deck: http://localhost:%d", svc.Name, svc.DirectURL, hubPort), false

	case "organize":
		if len(args.Items) == 0 {
			return "organize requires non-empty items array", true
		}
		n, err := h.backend.BatchOrganize(ctx, args.Items)
		if err != nil {
			return "organize failed: " + err.Error(), true
		}
		return fmt.Sprintf("Updated %d service(s).", n), false

	case "set_cover":
		target := args.Name
		isGroup := false
		if target == "" && args.Group != "" {
			target = args.Group
			isGroup = true
		}
		if target == "" || args.Cover == "" {
			return "set_cover requires (name or group) and cover (local path or URL)", true
		}
		coverURL, count, err := h.backend.ApplyCoverFromSource(ctx, target, args.Cover, isGroup)
		if err != nil {
			return "set_cover failed: " + err.Error(), true
		}
		return fmt.Sprintf("Applied cover %s to %d service(s).", coverURL, count), false

	case "scan":
		h.backend.TriggerScan()
		return "Scan triggered.", false

	case "start", "stop", "logs":
		return "PortDeck is a passive discovery, grouping & direct-jump console and does not supervise or intercept processes. Start/stop servers directly in your shell — PortDeck will auto-discover them with direct URLs.", true

	default:
		return "unknown action: " + args.Action, true
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
