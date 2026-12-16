// Package server implements the PortDeck Hub HTTP control plane:
// passive snapshot synthesis, REST API, live SSE streaming, single-entry MCP routing,
// LAN cluster WebSocket coordination, and hot-swappable UI serving.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	urlpath "path"
	"strings"
	"sync"
	"time"

	"github.com/2315597297/portdeck/internal/cluster"
	"github.com/2315597297/portdeck/internal/mcp"
	"github.com/2315597297/portdeck/internal/scanner"
	"github.com/2315597297/portdeck/internal/store"
)

// Server is the unified PortDeck Hub control plane (REST API, SSE, MCP, Cluster Hub, and embedded/external UI).
type Server struct {
	version         string
	port            int
	bindHost        string
	hostName        string
	overrideUI      string
	builtinOverride fs.FS
	contractPath    string

	store      *store.Store
	scanner    *scanner.Scanner
	cluster    *cluster.Hub
	mcpHandler *mcp.Handler

	sseMu      sync.RWMutex
	sseSubs    map[chan []byte]struct{}
	bcastMu    sync.Mutex
	bcastTimer *time.Timer
}

// Config configures a new PortDeck Hub Server instance.
type Config struct {
	Version      string
	Port         int
	BindHost     string
	OverrideUI   string
	ContractPath string
	Store        *store.Store
}

// New constructs a Server wired with passive OS port scanning, LAN cluster coordination, and MCP.
func New(cfg Config) *Server {
	if cfg.Port <= 0 {
		cfg.Port = 19800
	}
	if cfg.BindHost == "" {
		cfg.BindHost = "0.0.0.0"
	}
	hn, err := os.Hostname()
	if err != nil || hn == "" {
		hn = "Local Machine"
	}

	s := &Server{
		version:      cfg.Version,
		port:         cfg.Port,
		bindHost:     cfg.BindHost,
		hostName:     hn,
		overrideUI:   cfg.OverrideUI,
		contractPath: cfg.ContractPath,
		store:        cfg.Store,
		sseSubs:      make(map[chan []byte]struct{}),
	}

	onChange := func() { s.scheduleBroadcast() }
	s.scanner = scanner.New(cfg.Port, 2500*time.Millisecond, onChange, cfg.Store.IconDir())
	s.cluster = cluster.NewHub(cfg.Store, onChange)
	s.mcpHandler = mcp.NewHandler(s, cfg.Version)

	return s
}

// StartBackground launches the passive OS listener scanner loop.
// PortDeck never auto-starts, sleeps, or supervises external user services.
func (s *Server) StartBackground(ctx context.Context) {
	go s.scanner.Start(ctx)
}

// Shutdown cleanly releases Hub resources without terminating any user processes.
func (s *Server) Shutdown() {}

// MCPHandler returns the single-entry MCP JSON-RPC HTTP handler.
func (s *Server) MCPHandler() *mcp.Handler {
	return s.mcpHandler
}

// Handler returns the root HTTP handler for API, SSE, MCP, Cluster, static assets, and UI routes.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !applyCORS(w, r) {
			writeErr(w, http.StatusForbidden, "cross-origin request blocked")
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		path := r.URL.Path

		// Legacy /go/<slug> links perform a passive 302 redirect straight to DirectURL (zero interception).
		if strings.HasPrefix(path, "/go/") {
			rest := strings.TrimPrefix(path, "/go/")
			parts := strings.SplitN(rest, "/", 2)
			if slug := parts[0]; slug != "" {
				s.redirectLegacySlug(w, r, slug, "/go/"+slug)
				return
			}
		}

		switch {
		case path == "/mcp":
			rWithLocal := r.WithContext(mcp.WithLocalRequest(r.Context(), isLocalRequest(r)))
			s.mcpHandler.ServeHTTP(w, rWithLocal)
		case path == "/ws/agent":
			s.cluster.HandleAgentWS(w, r)
		case strings.HasPrefix(path, "/join/"):
			s.cluster.ServeJoinPage(w, r, strings.TrimPrefix(path, "/join/"))
		case strings.HasPrefix(path, "/covers/"):
			s.serveCoverFile(w, r)
		case strings.HasPrefix(path, "/icons/"):
			s.serveIconFile(w, r)
		case strings.HasPrefix(path, "/api/v1/"):
			s.serveAPI(w, r)
		default:
			s.serveUI(w, r)
		}
	})
}

// applyCORS permits same-origin, loopback dev/custom UIs, and same-host LAN access
// while rejecting cross-origin mutating requests from untrusted external web pages.
func applyCORS(w http.ResponseWriter, r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	if isTrustedOrigin(origin, r.Host) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		return true
	}
	// Block state-changing cross-origin requests from untrusted origins.
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func isTrustedOrigin(origin, reqHost string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if reqHost != "" && strings.EqualFold(u.Host, reqHost) {
		return true
	}
	h := strings.ToLower(u.Hostname())
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

// isLocalRequest reports whether the HTTP connection originated from a loopback interface.
func isLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func (s *Server) builtinFS() fs.FS {
	if s.builtinOverride != nil {
		return s.builtinOverride
	}
	return builtinUIFS()
}

// serveUI serves the active built-in or external hot-swappable UI bundle with SPA fallback.
func (s *Server) serveUI(w http.ResponseWriter, r *http.Request) {
	var uiFS fs.FS
	isExternal := false
	if s.overrideUI != "" {
		uiFS = os.DirFS(s.overrideUI)
		isExternal = true
	} else if activeDir := s.store.ResolveUIDir(s.store.ActiveUI()); activeDir != "" {
		uiFS = os.DirFS(activeDir)
		isExternal = true
	} else {
		uiFS = s.builtinFS()
	}

	reqPath := strings.TrimPrefix(urlpath.Clean("/"+r.URL.Path), "/")
	if reqPath == "" {
		reqPath = "index.html"
	}

	if f, err := uiFS.Open(reqPath); err == nil {
		stat, statErr := f.Stat()
		_ = f.Close()
		if statErr == nil && stat.IsDir() {
			http.NotFound(w, r)
			return
		}
		if statErr == nil {
			http.FileServer(http.FS(uiFS)).ServeHTTP(w, r)
			return
		}
	}

	// Custom external UIs load /sdk/portdeck-sdk.js from the built-in bundle unless overridden.
	if isExternal && strings.HasPrefix(reqPath, "sdk/") {
		builtin := s.builtinFS()
		if f, err := builtin.Open(reqPath); err == nil {
			stat, statErr := f.Stat()
			_ = f.Close()
			if statErr == nil && !stat.IsDir() {
				http.FileServer(http.FS(builtin)).ServeHTTP(w, r)
				return
			}
		}
	}

	// Never serve SPA index.html for missing static assets (JS/CSS/images/SDK).
	if isStaticAssetPath(reqPath) {
		http.NotFound(w, r)
		return
	}

	if raw, err := fs.ReadFile(uiFS, "index.html"); err == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(missingUIHTML))
}

func isStaticAssetPath(reqPath string) bool {
	if reqPath == "assets" || strings.HasPrefix(reqPath, "assets/") ||
		reqPath == "sdk" || strings.HasPrefix(reqPath, "sdk/") {
		return true
	}
	base := reqPath
	if idx := strings.LastIndex(base, "/"); idx >= 0 {
		base = base[idx+1:]
	}
	if dot := strings.LastIndex(base, "."); dot > 0 && dot < len(base)-1 {
		ext := strings.ToLower(base[dot:])
		switch ext {
		case ".js", ".mjs", ".css", ".map", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".ico", ".woff", ".woff2", ".json", ".yaml", ".yml":
			return true
		}
	}
	return false
}

const missingUIHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>PortDeck — UI Assets Not Built</title>
<style>
  body { margin:0; min-height:100vh; display:grid; place-items:center; background:#09090b; color:#f4f4f5; font-family:system-ui,-apple-system,sans-serif; padding:24px; }
  .card { max-width:540px; background:#111113; border:1px solid rgba(255,255,255,.12); border-radius:16px; padding:28px; }
  h1 { margin:0 0 10px; font-size:18px; }
  p { margin:0 0 14px; color:#a1a1aa; font-size:13.5px; line-height:1.6; }
  pre { background:#0c0c0e; border:1px solid rgba(255,255,255,.1); border-radius:10px; padding:12px 14px; font-family:ui-monospace,Consolas,monospace; font-size:12.5px; color:#e4e4e7; overflow-x:auto; }
  a { color:#fb923c; }
</style>
</head>
<body>
  <div class="card">
    <h1>PortDeck Backend Is Running</h1>
    <p>Embedded frontend assets have not been built into this binary yet. Build the UI once to serve the console directly here:</p>
    <pre>cd ui &amp;&amp; npm install &amp;&amp; npm run build:embed</pre>
    <p>Or run the Vite dev server (<code>cd ui &amp;&amp; npm run dev</code>) and open <a href="http://localhost:5179">http://localhost:5179</a>. The live API (<a href="/api/v1/snapshot">/api/v1/snapshot</a>) and MCP endpoint (<code>/mcp</code>) are already active.</p>
  </div>
</body>
</html>`

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
