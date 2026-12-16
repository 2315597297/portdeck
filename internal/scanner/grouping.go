package scanner

import (
	"sort"
	"strings"
)

// ComputeAutoGroup applies OS and project rules to determine whether multiple ports belong
// to the same application or project across Windows, macOS, and Linux.
//
// Signal priority:
//  1. Service Registry & Process-Tree Lineage (preserves elevated/SYSTEM parent-child links when OpenProcess fails)
//  2. Generic Runtime Project Folder (node/python/go/java with no desktop app ancestor -> project root)
//  3. Install Bundle Root & Running Peer GUI Discovery (e.g. AppProxyHelperService + AppProxyCore + AppProxy.exe -> AppProxy)
//  4. Structural App-Family Stem Canonicalization (fallback when an elevated service has no readable path)
//  5. Project Root / Normalized Process Name
func ComputeAutoGroup(
	pid uint32,
	procName, exePath, cwd, cmdLine, project, suggestedName string,
	byPID map[uint32]procEntry,
	exeCache map[uint32]string,
) (autoGroup string, reason string, bundleExe string, rootPID uint32) {
	// Resolve executable path via OS Service Registry fallback if OpenProcess was blocked.
	effExe := exePath
	if effExe == "" && !isProcessTreeBarrier(procName) {
		effExe = LookupServiceExePath(procName)
	}

	// 1. Walk up the ancestor process chain to find the highest non-barrier desktop or service root.
	//    Preserve rootPID and rootProcName even when OpenProcess cannot read an elevated parent's ExePath.
	rootPID = pid
	rootProcName := procName
	rootExe := effExe
	cur := pid
	for depth := 0; depth < 6 && cur > 0; depth++ {
		entry, ok := byPID[cur]
		if !ok || entry.PPID == 0 || entry.PPID == cur {
			break
		}
		parent, pok := byPID[entry.PPID]
		if !pok || isProcessTreeBarrier(parent.Name) {
			break
		}
		rootPID = parent.PID
		rootProcName = parent.Name
		pExe, cached := exeCache[parent.PID]
		if !cached {
			pExe, _, _ = ReadProcessDetails(parent.PID)
			if pExe == "" {
				pExe = LookupServiceExePath(parent.Name)
			}
			exeCache[parent.PID] = pExe
		}
		if pExe != "" && !strings.Contains(strings.ToLower(pExe), `\windows\`) {
			rootExe = pExe
		}
		cur = parent.PID
	}

	// 2. If running via a generic runtime (node/python/go/java) with no desktop app ancestor, group by project folder.
	if isGenericRuntimeProc(procName) && rootPID == pid && strings.EqualFold(rootExe, effExe) {
		if project != "" {
			return project, "same_project", "", 0
		}
		if suggestedName != "" && !strings.EqualFold(suggestedName, strings.TrimSuffix(procName, ".exe")) {
			return suggestedName, "same_project", "", 0
		}
		return strings.TrimSuffix(procName, ".exe"), "same_process", "", 0
	}

	// 3. Extract the install bundle root from rootExe or effExe.
	resolvedName := ""
	resolvedExe := ""
	if rootExe != "" {
		if appName := extractAppBundleName(rootExe); appName != "" {
			resolvedName = appName
			resolvedExe = rootExe
		}
	}
	if resolvedName == "" && effExe != "" {
		if appName := extractAppBundleName(effExe); appName != "" {
			resolvedName = appName
			resolvedExe = effExe
		}
	}

	// 4. Cross-resolve against currently running peer GUI executables in byPID.
	//    If an elevated service has no readable path, this discovers its install bundle and GUI executable.
	//    If resolvedExe is a helper/service binary, this upgrades bundleExe to the user-facing GUI executable
	//    so icon extraction and focus-app target the main desktop binary.
	stemCandidate := CanonicalAppStem(firstNonEmpty(resolvedName, rootProcName, procName))
	if stemCandidate != "" && !isProcessTreeBarrier(stemCandidate) {
		if resolvedExe == "" || IsHelperOrDaemonBinary(resolvedExe) {
			if peerExe, peerName := findPeerAppBundleExe(stemCandidate, byPID, exeCache); peerExe != "" {
				resolvedExe = peerExe
				if resolvedName == "" && peerName != "" {
					resolvedName = peerName
				}
			}
		}
	}

	if resolvedName != "" {
		return resolvedName, "same_app", resolvedExe, rootPID
	}

	// 5. Same project root (for example, a custom binary compiled inside a project folder).
	if project != "" {
		return project, "same_project", effExe, rootPID
	}

	// 6. Structural app-family stem fallback for elevated services and parent-child daemon trees
	//    when no registry entry or readable executable path exists.
	if stemCandidate != "" {
		cleanProc := strings.TrimSuffix(strings.TrimSpace(procName), ".exe")
		if rootPID != pid || !strings.EqualFold(stemCandidate, cleanProc) {
			return beautifyAppName(stemCandidate), "same_app", resolvedExe, rootPID
		}
		return beautifyAppName(stemCandidate), "same_process", resolvedExe, rootPID
	}

	clean := strings.TrimSuffix(strings.TrimSpace(procName), ".exe")
	if clean != "" {
		return clean, "same_process", effExe, rootPID
	}
	return suggestedName, "same_process", effExe, rootPID
}

// findPeerAppBundleExe searches the live process snapshot for a readable peer GUI executable
// belonging to the same app family (e.g. AppProxy.exe for AppProxyCore/AppProxyHelperService,
// or tailscale for tailscaled).
func findPeerAppBundleExe(targetStem string, byPID map[uint32]procEntry, exeCache map[uint32]string) (peerExe string, peerAppName string) {
	want := strings.ToLower(strings.TrimSpace(targetStem))
	if len(want) < 3 || genericBareStems[want] {
		return "", ""
	}

	var fallbackExe, fallbackName string
	for p, entry := range byPID {
		if isProcessTreeBarrier(entry.Name) {
			continue
		}
		base := strings.TrimSuffix(strings.TrimSpace(entry.Name), ".exe")
		lowBase := strings.ToLower(base)
		candStem := strings.ToLower(CanonicalAppStem(base))

		matched := lowBase == want ||
			candStem == want ||
			(len(want) >= 4 && (lowBase+"d" == want || want+"d" == lowBase))
		if !matched {
			continue
		}

		pExe, cached := exeCache[p]
		if !cached {
			pExe, _, _ = ReadProcessDetails(p)
			exeCache[p] = pExe
		}
		if pExe == "" || strings.Contains(strings.ToLower(pExe), `\windows\`) {
			continue
		}
		appName := extractAppBundleName(pExe)
		if appName == "" {
			appName = beautifyAppName(CanonicalAppStem(base))
		}
		// Prefer the non-helper main GUI executable over helper/service binaries.
		if !IsHelperOrDaemonBinary(pExe) {
			return pExe, appName
		}
		if fallbackExe == "" {
			fallbackExe = pExe
			fallbackName = appName
		}
	}
	return fallbackExe, fallbackName
}

// UnifyDiscoveredGroups runs a deterministic Union-Find equivalence pass across local
// non-system discovered ports so ports linked by process-tree lineage, install bundle root,
// canonical app-family stem, or corroborated identical native icon bytes group into one app card.
func UnifyDiscoveredGroups(ports []DiscoveredPort) {
	n := len(ports)
	if n < 2 {
		return
	}

	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			if ra < rb {
				parent[rb] = ra
			} else {
				parent[ra] = rb
			}
		}
	}

	isNative := make([]bool, n)
	stems := make([]string, n)
	bundleRoots := make([]string, n)
	tokens := make([]map[string]bool, n)
	for i, p := range ports {
		if p.IsSystem {
			continue
		}
		// Generic runtimes without a desktop app bundle stay grouped strictly by their project.
		native := !isGenericRuntimeProc(p.ProcessName) || p.BundleExePath != ""
		isNative[i] = native
		if native {
			st := strings.ToLower(CanonicalAppStem(firstNonEmpty(p.AutoGroup, p.ProcessName)))
			if len(st) >= 3 && !genericBareStems[st] {
				stems[i] = st
			}
			exeForRoot := firstNonEmpty(p.BundleExePath, p.ExePath)
			if exeForRoot != "" {
				bundleRoots[i] = strings.ToLower(canonicalBundleRootDir(exeForRoot))
			}
			tokens[i] = extractIdentityTokens(p.ProcessName, p.AutoGroup, p.ExePath, p.BundleExePath)
		}
	}

	for i := 0; i < n; i++ {
		if ports[i].IsSystem || !isNative[i] {
			continue
		}
		for j := i + 1; j < n; j++ {
			if ports[j].IsSystem || !isNative[j] {
				continue
			}
			a, b := ports[i], ports[j]

			// Signal 1: Direct process-tree lineage (same non-zero RootPID or ancestor-descendant).
			if (a.RootPID > 0 && a.RootPID == b.RootPID) ||
				(a.PID > 0 && a.PID == b.RootPID) ||
				(b.PID > 0 && b.PID == a.RootPID) {
				union(i, j)
				continue
			}

			// Signal 2: Same canonical install bundle root directory.
			if bundleRoots[i] != "" && bundleRoots[i] == bundleRoots[j] {
				union(i, j)
				continue
			}

			// Signal 3: Same canonical app-family stem (e.g. AppProxyCore & AppProxyHelperService -> appproxy).
			if stems[i] != "" && stems[i] == stems[j] {
				union(i, j)
				continue
			}

			// Signal 4: Identical native executable icon content hash plus corroboration
			// (prevents false merges on default framework icons by requiring the same bundle or a shared token).
			if a.IconHash != "" && a.IconHash == b.IconHash &&
				(a.IconSource == "exe" || a.IconSource == "dir-ico") &&
				(b.IconSource == "exe" || b.IconSource == "dir-ico") {
				sameBundleExe := a.BundleExePath != "" && strings.EqualFold(a.BundleExePath, b.BundleExePath)
				if sameBundleExe || hasSharedToken(tokens[i], tokens[j]) {
					union(i, j)
					continue
				}
			}
		}
	}

	comps := make(map[int][]int)
	for i := range ports {
		if ports[i].IsSystem {
			continue
		}
		r := find(i)
		comps[r] = append(comps[r], i)
	}

	for _, idxs := range comps {
		if len(idxs) < 2 {
			continue
		}
		bestName := pickBestUnifiedGroupName(ports, idxs)
		bestIcon := ""
		bestAccent := ""
		bestHash := ""
		bestSource := ""
		bestBundle := ""
		for _, idx := range idxs {
			p := ports[idx]
			if bestIcon == "" && p.IconURL != "" {
				bestIcon = p.IconURL
				bestAccent = p.AccentColor
				bestHash = p.IconHash
				bestSource = p.IconSource
			}
			if p.BundleExePath != "" && (bestBundle == "" || (IsHelperOrDaemonBinary(bestBundle) && !IsHelperOrDaemonBinary(p.BundleExePath))) {
				bestBundle = p.BundleExePath
			}
		}

		for _, idx := range idxs {
			if bestName != "" {
				ports[idx].AutoGroup = bestName
				ports[idx].AutoGroupReason = "same_app"
			}
			if ports[idx].IconURL == "" && bestIcon != "" {
				ports[idx].IconURL = bestIcon
				ports[idx].AccentColor = bestAccent
				ports[idx].IconHash = bestHash
				ports[idx].IconSource = bestSource
			}
			if ports[idx].BundleExePath == "" && bestBundle != "" {
				ports[idx].BundleExePath = bestBundle
			}
		}
	}
}

func pickBestUnifiedGroupName(ports []DiscoveredPort, idxs []int) string {
	type cand struct {
		name  string
		score int
	}
	var cands []cand
	seen := make(map[string]bool)
	addCand := func(name string, score int) {
		clean := strings.TrimSpace(name)
		if clean == "" {
			return
		}
		low := strings.ToLower(clean)
		if seen[low] {
			return
		}
		seen[low] = true
		cands = append(cands, cand{name: clean, score: score})
	}

	for _, idx := range idxs {
		p := ports[idx]
		baseScore := 0
		if p.AutoGroupReason == "same_app" {
			baseScore += 40
		}
		if p.BundleExePath != "" && !IsHelperOrDaemonBinary(p.BundleExePath) {
			baseScore += 20
		}
		if p.AutoGroup != "" {
			stem := CanonicalAppStem(p.AutoGroup)
			if strings.EqualFold(stem, p.AutoGroup) {
				addCand(p.AutoGroup, baseScore+30)
			} else {
				addCand(beautifyAppName(stem), baseScore+25)
				addCand(p.AutoGroup, baseScore+5)
			}
		}
		if p.ProcessName != "" {
			stem := CanonicalAppStem(p.ProcessName)
			if len(stem) >= 3 && !genericBareStems[strings.ToLower(stem)] {
				addCand(beautifyAppName(stem), baseScore+15)
			}
		}
	}

	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		if len(cands[i].name) != len(cands[j].name) {
			return len(cands[i].name) < len(cands[j].name)
		}
		return strings.ToLower(cands[i].name) < strings.ToLower(cands[j].name)
	})
	return cands[0].name
}
