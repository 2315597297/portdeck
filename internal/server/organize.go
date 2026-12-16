package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/2315597297/portdeck/internal/mcp"
	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/store"
)

// --- Passive MCP Backend & Deck Organization ---

func (s *Server) resolveOrCreateCollection(val string) string {
	v := strings.TrimSpace(val)
	if v == "" {
		return ""
	}
	if g, ok := s.store.FindGroup(v); ok {
		return g.ID
	}
	if created, err := s.store.CreateGroup(v, ""); err == nil {
		return created.ID
	}
	return ""
}

// EnsureGroup creates a deck group or returns the existing case-insensitive match.
func (s *Server) EnsureGroup(name, color string) (model.DeckGroup, error) {
	grp, err := s.store.CreateGroup(name, color)
	if err != nil {
		return model.DeckGroup{}, err
	}
	s.scheduleBroadcast()
	return grp, nil
}

// SaveBookmark persists a direct URL or local port shortcut and merges with existing records if matched.
func (s *Server) SaveBookmark(ctx context.Context, req mcp.BookmarkParams) (model.Service, error) {
	resolvedCover := strings.TrimSpace(req.CoverURL)
	if resolvedCover != "" {
		imported, err := s.importCoverSource(resolvedCover, mcp.IsLocalRequest(ctx))
		if err != nil {
			return model.Service{}, err
		}
		resolvedCover = imported
	}

	targetURL := normalizeDirectURL(req.URL)
	port := req.Port
	defaultPath := req.DefaultPath
	if targetURL != "" && port <= 0 {
		if p, dp := parseLocalURL(targetURL); p > 0 {
			port = p
			if defaultPath == "" {
				defaultPath = dp
			}
		}
	}

	colID := s.resolveOrCreateCollection(req.Collection)

	rec := model.PersistedRecord{
		Name:        strings.TrimSpace(req.Name),
		Slug:        store.Slugify(req.Name),
		NodeID:      s.store.NodeID(),
		Mode:        model.ModeBookmark,
		Port:        port,
		TargetURL:   targetURL,
		DefaultPath: defaultPath,
		Collection:  colID,
		Group:       req.Group,
		Project:     req.Project,
		Session:     req.Session,
		CWD:         req.CWD,
		Agent:       req.Agent,
		JumpURL:     req.JumpURL,
		Note:        req.Note,
		Tags:        req.Tags,
		CoverURL:    resolvedCover,
	}
	if port > 0 {
		rec.MatchKey = fmt.Sprintf("port:%d", port)
	}
	if existing, ok := s.store.FindBySlug(req.Name); ok {
		rec.ID = existing.ID
		rec.CoverURL = firstNonEmpty(resolvedCover, existing.CoverURL)
		rec.CoverPreset = existing.CoverPreset
		rec.Collection = firstNonEmpty(colID, existing.Collection)
		rec.Group = firstNonEmpty(req.Group, existing.Group)
		rec.DefaultPath = firstNonEmpty(defaultPath, existing.DefaultPath)
		rec.TargetURL = firstNonEmpty(targetURL, existing.TargetURL)
		rec.Note = firstNonEmpty(req.Note, existing.Note)
		rec.Pinned = existing.Pinned
	} else if port > 0 {
		if existing, ok := s.store.FindByMatchKey(s.store.NodeID(), port, req.CWD); ok {
			rec.ID = existing.ID
			rec.CoverURL = firstNonEmpty(resolvedCover, existing.CoverURL)
			rec.Collection = firstNonEmpty(colID, existing.Collection)
			rec.Group = firstNonEmpty(req.Group, existing.Group)
			rec.DefaultPath = firstNonEmpty(defaultPath, existing.DefaultPath)
			rec.TargetURL = firstNonEmpty(targetURL, existing.TargetURL)
			rec.Note = firstNonEmpty(req.Note, existing.Note)
			rec.Pinned = existing.Pinned
		}
	}
	now := time.Now()
	rec.LastActiveAt = &now

	saved, err := s.store.UpsertRecord(rec)
	if err != nil {
		return model.Service{}, err
	}
	s.scanner.ScanNow()
	s.scheduleBroadcast()
	return s.findServiceInSnapshot(saved.ID)
}

// TriggerScan runs an immediate port scan and notifies SSE clients.
func (s *Server) TriggerScan() {
	s.scanner.ScanNow()
	s.scheduleBroadcast()
}

func (s *Server) findServiceInSnapshot(id string) (model.Service, error) {
	snap := s.GetSnapshot()
	for _, svc := range snap.Services {
		if svc.ID == id {
			return svc, nil
		}
	}
	return model.Service{}, fmt.Errorf("service %s not found", id)
}

func (s *Server) resolveService(idOrSlug string) (model.Service, bool) {
	snap := s.GetSnapshot()
	q := strings.ToLower(strings.TrimSpace(idOrSlug))
	for _, svc := range snap.Services {
		if strings.ToLower(svc.ID) == q || strings.ToLower(svc.Slug) == q || strings.ToLower(svc.Name) == q {
			return svc, true
		}
	}
	return model.Service{}, false
}

// redirectLegacySlug handles old /go/<slug> bookmarks passively with a direct 302 redirect.
// It never starts, wakes, or intercepts any process.
func (s *Server) redirectLegacySlug(w http.ResponseWriter, r *http.Request, slug, stripPrefix string) {
	svc, ok := s.resolveService(slug)
	if !ok || svc.DirectURL == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	dest := svc.DirectURL
	if rest := strings.TrimPrefix(r.URL.Path, stripPrefix); rest != "" && rest != "/" {
		dest = strings.TrimRight(dest, "/") + rest
	}
	if r.URL.RawQuery != "" {
		dest += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, dest, http.StatusFound)
}

// BatchOrganize applies bulk grouping, renaming, cover, or visibility updates across services.
func (s *Server) BatchOrganize(ctx context.Context, items []model.OrganizeAction) (int, error) {
	return s.batchOrganize(items, mcp.IsLocalRequest(ctx))
}

func (s *Server) batchOrganize(items []model.OrganizeAction, allowLocalCover bool) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	snap := s.GetSnapshot()
	updated := 0
	// Cache newly created record IDs within this batch so repeated actions on
	// the same unpersisted discovered service update a single record.
	persistedIDs := make(map[string]string)

	for _, item := range items {
		idx, ok := matchServiceTargetIndex(snap.Services, item.Target, persistedIDs)
		if !ok {
			continue
		}
		svc := snap.Services[idx]
		lookupID := svc.ID
		if mapped, ok := persistedIDs[svc.ID]; ok {
			lookupID = mapped
		}
		rec, exists := s.store.GetRecord(lookupID)
		if !exists && svc.Port > 0 {
			if existing, ok := s.store.FindByMatchKey(svc.NodeID, svc.Port, svc.CWD); ok {
				rec = existing
				exists = true
			}
		}
		if !exists {
			rec = model.PersistedRecord{
				Name:        svc.Name,
				Slug:        store.Slugify(svc.Name),
				NodeID:      svc.NodeID,
				Mode:        svc.Mode,
				Port:        svc.Port,
				MatchKey:    fmt.Sprintf("port:%d", svc.Port),
				Collection:  svc.Collection,
				Group:       svc.Group,
				AutoGroup:   svc.AutoGroup,
				Project:     svc.Project,
				Session:     svc.Session,
				Agent:       svc.Agent,
				JumpURL:     svc.JumpURL,
				CWD:         svc.CWD,
				Command:     svc.CommandLine,
				DefaultPath: svc.DefaultPath,
				TargetURL:   svc.TargetURL,
				Note:        svc.Note,
				CoverURL:    svc.CoverURL,
				CoverPreset: svc.CoverPreset,
				AccentColor: svc.AccentColor,
			}
		} else if rec.AutoGroup == "" && svc.AutoGroup != "" {
			rec.AutoGroup = svc.AutoGroup
		}

		if item.Name != "" {
			rec.Name = item.Name
		}
		if item.ClearGroup {
			rec.Group = ""
		} else if item.Group != "" {
			rec.Group = item.Group
		}
		if item.ClearCollection {
			rec.Collection = ""
		} else if item.Collection != "" {
			rec.Collection = s.resolveOrCreateCollection(item.Collection)
		}
		if item.Project != "" {
			rec.Project = item.Project
		}
		if item.Session != "" {
			rec.Session = item.Session
		}
		if item.Note != "" {
			rec.Note = item.Note
		}
		if item.CoverURL != "" {
			imported, err := s.importCoverSource(item.CoverURL, allowLocalCover)
			if err != nil {
				return updated, err
			}
			rec.CoverURL = imported
		}
		if item.CoverPreset != "" {
			rec.CoverPreset = item.CoverPreset
		}
		if item.AccentColor != "" {
			rec.AccentColor = item.AccentColor
		}
		if item.Pinned != nil {
			rec.Pinned = *item.Pinned
		}
		if item.Hidden != nil {
			rec.Hidden = *item.Hidden
		}

		if saved, err := s.store.UpsertRecord(rec); err == nil {
			persistedIDs[svc.ID] = saved.ID
			// Keep name/slug/group/collection aligned so later items in the same batch
			// can target this service by its updated name or slug while preserving its original ID.
			snap.Services[idx].Name = saved.Name
			snap.Services[idx].Slug = saved.Slug
			snap.Services[idx].Collection = saved.Collection
			snap.Services[idx].Group = saved.Group
			updated++
		}
	}

	if updated > 0 {
		s.scheduleBroadcast()
	}
	return updated, nil
}

// ApplyCoverFromSource imports a local image file or remote URL into ~/.portdeck/covers/
// and applies it to a single service or every service belonging to a deck group, stack group, or project.
func (s *Server) ApplyCoverFromSource(ctx context.Context, target, source string, isGroup bool) (string, int, error) {
	return s.applyCoverFromSource(target, source, isGroup, mcp.IsLocalRequest(ctx))
}

func (s *Server) applyCoverFromSource(target, source string, isGroup, allowLocalFile bool) (string, int, error) {
	coverURL, err := s.importCoverSource(source, allowLocalFile)
	if err != nil {
		return "", 0, err
	}

	snap := s.GetSnapshot()
	var items []model.OrganizeAction
	if isGroup {
		q := strings.ToLower(strings.TrimSpace(target))
		matchedColID := ""
		if grp, ok := s.store.FindGroup(target); ok {
			matchedColID = grp.ID
		}
		for _, svc := range snap.Services {
			if (matchedColID != "" && svc.Collection == matchedColID) ||
				strings.ToLower(svc.Collection) == q ||
				strings.ToLower(svc.Group) == q ||
				strings.ToLower(svc.AutoGroup) == q ||
				strings.ToLower(svc.Project) == q {
				items = append(items, model.OrganizeAction{Target: svc.ID, CoverURL: coverURL})
			}
		}
	} else {
		items = append(items, model.OrganizeAction{Target: target, CoverURL: coverURL})
	}
	if len(items) == 0 {
		return coverURL, 0, fmt.Errorf("no matching services for %q", target)
	}
	n, err := s.batchOrganize(items, allowLocalFile)
	return coverURL, n, err
}

func isAllowedImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".ico":
		return true
	default:
		return false
	}
}

func (s *Server) importCoverSource(source string, allowLocalFile bool) (string, error) {
	src := strings.TrimSpace(source)
	if src == "" {
		return "", fmt.Errorf("empty cover source")
	}
	if strings.HasPrefix(src, "/covers/") || strings.HasPrefix(src, "/icons/") {
		if strings.Contains(src, "..") {
			return "", fmt.Errorf("invalid asset path")
		}
		return src, nil
	}

	low := strings.ToLower(src)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		client := &http.Client{Timeout: 12 * time.Second}
		resp, err := client.Get(src)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return "", fmt.Errorf("download cover HTTP %d", resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxCoverUploadBytes))
		if err != nil {
			return "", err
		}
		ext := extFromContentTypeOrPath(resp.Header.Get("Content-Type"), src)
		fname := "cover-" + store.RandomHex(6) + ext
		if err := os.WriteFile(filepath.Join(s.store.CoverDir(), fname), data, 0o644); err != nil {
			return "", err
		}
		return "/covers/" + fname, nil
	}

	if !allowLocalFile {
		return "", fmt.Errorf("local cover file import is restricted to localhost")
	}
	ext := strings.ToLower(filepath.Ext(src))
	if !isAllowedImageExt(ext) {
		return "", fmt.Errorf("unsupported local cover image extension %q (allowed: png, jpg, jpeg, webp, gif, svg, ico)", ext)
	}
	st, err := os.Stat(src)
	if err != nil {
		return "", fmt.Errorf("read local cover file %q: %w", src, err)
	}
	if st.IsDir() {
		return "", fmt.Errorf("cover source %q is a directory", src)
	}
	if st.Size() > maxCoverUploadBytes {
		return "", fmt.Errorf("local cover file exceeds 8 MB limit")
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("read local cover file %q: %w", src, err)
	}
	fname := "cover-" + store.RandomHex(6) + ext
	if err := os.WriteFile(filepath.Join(s.store.CoverDir(), fname), data, 0o644); err != nil {
		return "", err
	}
	return "/covers/" + fname, nil
}

func extFromContentTypeOrPath(ct, p string) string {
	ct = strings.ToLower(ct)
	switch {
	case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
		return ".jpg"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "svg"):
		return ".svg"
	case strings.Contains(ct, "png"):
		return ".png"
	}
	ext := strings.ToLower(filepath.Ext(strings.Split(p, "?")[0]))
	if isAllowedImageExt(ext) {
		return ext
	}
	return ".png"
}

func matchServiceTargetIndex(list []model.Service, target string, persistedIDs map[string]string) (int, bool) {
	q := strings.ToLower(strings.TrimSpace(target))
	portToken := strings.TrimPrefix(strings.TrimPrefix(q, "port:"), ":")
	qPort, portErr := strconv.Atoi(portToken)
	for i, s := range list {
		if strings.ToLower(s.ID) == q || strings.ToLower(s.Slug) == q || strings.ToLower(s.Name) == q {
			return i, true
		}
		if mapped, ok := persistedIDs[s.ID]; ok && strings.ToLower(mapped) == q {
			return i, true
		}
		if portErr == nil && qPort > 0 && s.Port == qPort {
			return i, true
		}
	}
	return -1, false
}

func (s *Server) handleBatchOrganize(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items []model.OrganizeAction `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	n, err := s.batchOrganize(body.Items, isLocalRequest(r))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"updated": n, "snapshot": s.GetSnapshot()})
}

func (s *Server) handleFetchCover(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Target  string `json:"target"`
		Source  string `json:"source"`
		IsGroup bool   `json:"is_group"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	url, count, err := s.applyCoverFromSource(body.Target, body.Source, body.IsGroup, isLocalRequest(r))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": url, "updated": count})
}
