package cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
	"github.com/2315597297/portdeck/internal/store"
	"github.com/gorilla/websocket"
)

type agentCredentials struct {
	HubURL string `json:"hub_url"`
	NodeID string `json:"node_id"`
	Secret string `json:"secret"`
	Name   string `json:"name"`
}

// RunAgent connects this machine to a remote PortDeck Hub, streams live discovered services, and handles control RPCs.
func RunAgent(ctx context.Context, hubURL, joinToken, nodeName, version string, st *store.Store) error {
	credPath := filepath.Join(st.BaseDir(), "agent.json")
	var creds agentCredentials
	if raw, err := os.ReadFile(credPath); err == nil {
		_ = json.Unmarshal(raw, &creds)
	}
	if hubURL != "" {
		creds.HubURL = strings.TrimRight(hubURL, "/")
	}
	if nodeName != "" {
		creds.Name = nodeName
	}
	if creds.Name == "" {
		if h, err := os.Hostname(); err == nil {
			creds.Name = h
		} else {
			creds.Name = "agent-" + runtime.GOOS
		}
	}
	if creds.HubURL == "" {
		return fmt.Errorf("missing --hub URL (e.g. http://192.168.1.10:19800)")
	}

	sc := scanner.New(0, 2500*time.Millisecond, nil)
	go sc.Start(ctx)

	wsURL, err := toWSURL(creds.HubURL)
	if err != nil {
		return err
	}

	backoff := 2 * time.Second
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		log.Printf("[portdeck-agent] connecting to %s as %q...", wsURL, creds.Name)
		ws, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
		if err != nil {
			log.Printf("[portdeck-agent] dial failed: %v (retrying in %v)", err, backoff)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}
			if backoff < 15*time.Second {
				backoff += 2 * time.Second
			}
			continue
		}
		backoff = 2 * time.Second

		// If an explicit --token was passed, always perform fresh pairing (supports re-pairing smoothly)
		if joinToken != "" {
			creds.NodeID = ""
			creds.Secret = ""
		}

		hello := HelloPayload{
			JoinToken: joinToken,
			NodeID:    creds.NodeID,
			Secret:    creds.Secret,
			Name:      creds.Name,
			OS:        runtime.GOOS,
			Arch:      runtime.GOARCH,
			Version:   version,
		}
		rawHello, _ := json.Marshal(hello)
		if err := ws.WriteJSON(Envelope{Type: "hello", Payload: rawHello}); err != nil {
			_ = ws.Close()
			continue
		}

		// Consume joinToken after pairing
		if creds.NodeID == "" && joinToken != "" {
			var resp Envelope
			if err := ws.ReadJSON(&resp); err != nil {
				_ = ws.Close()
				continue
			}
			if resp.Type == "error" {
				_ = ws.Close()
				return fmt.Errorf("hub rejected pairing: %s", string(resp.Payload))
			}
			if resp.Type == "paired" {
				var p PairedPayload
				if json.Unmarshal(resp.Payload, &p) == nil {
					creds.NodeID = p.NodeID
					creds.Secret = p.Secret
					joinToken = ""
					rawCreds, _ := json.MarshalIndent(creds, "", "  ")
					_ = os.WriteFile(credPath, rawCreds, 0o600)
					log.Printf("[portdeck-agent] paired successfully! Node ID: %s", creds.NodeID)
				}
			}
		}

		// Run bidirectional session
		runAgentSession(ctx, ws, creds, version, sc)
		_ = ws.Close()
	}
}

func runAgentSession(ctx context.Context, ws *websocket.Conn, creds agentCredentials, version string, sc *scanner.Scanner) {
	sessCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sendCh := make(chan Envelope, 16)
	go func() {
		for {
			select {
			case <-sessCtx.Done():
				return
			case env := <-sendCh:
				_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := ws.WriteJSON(env); err != nil {
					cancel()
					return
				}
			}
		}
	}()

	pushSnapshot := func() {
		discovered := sc.Snapshot()
		totalRAM, usedRAM := scanner.HostMemoryMB()
		var svcs []model.Service
		var totalSvcRAM float64
		seenPIDs := make(map[uint32]bool)
		for _, d := range discovered {
			name := d.Fingerprint.SuggestedName
			slug := store.Slugify(name)
			if slug == "" {
				slug = fmt.Sprintf("port-%d", d.Port)
			}
			if !d.IsSystem && (d.PID == 0 || !seenPIDs[d.PID]) {
				if d.PID > 0 {
					seenPIDs[d.PID] = true
				}
				totalSvcRAM += d.MemoryMB
			}
			svcs = append(svcs, model.Service{
				ID:              fmt.Sprintf("%s-p%d", creds.NodeID, d.Port),
				Slug:            slug,
				Name:            name,
				NodeID:          creds.NodeID,
				NodeName:        creds.Name,
				Mode:            model.ModeDiscovered,
				Status:          model.StatusRunning,
				IsSystem:        d.IsSystem,
				Port:            d.Port,
				BindAddr:        d.BindAddr,
				Protocol:        "http",
				IsHTTP:          d.IsHTTP,
				HasWebUI:        d.HasWebUI,
				LaunchKind:      d.LaunchKind,
				PortRole:        d.PortRole,
				DirectURL:       fmt.Sprintf("http://%s:%d", scanner.ConnectHost(d.BindAddr), d.Port),
				PageTitle:       d.PageTitle,
				PageDescription: d.PageDescription,
				AutoGroup:       d.AutoGroup,
				AutoGroupReason: d.AutoGroupReason,
				Project:         d.Fingerprint.Project,
				CWD:             d.CWD,
				ExePath:         d.ExePath,
				GitBranch:       d.Fingerprint.GitBranch,
				IsWorktree:      d.Fingerprint.IsWorktree,
				Framework:       d.Fingerprint.Framework,
				AppKind:         d.Fingerprint.AppKind,
				AccentColor:     d.AccentColor,
				PID:             d.PID,
				ProcessName:     d.ProcessName,
				CommandLine:     d.CommandLine,
				MemoryMB:        d.MemoryMB,
				ProcessCount:    d.ProcessCount,
				SharedPortCount: d.SharedPortCount,
				ProcessTree:     d.ProcessTree,
				MemoryHistory:   d.MemoryHistory,
				StartedAt:       &d.FirstSeenAt,
				UpdatedAt:       time.Now(),
			})
		}

		payload := AgentSnapshotPayload{
			Node: model.Node{
				ID:            creds.NodeID,
				Name:          creds.Name,
				OS:            runtime.GOOS,
				Arch:          runtime.GOARCH,
				Role:          "agent",
				Online:        true,
				TotalMemoryMB: totalRAM,
				UsedMemoryMB:  usedRAM,
				ServiceCount:  len(svcs),
				TotalSvcRAMMB: totalSvcRAM,
				LastSeenAt:    time.Now(),
				Version:       version,
			},
			Services: svcs,
		}
		raw, _ := json.Marshal(payload)
		select {
		case sendCh <- Envelope{Type: "snapshot", NodeID: creds.NodeID, Payload: raw}:
		default:
		}
	}

	// Push immediately and every 3s
	pushSnapshot()
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-sessCtx.Done():
				return
			case <-ticker.C:
				pushSnapshot()
			}
		}
	}()

	for {
		var env Envelope
		if err := ws.ReadJSON(&env); err != nil {
			return
		}
		if env.Type == "rpc_req" {
			var req RPCRequest
			if json.Unmarshal(env.Payload, &req) != nil {
				continue
			}
			go func(corrID string, r RPCRequest) {
				res := handleAgentRPC(r, sc)
				raw, _ := json.Marshal(res)
				select {
				case sendCh <- Envelope{Type: "rpc_res", ID: corrID, Payload: raw}:
				default:
				}
			}(env.ID, req)
		}
	}
}

func handleAgentRPC(req RPCRequest, sc *scanner.Scanner) RPCResponse {
	switch req.Method {
	case "scan":
		sc.ScanNow()
		return RPCResponse{OK: true}
	case "control":
		var p struct {
			Action string `json:"action"`
			PID    uint32 `json:"pid"`
			CWD    string `json:"cwd"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return RPCResponse{OK: false, Error: err.Error()}
		}
		switch p.Action {
		case "stop", "kill":
			if err := scanner.KillProcessTree(p.PID); err != nil {
				return RPCResponse{OK: false, Error: err.Error()}
			}
			sc.ScanNow()
			return RPCResponse{OK: true}
		case "open_folder":
			if err := scanner.OpenFolder(p.CWD); err != nil {
				return RPCResponse{OK: false, Error: err.Error()}
			}
			return RPCResponse{OK: true}
		default:
			return RPCResponse{OK: false, Error: "unsupported remote action: " + p.Action}
		}
	default:
		return RPCResponse{OK: false, Error: "unknown RPC method"}
	}
}

func toWSURL(hubURL string) (string, error) {
	u, err := url.Parse(hubURL)
	if err != nil {
		return "", err
	}
	if u.Scheme == "https" || u.Scheme == "wss" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/ws/agent"
	return u.String(), nil
}
