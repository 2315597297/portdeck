package server

import (
	"sort"
	"strings"

	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
)

// unifySnapshotAutoGroups performs a final same-host Union-Find equivalence pass over auto-discovered
// services (never overriding explicit user Group or merging across hosts/distinct dev projects).
//
// Equivalence signals:
//  1. Same case-insensitive AutoGroup (normalizes casing + propagates shared cover/icon/collection)
//  2. Same non-empty CoverURL across auto-discovered services with compatible project identity
//  3. Same canonical app-family stem across non-generic native executables (e.g. AppProxyCore + AppProxyHelperService -> AppProxy)
//  4. Same exact extracted native IconURL (/icons/...) across non-generic executables (same PE/.ico source on disk)
func unifySnapshotAutoGroups(services []model.Service) {
	n := len(services)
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

	eligible := make([]bool, n)
	native := make([]bool, n)
	stems := make([]string, n)
	for i, s := range services {
		if s.IsSystem || s.Hidden || strings.TrimSpace(s.Group) != "" || s.Port <= 0 || s.Mode == model.ModeBookmark {
			continue
		}
		eligible[i] = true
		isNat := s.ProcessName != "" && !scanner.IsGenericRuntimeProc(s.ProcessName)
		native[i] = isNat
		if isNat {
			st := strings.ToLower(scanner.CanonicalAppStem(firstNonEmpty(s.AutoGroup, s.ProcessName)))
			if len(st) >= 3 && !isGenericSnapshotStem(st) {
				stems[i] = st
			}
		}
	}

	for i := 0; i < n; i++ {
		if !eligible[i] {
			continue
		}
		for j := i + 1; j < n; j++ {
			if !eligible[j] {
				continue
			}
			a, b := services[i], services[j]
			if a.NodeID != b.NodeID {
				continue
			}

			// 1. Same AutoGroup
			if a.AutoGroup != "" && strings.EqualFold(a.AutoGroup, b.AutoGroup) {
				union(i, j)
				continue
			}

			// 2. Same canonical native app-family stem (e.g. AppProxyCore + AppProxyHelperService -> AppProxy)
			if native[i] && native[j] && stems[i] != "" && stems[i] == stems[j] {
				union(i, j)
				continue
			}

			// 3. Same extracted native /icons/... asset (identical PE .exe / bundle .ico file on disk)
			if native[i] && native[j] &&
				strings.HasPrefix(a.IconURL, "/icons/") && a.IconURL == b.IconURL &&
				compatibleProject(a.Project, b.Project) {
				union(i, j)
				continue
			}

			// 4. Same shared custom CoverURL across discovered services with compatible project identity
			if a.Mode == model.ModeDiscovered && b.Mode == model.ModeDiscovered &&
				a.CoverURL != "" && a.CoverURL == b.CoverURL &&
				compatibleProject(a.Project, b.Project) {
				union(i, j)
				continue
			}
		}
	}

	comps := make(map[int][]int)
	for i := range services {
		if !eligible[i] {
			continue
		}
		r := find(i)
		comps[r] = append(comps[r], i)
	}

	for _, idxs := range comps {
		if len(idxs) < 2 {
			continue
		}
		bestName := pickBestSnapshotGroupName(services, idxs)
		bestCover := ""
		bestIcon := ""
		bestAccent := ""
		bestCollection := ""
		distinctProcs := make(map[string]bool)

		for _, idx := range idxs {
			s := services[idx]
			if s.ProcessName != "" {
				distinctProcs[strings.ToLower(s.ProcessName)] = true
			}
			if bestCover == "" && s.CoverURL != "" {
				bestCover = s.CoverURL
			}
			if bestIcon == "" && s.IconURL != "" {
				bestIcon = s.IconURL
			}
			if bestAccent == "" && s.AccentColor != "" {
				bestAccent = s.AccentColor
			}
			if bestCollection == "" && s.Collection != "" {
				bestCollection = s.Collection
			}
		}

		for _, idx := range idxs {
			if bestName != "" {
				services[idx].AutoGroup = bestName
				if services[idx].AutoGroupReason == "" || services[idx].AutoGroupReason == "same_process" || len(distinctProcs) > 1 {
					services[idx].AutoGroupReason = "same_app"
				}
			}
			if services[idx].CoverURL == "" && bestCover != "" {
				services[idx].CoverURL = bestCover
			}
			if services[idx].IconURL == "" && bestIcon != "" {
				services[idx].IconURL = bestIcon
			}
			if services[idx].AccentColor == "" && bestAccent != "" {
				services[idx].AccentColor = bestAccent
			}
			if services[idx].Collection == "" && bestCollection != "" {
				services[idx].Collection = bestCollection
			}
		}
	}
}

func compatibleProject(a, b string) bool {
	pa := strings.TrimSpace(a)
	pb := strings.TrimSpace(b)
	return pa == "" || pb == "" || strings.EqualFold(pa, pb)
}

func isGenericSnapshotStem(low string) bool {
	switch low {
	case "web", "api", "app", "dev", "net", "sys", "win", "mac", "srv", "svc",
		"node", "python", "java", "go", "bun", "deno", "core", "service", "helper",
		"daemon", "agent", "server", "worker", "engine", "proxy", "host", "client", "local":
		return true
	}
	return false
}

func pickBestSnapshotGroupName(services []model.Service, idxs []int) string {
	type cand struct {
		name  string
		score int
	}
	var cands []cand
	seen := make(map[string]bool)
	add := func(name string, score int) {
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
		s := services[idx]
		baseScore := 0
		if s.AutoGroupReason == "same_app" {
			baseScore += 40
		}
		if s.ExePath != "" && !scanner.IsHelperOrDaemonBinary(s.ExePath) {
			baseScore += 20
		}
		if s.AutoGroup != "" {
			stem := scanner.CanonicalAppStem(s.AutoGroup)
			if strings.EqualFold(stem, s.AutoGroup) {
				add(s.AutoGroup, baseScore+30)
			} else {
				add(stem, baseScore+25)
				add(s.AutoGroup, baseScore+5)
			}
		}
		if s.ProcessName != "" && !scanner.IsGenericRuntimeProc(s.ProcessName) {
			stem := scanner.CanonicalAppStem(s.ProcessName)
			if len(stem) >= 3 && !isGenericSnapshotStem(strings.ToLower(stem)) {
				add(stem, baseScore+15)
			}
		}
		if s.Name != "" {
			stem := scanner.CanonicalAppStem(s.Name)
			if len(stem) >= 3 && !isGenericSnapshotStem(strings.ToLower(stem)) {
				add(stem, baseScore+10)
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
