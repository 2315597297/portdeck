package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/2315597297/portdeck/internal/cluster"
	"github.com/2315597297/portdeck/internal/mcp"
	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/server"
	"github.com/2315597297/portdeck/internal/store"
)

var version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		runServe(nil)
		return
	}

	sub := strings.ToLower(os.Args[1])
	args := os.Args[2:]

	switch sub {
	case "serve", "hub", "start":
		runServe(args)
	case "agent", "join":
		runAgent(args)
	case "ls", "status":
		runCLIStatus(args)
	case "bookmark", "add", "reg", "register":
		runCLIBookmark(args)
	case "stop":
		runCLIStop(args)
	case "mcp-stdio":
		runMCPStdioBridge(args)
	case "version", "-v", "--version":
		fmt.Printf("portdeck %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		// If first arg starts with '-', treat as flags to `serve`
		if strings.HasPrefix(sub, "-") {
			runServe(os.Args[1:])
			return
		}
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", sub)
		printUsage()
		os.Exit(1)
	}
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 19800, "Hub HTTP listen port")
	host := fs.String("host", "0.0.0.0", "Bind host (use 127.0.0.1 for local-only)")
	dataDir := fs.String("data-dir", "", "State directory (default ~/.portdeck)")
	uiDir := fs.String("ui-dir", "", "External UI folder override (hot-swap dev/custom UI)")
	contract := fs.String("contract", "", "Path to ui-contract.json")
	_ = fs.Parse(args)

	st, err := store.Open(*dataDir)
	if err != nil {
		log.Fatalf("[portdeck] failed to open store: %v", err)
	}

	srv := server.New(server.Config{
		Version:      version,
		Port:         *port,
		BindHost:     *host,
		OverrideUI:   *uiDir,
		ContractPath: *contract,
		Store:        st,
	})

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	srv.StartBackground(ctx)

	addr := fmt.Sprintf("%s:%d", *host, *port)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		log.Printf("[portdeck] shutting down cleanly...")
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		_ = httpSrv.Shutdown(shutCtx)
		srv.Shutdown()
	}()

	lanIP := "127.0.0.1"
	if ips := cluster.LocalLANIPs(); len(ips) > 0 {
		lanIP = ips[0]
	}

	fmt.Printf("\n  PortDeck v%s — Local & Cluster Service Console\n", version)
	fmt.Printf("  ─────────────────────────────────────────────────────\n")
	fmt.Printf("  Console:   http://localhost:%d\n", *port)
	fmt.Printf("  LAN Hub:   http://%s:%d\n", lanIP, *port)
	fmt.Printf("  MCP HTTP:  http://127.0.0.1:%d/mcp  (single tool, ~450 tokens)\n", *port)
	fmt.Printf("  Data Dir:  %s\n\n", st.BaseDir())

	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[portdeck] server error: %v", err)
	}
}

func runAgent(args []string) {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	hubURL := fs.String("hub", "", "Hub URL (e.g. http://192.168.1.10:19800)")
	token := fs.String("token", "", "One-time pairing token from Hub")
	name := fs.String("name", "", "Friendly name for this machine (e.g. Mac-Mini)")
	dataDir := fs.String("data-dir", "", "State directory (default ~/.portdeck)")
	_ = fs.Parse(args)

	st, err := store.Open(*dataDir)
	if err != nil {
		log.Fatalf("[portdeck-agent] store error: %v", err)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := cluster.RunAgent(ctx, *hubURL, *token, *name, version, st); err != nil {
		log.Fatalf("[portdeck-agent] %v", err)
	}
}

func defaultHubBase(flagVal string) string {
	if flagVal != "" {
		return strings.TrimRight(flagVal, "/")
	}
	if env := os.Getenv("PORTDECK_HUB"); env != "" {
		return strings.TrimRight(env, "/")
	}
	return "http://127.0.0.1:19800"
}

func runCLIStatus(args []string) {
	fs := flag.NewFlagSet("ls", flag.ExitOnError)
	hub := fs.String("hub", "", "Hub base URL")
	all := fs.Bool("all", false, "Include OS system ports")
	_ = fs.Parse(args)

	resp, err := http.Get(defaultHubBase(*hub) + "/api/v1/snapshot")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot reach PortDeck Hub (%v)\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	var snap model.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		fmt.Fprintf(os.Stderr, "Decode error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("PortDeck Hub http://localhost:%d | %d nodes | %.0f MB active\n", snap.HubPort, snap.Stats.OnlineNodes, snap.Stats.TotalMemoryMB)
	for _, s := range snap.Services {
		if s.IsSystem && !*all {
			continue
		}
		meta := ""
		if s.Project != "" {
			meta += " proj=" + s.Project
		}
		if s.Session != "" {
			meta += fmt.Sprintf(" sess=%q", s.Session)
		}
		fmt.Printf("  %-20s %-9s :%-5d %6.1fMB  [%s]%s  %s\n", s.Name, s.Status, s.Port, s.MemoryMB, s.NodeName, meta, s.DirectURL)
	}
}

func runCLIBookmark(args []string) {
	fs := flag.NewFlagSet("bookmark", flag.ExitOnError)
	hub := fs.String("hub", "", "Hub base URL")
	name := fs.String("name", "", "Card display name (required)")
	targetURL := fs.String("url", "", "Direct target URL (http:// or https://)")
	port := fs.Int("port", 0, "Local listening port (optional when --url is set)")
	group := fs.String("group", "", "Deck group name")
	note := fs.String("note", "", "Short memo/description")
	project := fs.String("project", "", "Project name")
	session := fs.String("session", "", "Task label")
	cwd := fs.String("cwd", "", "Working directory")
	agent := fs.String("agent", "", "Source client name")
	jump := fs.String("jump", "", "Related deep-link URI")
	_ = fs.Parse(args)

	if *name == "" || (*targetURL == "" && *port <= 0) {
		fmt.Fprintln(os.Stderr, "Usage: portdeck bookmark --name <name> (--url <http://...> | --port <port>) [--group ...] [--note ...]")
		os.Exit(1)
	}
	if *cwd == "" && *port > 0 {
		*cwd, _ = os.Getwd()
	}
	payload := map[string]any{
		"mode":       "bookmark",
		"name":       *name,
		"url":        *targetURL,
		"port":       *port,
		"collection": *group,
		"note":       *note,
		"project":    *project,
		"session":    *session,
		"cwd":        *cwd,
		"agent":      *agent,
		"jump_url":   *jump,
	}
	out := postJSON(defaultHubBase(*hub)+"/api/v1/services", payload)
	fmt.Println(out)
}

func runCLIStop(args []string) {
	fs := flag.NewFlagSet("stop", flag.ExitOnError)
	hub := fs.String("hub", "", "Hub base URL")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: portdeck stop <name-or-id>")
		os.Exit(1)
	}
	target := fs.Arg(0)
	out := postJSON(defaultHubBase(*hub)+"/api/v1/services/"+url.PathEscape(target)+"/action", map[string]string{"action": "stop"})
	fmt.Println(out)
}

// runMCPStdioBridge proxies newline-delimited JSON-RPC stdio <-> Hub's /mcp endpoint.
// Handshake methods (initialize, ping, tools/list) are served natively in-process (<1ms, even if Hub is stopped),
// and tools/call auto-starts the local PortDeck Hub on demand if it isn't already listening.
func runMCPStdioBridge(args []string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "[portdeck mcp-stdio] recovered panic: %v\n", r)
		}
	}()

	fs := flag.NewFlagSet("mcp-stdio", flag.ExitOnError)
	hub := fs.String("hub", "", "Hub base URL")
	_ = fs.Parse(args)
	hubBase := defaultHubBase(*hub)
	endpoint := hubBase + "/mcp"

	client := &http.Client{Timeout: 30 * time.Second}
	probeClient := &http.Client{Timeout: 600 * time.Millisecond}
	enc := json.NewEncoder(os.Stdout)

	ensureLocalHub := func() bool {
		u, err := url.Parse(hubBase)
		if err != nil {
			return false
		}
		host := strings.ToLower(u.Hostname())
		if host != "" && host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return false
		}
		hubPort := 0
		if pStr := u.Port(); pStr != "" {
			if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
				hubPort = p
			}
		}
		exe, err := os.Executable()
		if err != nil {
			return false
		}
		if err := spawnDetachedHub(exe, hubPort); err != nil {
			return false
		}
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			if resp, err := probeClient.Get(endpoint); err == nil {
				_ = resp.Body.Close()
				return true
			}
			time.Sleep(150 * time.Millisecond)
		}
		return false
	}

	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var env struct {
			ID     any    `json:"id,omitempty"`
			Method string `json:"method"`
		}
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"error":   map[string]any{"code": -32700, "message": "parse error"},
			})
			continue
		}

		// JSON-RPC notifications (no ID and notifications/*) MUST NOT produce a response on stdout.
		if env.ID == nil && strings.HasPrefix(env.Method, "notifications/") {
			continue
		}

		switch env.Method {
		case "initialize":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result":  mcp.InitializeResult(version),
			})
			continue
		case "notifications/initialized":
			continue
		case "ping":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": env.ID, "result": map[string]any{}})
			continue
		case "tools/list":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"result":  map[string]any{"tools": []any{mcp.SingleToolSchema()}},
			})
			continue
		}

		resp, err := client.Post(endpoint, "application/json", strings.NewReader(line))
		if err != nil && ensureLocalHub() {
			resp, err = client.Post(endpoint, "application/json", strings.NewReader(line))
		}
		if err != nil {
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      env.ID,
				"error": map[string]any{
					"code":    -32000,
					"message": fmt.Sprintf("PortDeck Hub unreachable at %s: %v", endpoint, err),
				},
			})
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		trimmed := strings.TrimSpace(string(body))
		if trimmed != "" {
			fmt.Fprintln(os.Stdout, trimmed)
		}
	}
}

func postJSON(endpoint string, payload any) string {
	raw, _ := json.Marshal(payload)
	resp, err := http.Post(endpoint, "application/json", bytes.NewReader(raw))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "HTTP %d: %s\n", resp.StatusCode, strings.TrimSpace(string(body)))
		os.Exit(1)
	}
	return strings.TrimSpace(string(body))
}

func printUsage() {
	fmt.Printf(`PortDeck v%s — Passive Local & Multi-Machine Service Console

Usage:
  portdeck [serve] [--port 19800] [--host 0.0.0.0]         Start Hub console & passive scanner
  portdeck agent --hub <url> [--token <code>] [--name ...] Connect this machine to a Hub over LAN
  portdeck ls [--all]                                      List active services & process-tree RAM
  portdeck bookmark --name <n> (--url <u> | --port <p>)    Save a direct URL or local port bookmark
  portdeck stop <name-or-id>                               Terminate a discovered local process tree
  portdeck mcp-stdio                                       Bridge stdio MCP client to Hub /mcp
  portdeck version                                         Print binary version
`, version)
}
