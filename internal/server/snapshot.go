package server

import (
	"fmt"
	"net/url"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/2315597297/portdeck/internal/cluster"
	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
	"github.com/2315597297/portdeck/internal/store"
)

// GetSnapshot synthesizes the canonical state across local bookmarks, discovered ports, and remote cluster nodes.
func (s *Server) GetSnapshot() model.Snapshot {
	now := time.Now()
	localNodeID := s.store.NodeID()
	records := s.store.ListRecords()
	discovered := s.scanner.Snapshot()
	groups := s.store.ListGroups()
	cardOrder := s.store.GetCardOrder()

	validGroups := make(map[string]bool, len(groups))
	for _, g := range groups {
		validGroups[g.ID] = true
	}

	discByPort := make(map[int][]scanner.DiscoveredPort)
	for _, d := range discovered {
		discByPort[d.Port] = append(discByPort[d.Port], d)
	}

	consumedDisc := make(map[string]bool)
	// Preserve custom covers & deck-group collections across ephemeral port restarts.
	coverByName := make(map[string]string)
	collectionByName := make(map[string]string)
	for _, rec := range records {
		col := rec.Collection
		if col != "" && !validGroups[col] {
			col = ""
		}
		if rec.CoverURL != "" {
			if rec.Group != "" {
				coverByName[strings.ToLower(rec.Group)] = rec.CoverURL
			}
			if rec.AutoGroup != "" {
				coverByName[strings.ToLower(rec.AutoGroup)] = rec.CoverURL
			}
			if rec.Name != "" {
				coverByName[strings.ToLower(rec.Name)] = rec.CoverURL
				if stem := scanner.CanonicalAppStem(rec.Name); len(stem) >= 3 {
					coverByName[strings.ToLower(stem)] = rec.CoverURL
				}
			}
		}
		if col != "" {
			if rec.Group != "" {
				collectionByName[strings.ToLower(rec.Group)] = col
			}
			if rec.AutoGroup != "" {
				collectionByName[strings.ToLower(rec.AutoGroup)] = col
			}
			if rec.Name != "" {
				collectionByName[strings.ToLower(rec.Name)] = col
			}
		}
	}

	var allServices []model.Service

	// 1. Hydrate persisted records passively against live OS listeners.
	for _, rec := range records {
		if rec.NodeID != "" && rec.NodeID != localNodeID {
			continue
		}

		col := rec.Collection
		if col != "" && !validGroups[col] {
			col = ""
		}

		svc := model.Service{
			ID:           rec.ID,
			Slug:         rec.Slug,
			Name:         rec.Name,
			NodeID:       localNodeID,
			NodeName:     s.hostName,
			Mode:         rec.Mode,
			Status:       model.StatusStopped,
			Pinned:       rec.Pinned,
			Hidden:       rec.Hidden,
			Port:         rec.Port,
			Protocol:     "http",
			TargetURL:    rec.TargetURL,
			DefaultPath:  rec.DefaultPath,
			Collection:   col,
			SortOrder:    rec.SortOrder,
			Group:        rec.Group,
			AutoGroup:    rec.AutoGroup,
			Project:      rec.Project,
			Session:      rec.Session,
			Agent:        rec.Agent,
			JumpURL:      rec.JumpURL,
			CWD:          rec.CWD,
			Tags:         rec.Tags,
			Note:         rec.Note,
			CoverURL:     rec.CoverURL,
			CoverPreset:  rec.CoverPreset,
			AccentColor:  rec.AccentColor,
			Command:      rec.Command,
			TotalUptimeS: rec.TotalUptimeS,
			LastActiveAt: rec.LastActiveAt,
			CreatedAt:    rec.CreatedAt,
			UpdatedAt:    rec.UpdatedAt,
		}

		// Pure external/web URL bookmark without a local port.
		if rec.Port <= 0 && strings.TrimSpace(rec.TargetURL) != "" {
			svc.Mode = model.ModeBookmark
			svc.Status = model.StatusRunning
			svc.IsHTTP = true
			svc.HasWebUI = true
			svc.LaunchKind = "web"
			s.fillURLsAndTiming(&svc, now)
			allServices = append(allServices, svc)
			continue
		}

		// Match live OS listener deterministically for any local port record.
		if d, ok := matchDiscoveredListener(rec, 0, discByPort[svc.Port], consumedDisc); ok && svc.Port > 0 {
			svc.Status = model.StatusRunning
			svc.IsSystem = d.IsSystem && rec.Mode == model.ModeDiscovered && !rec.Pinned && rec.CoverURL == "" && col == ""
			svc.PID = d.PID
			svc.ProcessName = d.ProcessName
			svc.ExePath = firstNonEmpty(d.ExePath, d.BundleExePath)
			svc.CommandLine = d.CommandLine
			svc.BindAddr = d.BindAddr
			svc.IsHTTP = d.IsHTTP
			svc.HasWebUI = d.HasWebUI
			svc.LaunchKind = d.LaunchKind
			svc.PortRole = d.PortRole
			svc.IconURL = d.IconURL
			if svc.AccentColor == "" {
				svc.AccentColor = d.AccentColor
			}
			svc.AutoGroup = d.AutoGroup
			svc.AutoGroupReason = d.AutoGroupReason
			svc.MemoryMB = d.MemoryMB
			svc.ProcessCount = d.ProcessCount
			svc.SharedPortCount = d.SharedPortCount
			svc.ProcessTree = d.ProcessTree
			svc.MemoryHistory = d.MemoryHistory
			svc.PageTitle = d.PageTitle
			svc.PageDescription = d.PageDescription
			svc.StartedAt = &d.FirstSeenAt
			if svc.CWD == "" {
				svc.CWD = d.CWD
			}
			if svc.Project == "" {
				svc.Project = d.Fingerprint.Project
			}
			svc.GitBranch = d.Fingerprint.GitBranch
			svc.IsWorktree = d.Fingerprint.IsWorktree
			svc.Framework = d.Fingerprint.Framework
			svc.AppKind = d.Fingerprint.AppKind
		} else if rec.Mode == model.ModeDiscovered {
			// Skip dead ghost cards when ephemeral auto-discovered ports restart on a new port.
			if !rec.Pinned {
				continue
			}
		}

		// Enrich git/framework metadata from CWD even while offline.
		if svc.CWD != "" && (svc.Framework == "" || svc.GitBranch == "") {
			fp := scanner.InferProject(svc.ProcessName, "", svc.CWD, svc.Command, svc.Port)
			if svc.Framework == "" {
				svc.Framework = fp.Framework
				svc.AppKind = fp.AppKind
			}
			if svc.GitBranch == "" {
				svc.GitBranch = fp.GitBranch
				svc.IsWorktree = fp.IsWorktree
			}
			if svc.Project == "" {
				svc.Project = fp.Project
			}
		}

		s.fillURLsAndTiming(&svc, now)
		allServices = append(allServices, svc)
	}

	// 2. Append remaining un-persisted auto-discovered local ports.
	seenSlugs := make(map[string]bool, len(allServices))
	for _, existing := range allServices {
		if existing.Slug != "" {
			seenSlugs[existing.Slug] = true
		}
	}
	for _, d := range discovered {
		discKey := fmt.Sprintf("%d:%d", d.Port, d.PID)
		if consumedDisc[discKey] {
			continue
		}
		name := d.Fingerprint.SuggestedName
		if name == "" {
			name = fmt.Sprintf("Port %d", d.Port)
		}
		slug := store.Slugify(fmt.Sprintf("%s-%d", name, d.Port))
		if slug == "" {
			slug = fmt.Sprintf("port-%d", d.Port)
		}
		if seenSlugs[slug] {
			slug = fmt.Sprintf("%s-%d", slug, d.PID)
		}
		seenSlugs[slug] = true

		inheritedCover := ""
		if d.AutoGroup != "" {
			inheritedCover = coverByName[strings.ToLower(d.AutoGroup)]
		}
		if inheritedCover == "" {
			inheritedCover = coverByName[strings.ToLower(name)]
		}
		inheritedCollection := ""
		if d.AutoGroup != "" {
			inheritedCollection = collectionByName[strings.ToLower(d.AutoGroup)]
		}
		if inheritedCollection == "" {
			inheritedCollection = collectionByName[strings.ToLower(name)]
		}

		svc := model.Service{
			ID:              fmt.Sprintf("disc-%d-%d", d.Port, d.PID),
			Slug:            slug,
			Name:            name,
			NodeID:          localNodeID,
			NodeName:        s.hostName,
			Mode:            model.ModeDiscovered,
			Status:          model.StatusRunning,
			IsSystem:        d.IsSystem && inheritedCollection == "",
			Port:            d.Port,
			BindAddr:        d.BindAddr,
			Protocol:        "http",
			IsHTTP:          d.IsHTTP,
			HasWebUI:        d.HasWebUI,
			LaunchKind:      d.LaunchKind,
			PortRole:        d.PortRole,
			PageTitle:       d.PageTitle,
			PageDescription: d.PageDescription,
			IconURL:         d.IconURL,
			CoverURL:        inheritedCover,
			AccentColor:     d.AccentColor,
			Collection:      inheritedCollection,
			AutoGroup:       d.AutoGroup,
			AutoGroupReason: d.AutoGroupReason,
			Project:         d.Fingerprint.Project,
			CWD:             d.CWD,
			ExePath:         firstNonEmpty(d.ExePath, d.BundleExePath),
			GitBranch:       d.Fingerprint.GitBranch,
			IsWorktree:      d.Fingerprint.IsWorktree,
			Framework:       d.Fingerprint.Framework,
			AppKind:         d.Fingerprint.AppKind,
			PID:             d.PID,
			ProcessName:     d.ProcessName,
			CommandLine:     d.CommandLine,
			MemoryMB:        d.MemoryMB,
			ProcessCount:    d.ProcessCount,
			SharedPortCount: d.SharedPortCount,
			ProcessTree:     d.ProcessTree,
			MemoryHistory:   d.MemoryHistory,
			StartedAt:       &d.FirstSeenAt,
			LastActiveAt:    &d.LastSeenAt,
			CreatedAt:       d.FirstSeenAt,
			UpdatedAt:       d.LastSeenAt,
		}
		s.fillURLsAndTiming(&svc, now)
		allServices = append(allServices, svc)
	}

	// 3. Merge remote cluster nodes & services with direct LAN URLs.
	remoteNodes, remoteServices := s.cluster.RemoteNodesAndServices()
	remoteAddrByID := make(map[string]string, len(remoteNodes))
	for _, rn := range remoteNodes {
		if rn.Address != "" {
			remoteAddrByID[rn.ID] = rn.Address
		}
	}
	for i := range remoteServices {
		rs := &remoteServices[i]
		if rs.Slug == "" {
			rs.Slug = store.Slugify(fmt.Sprintf("%s-%s-%d", rs.NodeName, rs.Name, rs.Port))
		}
		if host := remoteAddrByID[rs.NodeID]; host != "" && rs.Port > 0 {
			rs.DirectURL = fmt.Sprintf("http://%s:%d%s", host, rs.Port, normalizeDefaultPath(rs.DefaultPath))
		}
		allServices = append(allServices, *rs)
	}

	// 4. Final same-host equivalence unification across auto-discovered services.
	unifySnapshotAutoGroups(allServices)

	// 5. Sort deterministically with zero live-memory jitter:
	//    Pinned -> Non-System -> Mode (Bookmark > Saved > Discovered) -> Status -> Port asc -> BindAddr -> Name -> ID.
	sort.Slice(allServices, func(i, j int) bool {
		a, b := allServices[i], allServices[j]
		if a.Pinned != b.Pinned {
			return a.Pinned
		}
		if a.IsSystem != b.IsSystem {
			return !a.IsSystem
		}
		if ma, mb := modeRank(a.Mode), modeRank(b.Mode); ma != mb {
			return ma < mb
		}
		if ra, rb := statusRank(a.Status), statusRank(b.Status); ra != rb {
			return ra < rb
		}
		if a.Port != b.Port {
			return a.Port < b.Port
		}
		if a.BindAddr != b.BindAddr {
			return a.BindAddr < b.BindAddr
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})

	// 6. Compute deduplicated cluster and local-node telemetry so shared PIDs are never double-counted.
	totalRAM, usedRAM := scanner.HostMemoryMB()
	var stats model.ClusterStats
	var localSvcCount int
	var localSvcRAM float64
	countedGlobalPIDs := make(map[string]bool)
	countedLocalKeys := make(map[string]bool)

	addDedupServiceRAM := func(svc model.Service, counted map[string]bool, keyPrefix string) float64 {
		if len(svc.ProcessTree) > 0 {
			var added float64
			for _, node := range svc.ProcessTree {
				if node.PID == 0 {
					continue
				}
				k := fmt.Sprintf("%s:%d", keyPrefix, node.PID)
				if counted[k] {
					continue
				}
				counted[k] = true
				added += node.MemoryMB
			}
			return added
		}
		if svc.PID > 0 {
			k := fmt.Sprintf("%s:%d", keyPrefix, svc.PID)
			if counted[k] {
				return 0
			}
			counted[k] = true
		}
		return svc.MemoryMB
	}

	for _, svc := range allServices {
		if svc.IsSystem {
			stats.SystemServices++
			continue
		}
		if svc.Hidden {
			continue
		}
		stats.TotalServices++
		switch svc.Status {
		case model.StatusRunning, model.StatusStarting:
			stats.RunningServices++
			stats.TotalMemoryMB += addDedupServiceRAM(svc, countedGlobalPIDs, svc.NodeID)
		case model.StatusSleeping:
			stats.SleepingServices++
		}
		if svc.Mode == model.ModeManaged {
			stats.ManagedServices++
		} else if svc.Mode == model.ModeDiscovered {
			stats.DiscoveredServices++
		}
		if svc.Status == model.StatusRunning && svc.MemoryMB >= 350 && svc.IdleSeconds >= 1800 {
			stats.HeavyIdleCount++
		}
		if svc.NodeID == localNodeID {
			localSvcCount++
			if svc.Status == model.StatusRunning || svc.Status == model.StatusStarting {
				localSvcRAM += addDedupServiceRAM(svc, countedLocalKeys, localNodeID)
			}
		}
	}

	lanIP := "127.0.0.1"
	if ips := cluster.LocalLANIPs(); len(ips) > 0 {
		lanIP = ips[0]
	}

	localNode := model.Node{
		ID:            localNodeID,
		Name:          s.hostName,
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		Role:          "hub",
		Address:       lanIP,
		Online:        true,
		IsLocal:       true,
		TotalMemoryMB: totalRAM,
		UsedMemoryMB:  usedRAM,
		ServiceCount:  localSvcCount,
		TotalSvcRAMMB: round1(localSvcRAM),
		LastSeenAt:    now,
		Version:       s.version,
	}

	nodes := append([]model.Node{localNode}, remoteNodes...)
	for _, n := range nodes {
		if n.Online {
			stats.OnlineNodes++
		}
	}
	stats.TotalMemoryMB = round1(stats.TotalMemoryMB)

	return model.Snapshot{
		Version:      s.version,
		HubPort:      s.port,
		HubHost:      lanIP,
		ActiveUI:     s.store.ActiveUI(),
		AvailableUIs: s.store.ListExternalUIs(),
		Nodes:        nodes,
		Services:     allServices,
		Groups:       groups,
		CardOrder:    cardOrder,
		Stats:        stats,
		Timestamp:    now,
	}
}

func (s *Server) fillURLsAndTiming(svc *model.Service, now time.Time) {
	dp := normalizeDefaultPath(svc.DefaultPath)
	if rawTarget := strings.TrimSpace(svc.TargetURL); rawTarget != "" {
		svc.DirectURL = normalizeDirectURL(rawTarget)
	} else if svc.Port > 0 {
		host := scanner.ConnectHost(svc.BindAddr)
		svc.DirectURL = fmt.Sprintf("http://%s:%d%s", host, svc.Port, dp)
	}
	if svc.LaunchKind == "" {
		switch {
		case svc.Mode == model.ModeBookmark || svc.TargetURL != "":
			svc.LaunchKind = "web"
		case svc.HasWebUI || svc.Mode == model.ModeManaged || svc.Mode == model.ModeRegistered:
			svc.LaunchKind = "web"
		case svc.IsHTTP:
			svc.LaunchKind = "api"
		default:
			svc.LaunchKind = "tcp"
		}
	}
	if svc.Status == model.StatusRunning && svc.StartedAt != nil {
		svc.TotalUptimeS += int64(now.Sub(*svc.StartedAt).Seconds())
	}
	ref := svc.LastActiveAt
	if ref == nil {
		ref = svc.StartedAt
	}
	if ref != nil && svc.Status == model.StatusRunning {
		if idle := int64(now.Sub(*ref).Seconds()); idle > 0 {
			svc.IdleSeconds = idle
		}
	}
}

func normalizeDirectURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		return s
	}
	return "http://" + s
}

// parseLocalURL extracts a local port and path when a user bookmarks a loopback URL (e.g. http://127.0.0.1:3100/admin).
func parseLocalURL(raw string) (port int, defaultPath string) {
	norm := normalizeDirectURL(raw)
	u, err := url.Parse(norm)
	if err != nil {
		return 0, ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "0.0.0.0" {
		if pStr := u.Port(); pStr != "" {
			if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
				return p, u.Path
			}
		}
	}
	return 0, ""
}

func normalizeDefaultPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

func modeRank(m model.ServiceMode) int {
	switch m {
	case model.ModeBookmark:
		return 0
	case model.ModeRegistered, model.ModeManaged:
		return 1
	default:
		return 2
	}
}

func statusRank(st model.ServiceStatus) int {
	switch st {
	case model.StatusRunning:
		return 0
	case model.StatusStarting:
		return 1
	case model.StatusSleeping:
		return 2
	case model.StatusError:
		return 3
	default:
		return 4
	}
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// matchDiscoveredListener deterministically pairs a persisted record with its real OS listener,
// even when multiple processes bind the same port on different interfaces (e.g. 127.0.0.1:3456 vs 192.168.1.2:3456).
func matchDiscoveredListener(
	rec model.PersistedRecord,
	pid uint32,
	candidates []scanner.DiscoveredPort,
	consumed map[string]bool,
) (scanner.DiscoveredPort, bool) {
	if len(candidates) == 0 {
		return scanner.DiscoveredPort{}, false
	}
	if pid > 0 {
		for _, d := range candidates {
			key := fmt.Sprintf("%d:%d", d.Port, d.PID)
			if !consumed[key] && d.PID == pid {
				consumed[key] = true
				return d, true
			}
		}
	}

	bestIdx := -1
	bestScore := -1
	recName := strings.ToLower(strings.TrimSpace(rec.Name))
	recProj := strings.ToLower(strings.TrimSpace(rec.Project))
	recGroup := strings.ToLower(strings.TrimSpace(rec.Group))
	recCWD := strings.ToLower(strings.TrimSpace(rec.CWD))
	recCmd := strings.ToLower(strings.TrimSpace(rec.Command))

	for i, d := range candidates {
		key := fmt.Sprintf("%d:%d", d.Port, d.PID)
		if consumed[key] {
			continue
		}
		score := 0
		if recCmd != "" && d.CommandLine != "" {
			dCmd := strings.ToLower(d.CommandLine)
			if dCmd == recCmd {
				score += 100
			} else {
				for _, tok := range strings.Fields(recCmd) {
					tok = strings.Trim(tok, `"'`)
					if len(tok) >= 6 && !strings.HasPrefix(tok, "-") &&
						!strings.HasSuffix(tok, "node.exe") &&
						!strings.HasSuffix(tok, "python.exe") &&
						!strings.HasSuffix(tok, "cmd.exe") &&
						strings.Contains(dCmd, tok) {
						score += 25
						break
					}
				}
			}
		}
		if recCWD != "" && d.CWD != "" && strings.EqualFold(recCWD, d.CWD) {
			score += 30
		}
		if recName != "" && (strings.ToLower(d.Fingerprint.SuggestedName) == recName || strings.ToLower(d.AutoGroup) == recName) {
			score += 40
		}
		if recProj != "" && (strings.ToLower(d.Fingerprint.Project) == recProj || strings.ToLower(d.AutoGroup) == recProj) {
			score += 35
		}
		if recGroup != "" && strings.ToLower(d.AutoGroup) == recGroup {
			score += 25
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return scanner.DiscoveredPort{}, false
	}
	if len(candidates) > 1 && bestScore == 0 && rec.Mode == model.ModeDiscovered {
		return scanner.DiscoveredPort{}, false
	}
	best := candidates[bestIdx]
	consumed[fmt.Sprintf("%d:%d", best.Port, best.PID)] = true
	return best, true
}
