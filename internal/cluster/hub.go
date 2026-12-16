package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/store"
	"github.com/gorilla/websocket"
)

// Envelope is the JSON message frame exchanged between Hub and remote Agents over WebSocket.
type Envelope struct {
	Type    string          `json:"type"`         // hello, paired, snapshot, rpc_req, rpc_res, ping, pong
	ID      string          `json:"id,omitempty"` // correlation ID for RPC
	NodeID  string          `json:"node_id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type HelloPayload struct {
	JoinToken string `json:"join_token,omitempty"`
	NodeID    string `json:"node_id,omitempty"`
	Secret    string `json:"secret,omitempty"`
	Name      string `json:"name"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Version   string `json:"version"`
}

type PairedPayload struct {
	NodeID string `json:"node_id"`
	Secret string `json:"secret"`
}

type AgentSnapshotPayload struct {
	Node     model.Node      `json:"node"`
	Services []model.Service `json:"services"`
}

type RPCRequest struct {
	Method string          `json:"method"` // control, scan
	Params json.RawMessage `json:"params,omitempty"`
}

type RPCResponse struct {
	OK     bool            `json:"ok"`
	Error  string          `json:"error,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
}

type agentConn struct {
	nodeID   string
	ws       *websocket.Conn
	writeMu  sync.Mutex
	node     model.Node
	services []model.Service
	pending  map[string]chan RPCResponse
	pendMu   sync.Mutex
}

func (a *agentConn) send(env Envelope) error {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	_ = a.ws.SetWriteDeadline(time.Now().Add(15 * time.Second))
	return a.ws.WriteJSON(env)
}

func (a *agentConn) call(ctx context.Context, method string, params any) (RPCResponse, error) {
	id := "rpc-" + store.RandomHex(6)
	rawParams, _ := json.Marshal(params)
	rawReq, _ := json.Marshal(RPCRequest{Method: method, Params: rawParams})

	ch := make(chan RPCResponse, 1)
	a.pendMu.Lock()
	a.pending[id] = ch
	a.pendMu.Unlock()
	defer func() {
		a.pendMu.Lock()
		delete(a.pending, id)
		a.pendMu.Unlock()
	}()

	if err := a.send(Envelope{Type: "rpc_req", ID: id, Payload: rawReq}); err != nil {
		return RPCResponse{}, err
	}

	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		return RPCResponse{}, ctx.Err()
	case <-time.After(20 * time.Second):
		return RPCResponse{}, fmt.Errorf("agent RPC %s timed out", method)
	}
}

// Hub manages paired remote machines, short-lived join tokens, and agent control RPCs.
type Hub struct {
	mu       sync.RWMutex
	store    *store.Store
	tokens   map[string]*model.JoinToken
	agents   map[string]*agentConn
	onChange func()
	upgrader websocket.Upgrader
}

func NewHub(st *store.Store, onChange func()) *Hub {
	return &Hub{
		store:    st,
		tokens:   make(map[string]*model.JoinToken),
		agents:   make(map[string]*agentConn),
		onChange: onChange,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// CreateJoinToken mints a short-lived one-time pairing token (10 min TTL).
func (h *Hub) CreateJoinToken(label string) model.JoinToken {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	// Prune expired tokens
	for k, t := range h.tokens {
		if now.After(t.ExpiresAt) || t.Used {
			delete(h.tokens, k)
		}
	}
	tok := &model.JoinToken{
		Token:     strings.ToUpper(store.RandomHex(3)), // 6-char human-friendly code e.g. A7F92C
		CreatedAt: now,
		ExpiresAt: now.Add(10 * time.Minute),
		Label:     label,
	}
	h.tokens[tok.Token] = tok
	return *tok
}

// ValidateJoinToken checks whether a pairing code is currently valid.
func (h *Hub) ValidateJoinToken(token string) (model.JoinToken, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	t, ok := h.tokens[strings.ToUpper(strings.TrimSpace(token))]
	if !ok || t.Used || time.Now().After(t.ExpiresAt) {
		return model.JoinToken{}, false
	}
	return *t, true
}

func (h *Hub) consumeJoinToken(token string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := strings.ToUpper(strings.TrimSpace(token))
	t, ok := h.tokens[key]
	if !ok || t.Used || time.Now().After(t.ExpiresAt) {
		return false
	}
	t.Used = true
	return true
}

// HandleAgentWS upgrades and serves an authenticated remote Agent WebSocket session.
func (h *Hub) HandleAgentWS(w http.ResponseWriter, r *http.Request) {
	ws, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	_ = ws.SetReadDeadline(time.Now().Add(15 * time.Second))
	var first Envelope
	if err := ws.ReadJSON(&first); err != nil || first.Type != "hello" {
		return
	}
	var hello HelloPayload
	if err := json.Unmarshal(first.Payload, &hello); err != nil {
		return
	}

	var nodeID, secret string
	if hello.JoinToken != "" {
		if !h.consumeJoinToken(hello.JoinToken) {
			_ = ws.WriteJSON(Envelope{Type: "error", Payload: json.RawMessage(`"invalid or expired join token"`)})
			return
		}
		nodeID = hello.NodeID
		if nodeID == "" {
			nodeID = "node-" + store.RandomHex(4)
		}
		secret = store.RandomHex(24)
		_ = h.store.UpsertPairedNode(model.PairedNode{
			ID:     nodeID,
			Name:   hello.Name,
			Secret: secret,
			OS:     hello.OS,
			Arch:   hello.Arch,
		})
		rawPaired, _ := json.Marshal(PairedPayload{NodeID: nodeID, Secret: secret})
		_ = ws.WriteJSON(Envelope{Type: "paired", NodeID: nodeID, Payload: rawPaired})
	} else if hello.NodeID != "" && hello.Secret != "" {
		paired, ok := h.store.GetPairedNode(hello.NodeID)
		if !ok || paired.Secret != hello.Secret {
			_ = ws.WriteJSON(Envelope{Type: "error", Payload: json.RawMessage(`"unauthorized node credentials"`)})
			return
		}
		nodeID = paired.ID
	} else {
		_ = ws.WriteJSON(Envelope{Type: "error", Payload: json.RawMessage(`"missing credentials"`)})
		return
	}

	hostIP, _, _ := net.SplitHostPort(r.RemoteAddr)
	conn := &agentConn{
		nodeID:  nodeID,
		ws:      ws,
		pending: make(map[string]chan RPCResponse),
		node: model.Node{
			ID:         nodeID,
			Name:       hello.Name,
			OS:         hello.OS,
			Arch:       hello.Arch,
			Role:       "agent",
			Address:    hostIP,
			Online:     true,
			IsLocal:    false,
			LastSeenAt: time.Now(),
			Version:    hello.Version,
		},
	}

	h.mu.Lock()
	if old, exists := h.agents[nodeID]; exists {
		_ = old.ws.Close()
	}
	h.agents[nodeID] = conn
	h.mu.Unlock()
	h.notify()

	defer func() {
		h.mu.Lock()
		if cur, ok := h.agents[nodeID]; ok && cur == conn {
			delete(h.agents, nodeID)
		}
		h.mu.Unlock()
		h.notify()
	}()

	_ = ws.SetReadDeadline(time.Time{})
	for {
		var env Envelope
		if err := ws.ReadJSON(&env); err != nil {
			return
		}
		switch env.Type {
		case "snapshot":
			var snap AgentSnapshotPayload
			if json.Unmarshal(env.Payload, &snap) == nil {
				snap.Node.ID = nodeID
				snap.Node.Role = "agent"
				snap.Node.Online = true
				snap.Node.IsLocal = false
				snap.Node.Address = hostIP
				snap.Node.LastSeenAt = time.Now()
				for i := range snap.Services {
					snap.Services[i].NodeID = nodeID
					snap.Services[i].NodeName = snap.Node.Name
				}
				h.mu.Lock()
				conn.node = snap.Node
				conn.services = snap.Services
				h.mu.Unlock()
				h.notify()
			}
		case "rpc_res":
			var res RPCResponse
			if json.Unmarshal(env.Payload, &res) == nil {
				conn.pendMu.Lock()
				ch, ok := conn.pending[env.ID]
				conn.pendMu.Unlock()
				if ok {
					select {
					case ch <- res:
					default:
					}
				}
			}
		case "ping":
			_ = conn.send(Envelope{Type: "pong"})
		}
	}
}

// RemoteNodesAndServices returns all connected (and offline paired) nodes plus live remote services.
func (h *Hub) RemoteNodesAndServices() ([]model.Node, []model.Service) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var nodes []model.Node
	var services []model.Service
	seen := make(map[string]bool)

	for id, conn := range h.agents {
		seen[id] = true
		nodes = append(nodes, conn.node)
		services = append(services, conn.services...)
	}

	// Include paired-but-offline nodes so users see their Mac mini even when asleep
	for _, p := range h.store.ListPairedNodes() {
		if seen[p.ID] {
			continue
		}
		nodes = append(nodes, model.Node{
			ID:         p.ID,
			Name:       p.Name,
			OS:         p.OS,
			Arch:       p.Arch,
			Role:       "agent",
			Online:     false,
			IsLocal:    false,
			LastSeenAt: p.PairedAt,
		})
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Online != nodes[j].Online {
			return nodes[i].Online
		}
		if nodes[i].Name != nodes[j].Name {
			return nodes[i].Name < nodes[j].Name
		}
		return nodes[i].ID < nodes[j].ID
	})
	return nodes, services
}

// CallNode executes an RPC method on a connected remote Agent.
func (h *Hub) CallNode(ctx context.Context, nodeID, method string, params any) (RPCResponse, error) {
	h.mu.RLock()
	conn, ok := h.agents[nodeID]
	h.mu.RUnlock()
	if !ok {
		return RPCResponse{}, fmt.Errorf("node %s is offline", nodeID)
	}
	return conn.call(ctx, method, params)
}

func (h *Hub) notify() {
	if h.onChange != nil {
		h.onChange()
	}
}

// LocalLANIPs returns non-loopback IPv4 LAN addresses prioritized for real LAN pairing (skips TUN 198.18.0.0/15 & APIPA).
func LocalLANIPs() []string {
	var primary []string
	var secondary []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		lower := strings.ToLower(iface.Name)
		if strings.Contains(lower, "vethernet") || strings.Contains(lower, "wsl") ||
			strings.Contains(lower, "docker") || strings.Contains(lower, "tun") ||
			strings.Contains(lower, "clash") || strings.Contains(lower, "mihomo") ||
			strings.Contains(lower, "meta") || strings.Contains(lower, "wintun") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			// Skip RFC 2544 benchmark / TUN fake-ip range 198.18.0.0/15
			if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
				continue
			}
			ipStr := ip4.String()
			// Prioritize classic RFC 1918 LAN addresses (192.168.x.x, 10.x.x.x, 172.16-31.x.x)
			if ip4[0] == 192 && ip4[1] == 168 {
				primary = append([]string{ipStr}, primary...)
			} else if ip4[0] == 10 || (ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) {
				primary = append(primary, ipStr)
			} else {
				// e.g. Tailscale 100.64.x.x or public LAN
				secondary = append(secondary, ipStr)
			}
		}
	}
	return append(primary, secondary...)
}
