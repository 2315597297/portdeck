package scanner

import (
	"context"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/2315597297/portdeck/internal/icons"
	"github.com/2315597297/portdeck/internal/model"
)

// DiscoveredPort holds live OS telemetry + cached fingerprint, universal auto-group, native icon & HTTP probe info.
type DiscoveredPort struct {
	Port            int
	BindAddr        string
	PID             uint32
	RootPID         uint32
	ProcessName     string
	ExePath         string
	BundleExePath   string
	CommandLine     string
	CWD             string
	IsSystem        bool
	Fingerprint     Fingerprint
	AutoGroup       string
	AutoGroupReason string
	PortRole        string
	IsHTTP          bool
	HasWebUI        bool
	LaunchKind      string
	IconURL         string
	IconHash        string
	IconSource      string
	AccentColor     string
	MemoryMB        float64
	ProcessCount    int
	SharedPortCount int
	ProcessTree     []model.ProcessNode
	MemoryHistory   []model.MemorySample
	PageTitle       string
	PageDescription string
	FaviconURL      string
	FirstSeenAt     time.Time
	LastSeenAt      time.Time
}

type cachedMeta struct {
	PID             uint32
	RootPID         uint32
	ProcessName     string
	ExePath         string
	BundleExePath   string
	CommandLine     string
	CWD             string
	IsSystem        bool
	Fingerprint     Fingerprint
	AutoGroup       string
	AutoGroupReason string
	PortRole        string
	IsHTTP          bool
	HasWebUI        bool
	LaunchKind      string
	IconURL         string
	IconHash        string
	IconSource      string
	AccentColor     string
	PageTitle       string
	PageDescription string
	FaviconURL      string
	ProbedHTTP      bool
	FirstSeenAt     time.Time
}

// Scanner runs a lightweight 2.5s differential scan of local TCP LISTEN ports.
type Scanner struct {
	mu         sync.RWMutex
	selfPID    uint32
	selfPort   int
	interval   time.Duration
	cache      map[string]*cachedMeta
	history    map[string][]model.MemorySample
	latest     map[string]DiscoveredPort
	onChange   func()
	httpClient *http.Client
	iconExt    *icons.Extractor
}

// New creates a Scanner that excludes PortDeck's own PID/port and optionally extracts native icons into iconDir.
func New(selfPort int, interval time.Duration, onChange func(), iconDir ...string) *Scanner {
	if interval <= 0 {
		interval = 2500 * time.Millisecond
	}
	var ext *icons.Extractor
	if len(iconDir) > 0 && iconDir[0] != "" {
		ext = icons.NewExtractor(iconDir[0])
	}
	return &Scanner{
		selfPID:  uint32(os.Getpid()),
		selfPort: selfPort,
		interval: interval,
		cache:    make(map[string]*cachedMeta),
		history:  make(map[string][]model.MemorySample),
		latest:   make(map[string]DiscoveredPort),
		onChange: onChange,
		iconExt:  ext,
		httpClient: &http.Client{
			Timeout: 1200 * time.Millisecond,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 2 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
	}
}

// IconExtractor returns the underlying native icon extractor for on-demand lookups.
func (s *Scanner) IconExtractor() *icons.Extractor {
	return s.iconExt
}

// Start runs the background scan loop until ctx is cancelled.
func (s *Scanner) Start(ctx context.Context) {
	s.ScanNow()
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.ScanNow()
		}
	}
}

// Snapshot returns the latest discovered ports slice in deterministic order
// (Port asc -> BindAddr asc -> PID asc) so randomized Go map iteration never causes UI flicker.
func (s *Scanner) Snapshot() []DiscoveredPort {
	s.mu.RLock()
	out := make([]DiscoveredPort, 0, len(s.latest))
	for _, d := range s.latest {
		out = append(out, d)
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		if out[i].BindAddr != out[j].BindAddr {
			return out[i].BindAddr < out[j].BindAddr
		}
		return out[i].PID < out[j].PID
	})
	UnifyDiscoveredGroups(out)
	return out
}

// SeedDiscovered replaces the current discovered port map (used in tests).
func (s *Scanner) SeedDiscovered(ports ...DiscoveredPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest = make(map[string]DiscoveredPort, len(ports))
	for _, p := range ports {
		key := fmt.Sprintf("%d:%d:%s", p.Port, p.PID, p.BindAddr)
		s.latest[key] = p
	}
}

// FindByPort returns the live discovered entry for a specific port if listening.
func (s *Scanner) FindByPort(port int) (DiscoveredPort, bool) {
	for _, d := range s.Snapshot() {
		if d.Port == port {
			return d, true
		}
	}
	return DiscoveredPort{}, false
}

// ScanNow executes one immediate differential scan.
func (s *Scanner) ScanNow() []DiscoveredPort {
	listeners, err := ListListeningTCP()
	if err != nil {
		return s.Snapshot()
	}
	byPID, children := SnapshotProcesses()
	exeCache := make(map[uint32]string)
	now := time.Now()
	nowTs := now.Unix()

	activeKeys := make(map[string]bool)
	newLatest := make(map[string]DiscoveredPort)
	var toProbe []struct {
		key       string
		bindAddr  string
		port      int
		exePath   string
		bundleExe string
		cwd       string
	}

	s.mu.Lock()
	changed := false

	// Build active listener boundary set & per-PID unique port counts BEFORE inspecting process trees:
	// 1) listeningPIDs prevents a parent launcher/IDE from swallowing child processes that listen on their own ports;
	// 2) pidUniquePorts counts distinct ports served by one shared PID (e.g. multi-site launcher on 3100-3113 -> 14).
	listeningPIDs := make(map[uint32]bool, len(listeners))
	pidUniquePorts := make(map[uint32]map[int]bool)
	for _, l := range listeners {
		if l.PID == s.selfPID && l.Port == s.selfPort {
			continue
		}
		if l.PID > 0 {
			listeningPIDs[l.PID] = true
			if pidUniquePorts[l.PID] == nil {
				pidUniquePorts[l.PID] = make(map[int]bool)
			}
			pidUniquePorts[l.PID][l.Port] = true
		}
	}
	type cachedTreeResult struct {
		totalMB float64
		tree    []model.ProcessNode
	}
	treeCache := make(map[uint32]cachedTreeResult, len(listeningPIDs))

	for _, l := range listeners {
		if l.PID == s.selfPID && l.Port == s.selfPort {
			continue
		}
		key := fmt.Sprintf("%d:%d", l.Port, l.PID)
		activeKeys[key] = true

		meta, ok := s.cache[key]
		if !ok {
			changed = true
			pName := byPID[l.PID].Name
			exePath, cwd, cmdLine := ReadProcessDetails(l.PID)
			exeCache[l.PID] = exePath
			isSys := IsSystemNoiseProcess(pName, exePath, l.Port)
			var fp Fingerprint
			var autoGrp, autoReason, bundleExe, portRole string
			var rootPID uint32
			if !isSys {
				fp = InferProject(pName, exePath, cwd, cmdLine, l.Port)
				effCWD := firstNonEmpty(fp.CWD, cwd)
				autoGrp, autoReason, bundleExe, rootPID = ComputeAutoGroup(
					l.PID, pName, exePath, effCWD, cmdLine, fp.Project, fp.SuggestedName, byPID, exeCache,
				)
				portRole = DetectPortRole(pName, cmdLine, "", fp.Project, fp.Framework, false, l.Port)
			} else {
				fp = Fingerprint{SuggestedName: strings.TrimSuffix(pName, ".exe")}
			}
			meta = &cachedMeta{
				PID:             l.PID,
				RootPID:         rootPID,
				ProcessName:     pName,
				ExePath:         exePath,
				BundleExePath:   bundleExe,
				CommandLine:     cmdLine,
				CWD:             cwd,
				IsSystem:        isSys,
				Fingerprint:     fp,
				AutoGroup:       autoGrp,
				AutoGroupReason: autoReason,
				PortRole:        portRole,
				LaunchKind:      computeLaunchKind(pName, firstNonEmpty(exePath, bundleExe), cmdLine, false, false),
				FirstSeenAt:     now,
			}
			s.cache[key] = meta
			if !isSys {
				toProbe = append(toProbe, struct {
					key       string
					bindAddr  string
					port      int
					exePath   string
					bundleExe string
					cwd       string
				}{
					key:       key,
					bindAddr:  l.BindAddr,
					port:      l.Port,
					exePath:   exePath,
					bundleExe: bundleExe,
					cwd:       firstNonEmpty(fp.CWD, cwd),
				})
			}
		}

		// Compute exclusive process-tree memory (stops at child listening services; cached per PID per scan).
		cachedTree, hasTree := treeCache[l.PID]
		if !hasTree {
			mem, nodes := InspectProcessTreeExclusive(l.PID, byPID, children, listeningPIDs)
			cachedTree = cachedTreeResult{totalMB: mem, tree: nodes}
			treeCache[l.PID] = cachedTree
		}
		totalMB, tree := cachedTree.totalMB, cachedTree.tree
		sharedPorts := len(pidUniquePorts[l.PID])
		if sharedPorts < 1 {
			sharedPorts = 1
		}

		// Append memory history tick (keep last 24 samples for the drawer sparkline).
		hist := s.history[key]
		if len(hist) == 0 || nowTs-hist[len(hist)-1].Timestamp >= 5 {
			hist = append(hist, model.MemorySample{Timestamp: nowTs, MemoryMB: totalMB})
			if len(hist) > 24 {
				hist = hist[len(hist)-24:]
			}
			s.history[key] = hist
		}
		histCopy := make([]model.MemorySample, len(hist))
		copy(histCopy, hist)

		prev, hadPrev := s.latest[key]
		if !hadPrev || prev.BindAddr != l.BindAddr || math.Abs(prev.MemoryMB-totalMB) >= 2.0 {
			changed = true
		}
		if hadPrev && prev.BindAddr != l.BindAddr && !meta.IsSystem {
			toProbe = append(toProbe, struct {
				key       string
				bindAddr  string
				port      int
				exePath   string
				bundleExe string
				cwd       string
			}{
				key:       key,
				bindAddr:  l.BindAddr,
				port:      l.Port,
				exePath:   meta.ExePath,
				bundleExe: meta.BundleExePath,
				cwd:       firstNonEmpty(meta.Fingerprint.CWD, meta.CWD),
			})
		}

		newLatest[key] = DiscoveredPort{
			Port:            l.Port,
			BindAddr:        l.BindAddr,
			PID:             l.PID,
			RootPID:         meta.RootPID,
			ProcessName:     meta.ProcessName,
			ExePath:         meta.ExePath,
			BundleExePath:   meta.BundleExePath,
			CommandLine:     meta.CommandLine,
			CWD:             firstNonEmpty(meta.Fingerprint.CWD, meta.CWD),
			IsSystem:        meta.IsSystem,
			Fingerprint:     meta.Fingerprint,
			AutoGroup:       meta.AutoGroup,
			AutoGroupReason: meta.AutoGroupReason,
			PortRole:        meta.PortRole,
			IsHTTP:          meta.IsHTTP,
			HasWebUI:        meta.HasWebUI,
			LaunchKind:      meta.LaunchKind,
			IconURL:         meta.IconURL,
			IconHash:        meta.IconHash,
			IconSource:      meta.IconSource,
			AccentColor:     meta.AccentColor,
			MemoryMB:        totalMB,
			ProcessCount:    len(tree),
			SharedPortCount: sharedPorts,
			ProcessTree:     tree,
			MemoryHistory:   histCopy,
			PageTitle:       meta.PageTitle,
			PageDescription: meta.PageDescription,
			FaviconURL:      meta.FaviconURL,
			FirstSeenAt:     meta.FirstSeenAt,
			LastSeenAt:      now,
		}
	}

	// Evict exited listeners
	for k := range s.cache {
		if !activeKeys[k] {
			delete(s.cache, k)
			delete(s.history, k)
			changed = true
		}
	}
	if len(s.latest) != len(newLatest) {
		changed = true
	}
	s.latest = newLatest
	s.mu.Unlock()

	// Fire async lightweight HTTP + native icon extraction for newly discovered non-system ports
	for _, item := range toProbe {
		go s.probeHTTPAndIcon(item.key, item.bindAddr, item.port, item.exePath, item.bundleExe, item.cwd)
	}

	if changed && s.onChange != nil {
		s.onChange()
	}

	return s.Snapshot()
}

var (
	htmlTitleRe      = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	htmlMetaTagRe    = regexp.MustCompile(`(?is)<meta\s+[^>]+>`)
	htmlLinkTagRe    = regexp.MustCompile(`(?is)<link\s+[^>]+>`)
	htmlAttrDoubleRe = regexp.MustCompile(`(?is)([a-zA-Z0-9_:-]+)\s*=\s*"([^"]*)"`)
	htmlAttrSingleRe = regexp.MustCompile(`(?is)([a-zA-Z0-9_:-]+)\s*=\s*'([^']*)'`)
)

func parseHTMLTagAttrs(tag string) map[string]string {
	attrs := make(map[string]string)
	for _, m := range htmlAttrDoubleRe.FindAllStringSubmatch(tag, -1) {
		attrs[strings.ToLower(m[1])] = html.UnescapeString(strings.TrimSpace(m[2]))
	}
	for _, m := range htmlAttrSingleRe.FindAllStringSubmatch(tag, -1) {
		k := strings.ToLower(m[1])
		if _, exists := attrs[k]; !exists {
			attrs[k] = html.UnescapeString(strings.TrimSpace(m[2]))
		}
	}
	return attrs
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max-1])) + "…"
}

func extractHTMLMeta(body []byte) (title, desc, iconHref string) {
	if m := htmlTitleRe.FindSubmatch(body); len(m) > 1 {
		clean := html.UnescapeString(string(m[1]))
		title = truncateRunes(strings.TrimSpace(strings.Join(strings.Fields(clean), " ")), 140)
	}
	s := string(body)
	var ogDesc string
	for _, tag := range htmlMetaTagRe.FindAllString(s, 40) {
		attrs := parseHTMLTagAttrs(tag)
		content := strings.TrimSpace(strings.Join(strings.Fields(attrs["content"]), " "))
		if content == "" {
			continue
		}
		name := strings.ToLower(attrs["name"])
		prop := strings.ToLower(attrs["property"])
		if name == "description" && desc == "" {
			desc = truncateRunes(content, 220)
		} else if prop == "og:description" && ogDesc == "" {
			ogDesc = truncateRunes(content, 220)
		}
	}
	if desc == "" {
		desc = ogDesc
	}
	for _, tag := range htmlLinkTagRe.FindAllString(s, 40) {
		attrs := parseHTMLTagAttrs(tag)
		rel := strings.ToLower(attrs["rel"])
		href := strings.TrimSpace(attrs["href"])
		if href == "" {
			continue
		}
		if strings.Contains(rel, "icon") {
			// Prefer SVG or PNG over generic .ico when multiple links exist
			if iconHref == "" || strings.Contains(strings.ToLower(href), ".svg") || strings.Contains(strings.ToLower(href), ".png") {
				iconHref = href
				if strings.Contains(strings.ToLower(href), ".svg") {
					break
				}
			}
		}
	}
	return title, desc, iconHref
}

// ConnectHost converts a listening bind address into a reachable HTTP host for URLs and probes.
// Wildcard binds (0.0.0.0 / :: / *) resolve to 127.0.0.1, whereas explicit interface binds
// (e.g. 192.168.1.2 or ::1) are preserved verbatim so services bound to a LAN IP stay reachable.
func ConnectHost(bindAddr string) string {
	b := strings.TrimSpace(bindAddr)
	switch b {
	case "", "0.0.0.0", "::", "*", "[::]":
		return "127.0.0.1"
	}
	if strings.Contains(b, ":") && !strings.HasPrefix(b, "[") {
		return "[" + b + "]"
	}
	return b
}

func (s *Scanner) probeHTTPAndIcon(key, bindAddr string, port int, exePath, bundleExe, cwd string) {
	var isHTTP bool
	var hasWebUI bool
	var title string
	var desc string
	var iconHref string

	host := ConnectHost(bindAddr)
	url := fmt.Sprintf("http://%s:%d/", host, port)
	if req, err := http.NewRequest(http.MethodGet, url, nil); err == nil {
		req.Header.Set("User-Agent", "PortDeck-Probe/1.0")
		if resp, err := s.httpClient.Do(req); err == nil {
			isHTTP = true
			ct := strings.ToLower(resp.Header.Get("Content-Type"))
			statusOKForWeb := resp.StatusCode < 400 || resp.StatusCode == 401 || resp.StatusCode == 403
			if statusOKForWeb && strings.Contains(ct, "text/html") {
				hasWebUI = true
				if bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 32768)); err == nil {
					title, desc, iconHref = extractHTMLMeta(bodyBytes)
				}
			}
			resp.Body.Close()
		}
	}

	var iconRes icons.Result
	if s.iconExt != nil {
		primaryExe := firstNonEmpty(exePath, bundleExe)
		iconRes = s.iconExt.ResolveWithHints(primaryExe, cwd, host, port, isHTTP, iconHref)
		if iconRes.IconURL == "" && bundleExe != "" && bundleExe != primaryExe {
			iconRes = s.iconExt.ResolveWithHints(bundleExe, cwd, host, port, isHTTP, iconHref)
		}
	}

	updated := false
	s.mu.Lock()
	if meta, ok := s.cache[key]; ok {
		meta.ProbedHTTP = true
		if isHTTP != meta.IsHTTP {
			meta.IsHTTP = isHTTP
			updated = true
		}
		if hasWebUI != meta.HasWebUI {
			meta.HasWebUI = hasWebUI
			updated = true
		}
		if title != "" && title != meta.PageTitle {
			meta.PageTitle = title
			updated = true
		}
		if desc != "" && desc != meta.PageDescription {
			meta.PageDescription = desc
			updated = true
		}
		if iconRes.IconURL != "" && (iconRes.IconURL != meta.IconURL || iconRes.ContentHash != meta.IconHash) {
			meta.IconURL = iconRes.IconURL
			meta.IconHash = iconRes.ContentHash
			meta.IconSource = iconRes.Source
			updated = true
		}
		if iconRes.AccentColor != "" && iconRes.AccentColor != meta.AccentColor {
			meta.AccentColor = iconRes.AccentColor
			updated = true
		}
		newRole := DetectPortRole(meta.ProcessName, meta.CommandLine, meta.PageTitle, meta.Fingerprint.Project, meta.Fingerprint.Framework, meta.HasWebUI || meta.IsHTTP, port)
		if newRole != meta.PortRole {
			meta.PortRole = newRole
			updated = true
		}
		newKind := computeLaunchKind(meta.ProcessName, firstNonEmpty(meta.ExePath, meta.BundleExePath), meta.CommandLine, meta.IsHTTP, meta.HasWebUI)
		if newKind != meta.LaunchKind {
			meta.LaunchKind = newKind
			updated = true
		}
		if cur, ok := s.latest[key]; ok {
			cur.IsHTTP = meta.IsHTTP
			cur.HasWebUI = meta.HasWebUI
			cur.LaunchKind = meta.LaunchKind
			cur.PageTitle = meta.PageTitle
			cur.PageDescription = meta.PageDescription
			cur.IconURL = meta.IconURL
			cur.IconHash = meta.IconHash
			cur.IconSource = meta.IconSource
			cur.AccentColor = meta.AccentColor
			cur.PortRole = meta.PortRole
			s.latest[key] = cur
		}
	}
	s.mu.Unlock()

	if updated && s.onChange != nil {
		s.onChange()
	}
}

func computeLaunchKind(procName, exePath, cmdLine string, isHTTP, hasWebUI bool) string {
	lowProc := strings.ToLower(procName)
	lowCmd := strings.ToLower(cmdLine)
	// Explicit sidecar web dashboards inside a desktop app remain openable as web pages individually
	if hasWebUI && strings.Contains(lowCmd, "sidecar") {
		return "web"
	}
	// Native desktop apps (Antigravity, Chrome, Google Drive, Ollama, Cursor, VS Code...)
	// should focus/bring-to-front the real local desktop app instead of opening an internal debug port.
	if IsDesktopAppExecutable(exePath) {
		return "desktop_app"
	}
	if hasWebUI {
		return "web"
	}
	if isHTTP && !strings.Contains(lowProc, "proxy") {
		return "api"
	}
	return "tcp"
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
