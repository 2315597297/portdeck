package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/2315597297/portdeck/internal/cluster"
	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
	"github.com/2315597297/portdeck/internal/store"
)

const (
	maxCoverUploadBytes = 8 * 1024 * 1024
	// Base64 expands 8 MB of raw bytes to ~10.67 MB; leave headroom for JSON wrapper fields.
	maxCoverJSONBodyBytes = (maxCoverUploadBytes*4)/3 + 128*1024
	staticAssetCSP        = "default-src 'none'; style-src 'unsafe-inline'; sandbox"
)

func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")

	switch {
	case path == "snapshot" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.GetSnapshot())

	case path == "events" && r.Method == http.MethodGet:
		s.serveSSE(w, r)

	case path == "scan" && r.Method == http.MethodPost:
		s.scanner.ScanNow()
		nodes, _ := s.cluster.RemoteNodesAndServices()
		for _, n := range nodes {
			if n.Online {
				go func(id string) {
					_, _ = s.cluster.CallNode(context.Background(), id, "scan", nil)
				}(n.ID)
			}
		}
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, s.GetSnapshot())

	case path == "services" && r.Method == http.MethodPost:
		s.handleCreateService(w, r)

	case path == "services/batch-organize" && r.Method == http.MethodPost:
		s.handleBatchOrganize(w, r)

	case strings.HasPrefix(path, "services/"):
		s.handleServiceItem(w, r, strings.TrimPrefix(path, "services/"))

	case path == "groups" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"groups": s.store.ListGroups()})

	case path == "groups" && r.Method == http.MethodPost:
		s.handleCreateGroup(w, r)

	case strings.HasPrefix(path, "groups/"):
		s.handleGroupItem(w, r, strings.TrimPrefix(path, "groups/"))

	case path == "deck/layout" && r.Method == http.MethodPost:
		s.handleDeckLayout(w, r)

	case path == "covers" && r.Method == http.MethodPost:
		s.handleUploadCover(w, r)

	case path == "covers/fetch" && r.Method == http.MethodPost:
		s.handleFetchCover(w, r)

	case path == "ui/themes" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"active": s.store.ActiveUI(),
			"themes": s.store.ListExternalUIs(),
			"ui_dir": s.store.UIDir(),
		})

	case path == "ui/active" && r.Method == http.MethodPost:
		var body struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.store.SetActiveUI(body.ID); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, map[string]string{"active": s.store.ActiveUI()})

	case path == "ui-contract" && r.Method == http.MethodGet:
		s.handleUIContract(w, r)

	case path == "locales" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"locales_dir": s.store.LocalesDir(),
			"external":    s.store.ListExternalLocales(),
		})

	case strings.HasPrefix(path, "locales/") && r.Method == http.MethodGet:
		code := strings.TrimPrefix(path, "locales/")
		raw, err := s.store.ReadExternalLocale(code)
		if err != nil {
			writeErr(w, http.StatusNotFound, "locale yaml not found")
			return
		}
		w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
		_, _ = w.Write(raw)

	case path == "cluster/join-token" && r.Method == http.MethodPost:
		var body struct {
			Label string `json:"label"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		tok := s.cluster.CreateJoinToken(body.Label)
		ips := cluster.LocalLANIPs()
		lanHost := "127.0.0.1"
		if len(ips) > 0 {
			lanHost = ips[0]
		}
		baseURL := fmt.Sprintf("http://%s:%d", lanHost, s.port)
		fw := cluster.CheckHostFirewall(s.port)
		writeJSON(w, http.StatusOK, map[string]any{
			"token":            tok.Token,
			"expires_at":       tok.ExpiresAt,
			"lan_ips":          ips,
			"join_url":         fmt.Sprintf("%s/join/%s", baseURL, tok.Token),
			"ps_cmd":           cluster.WindowsJoinCommand(baseURL, tok.Token),
			"cmd_download_url": fmt.Sprintf("%s/join/%s?script=cmd", baseURL, tok.Token),
			"sh_cmd":           cluster.UnixJoinCommand(baseURL, tok.Token),
			"firewall":         fw,
		})

	case path == "cluster/allow-firewall" && r.Method == http.MethodPost:
		if !isLocalRequest(r) {
			writeErr(w, http.StatusForbidden, "firewall configuration is restricted to localhost")
			return
		}
		if err := cluster.PromptFirewallAllow(s.port); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"firewall": cluster.CheckHostFirewall(s.port),
		})

	case (path == "cluster/binary" || strings.HasPrefix(path, "cluster/binary/")) && (r.Method == http.MethodGet || r.Method == http.MethodHead):
		s.cluster.ServeBinary(w, r)

	case strings.HasPrefix(path, "cluster/nodes/") && r.Method == http.MethodDelete:
		nodeID := strings.TrimPrefix(path, "cluster/nodes/")
		if err := s.store.DeletePairedNode(nodeID); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})

	default:
		writeErr(w, http.StatusNotFound, "unknown endpoint")
	}
}

func (s *Server) handleCreateService(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode        model.ServiceMode `json:"mode"`
		Name        string            `json:"name"`
		TargetURL   string            `json:"target_url"`
		URL         string            `json:"url"`
		Port        int               `json:"port"`
		CWD         string            `json:"cwd"`
		DefaultPath string            `json:"default_path"`
		Collection  string            `json:"collection"`
		Group       string            `json:"group"`
		Project     string            `json:"project"`
		Session     string            `json:"session"`
		Agent       string            `json:"agent"`
		JumpURL     string            `json:"jump_url"`
		Tags        []string          `json:"tags"`
		Note        string            `json:"note"`
		CoverURL    string            `json:"cover_url"`
		CoverPreset string            `json:"cover_preset"`
		AccentColor string            `json:"accent_color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}

	targetURL := normalizeDirectURL(firstNonEmpty(body.TargetURL, body.URL))
	port := body.Port
	defaultPath := body.DefaultPath
	if targetURL != "" && port <= 0 {
		if p, dp := parseLocalURL(targetURL); p > 0 {
			port = p
			if defaultPath == "" {
				defaultPath = dp
			}
		}
	}
	if targetURL == "" && port <= 0 {
		writeErr(w, http.StatusBadRequest, "either target_url or port is required")
		return
	}

	colID := s.resolveOrCreateCollection(body.Collection)

	rec := model.PersistedRecord{
		Name:        strings.TrimSpace(body.Name),
		Slug:        store.Slugify(body.Name),
		NodeID:      s.store.NodeID(),
		Mode:        model.ModeBookmark,
		Port:        port,
		TargetURL:   targetURL,
		DefaultPath: defaultPath,
		Collection:  colID,
		Group:       body.Group,
		Project:     body.Project,
		Session:     body.Session,
		CWD:         body.CWD,
		Agent:       body.Agent,
		JumpURL:     body.JumpURL,
		Tags:        body.Tags,
		Note:        body.Note,
		CoverURL:    body.CoverURL,
		CoverPreset: body.CoverPreset,
		AccentColor: body.AccentColor,
	}
	if port > 0 {
		rec.MatchKey = fmt.Sprintf("port:%d", port)
	}
	saved, err := s.store.UpsertRecord(rec)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.scanner.ScanNow()
	s.scheduleBroadcast()
	svc, _ := s.findServiceInSnapshot(saved.ID)
	writeJSON(w, http.StatusCreated, svc)
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	grp, err := s.store.CreateGroup(body.Name, body.Color)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.scheduleBroadcast()
	writeJSON(w, http.StatusCreated, map[string]any{"group": grp, "snapshot": s.GetSnapshot()})
}

func (s *Server) handleGroupItem(w http.ResponseWriter, r *http.Request, id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		writeErr(w, http.StatusBadRequest, "group id required")
		return
	}
	switch r.Method {
	case http.MethodPatch:
		var body struct {
			Name      *string `json:"name"`
			Color     *string `json:"color"`
			Collapsed *bool   `json:"collapsed"`
			Order     *int    `json:"order"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		grp, err := s.store.UpdateGroup(id, body.Name, body.Color, body.Collapsed, body.Order)
		if err != nil {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, map[string]any{"group": grp, "snapshot": s.GetSnapshot()})
	case http.MethodDelete:
		if err := s.store.DeleteGroup(id); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "snapshot": s.GetSnapshot()})
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleDeckLayout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CardOrder        *[]string `json:"card_order"`
		GroupOrder       *[]string `json:"group_order"`
		CreateGroupName  string    `json:"create_group_name"`
		CreateGroupColor string    `json:"create_group_color"`
		Assignments      []struct {
			ServiceIDs []string `json:"service_ids"`
			Collection string   `json:"collection"`
		} `json:"assignments"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	var createdGroup *model.DeckGroup
	if strings.TrimSpace(body.CreateGroupName) != "" {
		grp, err := s.store.CreateGroup(body.CreateGroupName, body.CreateGroupColor)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		createdGroup = &grp
	}

	persistedIDs := make(map[string]string)

	if len(body.Assignments) > 0 {
		snap := s.GetSnapshot()
		svcByID := make(map[string]model.Service, len(snap.Services))
		for _, sv := range snap.Services {
			svcByID[sv.ID] = sv
		}
		for _, assign := range body.Assignments {
			targetCol := strings.TrimSpace(assign.Collection)
			if targetCol == "__NEW__" && createdGroup != nil {
				targetCol = createdGroup.ID
			} else if targetCol != "" {
				targetCol = s.resolveOrCreateCollection(targetCol)
			}
			for _, sid := range assign.ServiceIDs {
				sid = strings.TrimSpace(sid)
				if sid == "" {
					continue
				}
				lookupID := sid
				if mapped, ok := persistedIDs[sid]; ok {
					lookupID = mapped
				}
				rec, exists := s.store.GetRecord(lookupID)
				sv, hasSvc := svcByID[sid]
				if !exists && hasSvc && sv.Port > 0 {
					if existing, ok := s.store.FindByMatchKey(sv.NodeID, sv.Port, sv.CWD); ok {
						rec = existing
						exists = true
					}
				}
				if !exists {
					if !hasSvc {
						continue
					}
					rec = model.PersistedRecord{
						Name:        sv.Name,
						Slug:        store.Slugify(sv.Name),
						NodeID:      sv.NodeID,
						Mode:        sv.Mode,
						Port:        sv.Port,
						MatchKey:    fmt.Sprintf("port:%d", sv.Port),
						Group:       sv.Group,
						AutoGroup:   sv.AutoGroup,
						Project:     sv.Project,
						CWD:         sv.CWD,
						Command:     sv.CommandLine,
						DefaultPath: sv.DefaultPath,
						TargetURL:   sv.TargetURL,
						CoverURL:    sv.CoverURL,
						CoverPreset: sv.CoverPreset,
						AccentColor: sv.AccentColor,
					}
				} else if hasSvc && rec.AutoGroup == "" && sv.AutoGroup != "" {
					rec.AutoGroup = sv.AutoGroup
				}
				rec.Collection = targetCol
				if saved, err := s.store.UpsertRecord(rec); err == nil {
					persistedIDs[sid] = saved.ID
				}
			}
		}
	}

	if body.CardOrder != nil || body.GroupOrder != nil {
		var co, goOrder []string
		if body.CardOrder != nil {
			co = make([]string, len(*body.CardOrder))
			for i, k := range *body.CardOrder {
				if mapped, ok := persistedIDs[k]; ok {
					co[i] = mapped
				} else {
					co[i] = k
				}
			}
		}
		if body.GroupOrder != nil {
			goOrder = *body.GroupOrder
		}
		if err := s.store.ApplyDeckLayout(co, goOrder, body.CardOrder != nil, body.GroupOrder != nil); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	s.scheduleBroadcast()
	res := map[string]any{"snapshot": s.GetSnapshot()}
	if createdGroup != nil {
		res["created_group"] = createdGroup
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleServiceItem(w http.ResponseWriter, r *http.Request, rest string) {
	parts := strings.Split(rest, "/")
	id := parts[0]
	sub := ""
	if len(parts) > 1 {
		sub = strings.Join(parts[1:], "/")
	}

	switch {
	case sub == "" && r.Method == http.MethodPatch:
		s.handlePatchService(w, r, id)
	case sub == "" && r.Method == http.MethodDelete:
		_ = s.store.DeleteRecord(id)
		s.scheduleBroadcast()
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	case sub == "action" && r.Method == http.MethodPost:
		s.handleServiceAction(w, r, id)
	default:
		writeErr(w, http.StatusNotFound, "unknown service endpoint")
	}
}

func (s *Server) handlePatchService(w http.ResponseWriter, r *http.Request, id string) {
	var patch struct {
		Name        *string            `json:"name"`
		Slug        *string            `json:"slug"`
		Mode        *model.ServiceMode `json:"mode"`
		Port        *int               `json:"port"`
		TargetURL   *string            `json:"target_url"`
		CWD         *string            `json:"cwd"`
		DefaultPath *string            `json:"default_path"`
		Collection  *string            `json:"collection"`
		Group       *string            `json:"group"`
		Project     *string            `json:"project"`
		Session     *string            `json:"session"`
		Agent       *string            `json:"agent"`
		JumpURL     *string            `json:"jump_url"`
		Tags        *[]string          `json:"tags"`
		Note        *string            `json:"note"`
		CoverURL    *string            `json:"cover_url"`
		CoverPreset *string            `json:"cover_preset"`
		AccentColor *string            `json:"accent_color"`
		Pinned      *bool              `json:"pinned"`
		Hidden      *bool              `json:"hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	rec, exists := s.store.GetRecord(id)
	if !exists {
		svc, ok := s.resolveService(id)
		if !ok {
			writeErr(w, http.StatusNotFound, "service not found")
			return
		}
		if existing, ok := s.store.GetRecord(svc.ID); ok {
			rec = existing
			exists = true
		} else if svc.Port > 0 {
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
	}

	if patch.Name != nil && strings.TrimSpace(*patch.Name) != "" {
		rec.Name = strings.TrimSpace(*patch.Name)
	}
	if patch.Slug != nil && strings.TrimSpace(*patch.Slug) != "" {
		rec.Slug = store.Slugify(*patch.Slug)
	}
	if patch.Mode != nil && *patch.Mode != model.ModeManaged {
		rec.Mode = *patch.Mode
	}
	if patch.Port != nil {
		rec.Port = *patch.Port
		if rec.Port > 0 {
			rec.MatchKey = fmt.Sprintf("port:%d", rec.Port)
		}
	}
	if patch.TargetURL != nil {
		rec.TargetURL = normalizeDirectURL(*patch.TargetURL)
	}
	if patch.CWD != nil {
		rec.CWD = *patch.CWD
	}
	if patch.DefaultPath != nil {
		rec.DefaultPath = *patch.DefaultPath
	}
	if patch.Collection != nil {
		if strings.TrimSpace(*patch.Collection) == "" {
			rec.Collection = ""
		} else {
			rec.Collection = s.resolveOrCreateCollection(*patch.Collection)
		}
	}
	if patch.Group != nil {
		rec.Group = *patch.Group
	}
	if patch.Project != nil {
		rec.Project = *patch.Project
	}
	if patch.Session != nil {
		rec.Session = *patch.Session
	}
	if patch.Agent != nil {
		rec.Agent = *patch.Agent
	}
	if patch.JumpURL != nil {
		rec.JumpURL = *patch.JumpURL
	}
	if patch.Tags != nil {
		rec.Tags = *patch.Tags
	}
	if patch.Note != nil {
		rec.Note = *patch.Note
	}
	if patch.CoverURL != nil {
		rec.CoverURL = *patch.CoverURL
	}
	if patch.CoverPreset != nil {
		rec.CoverPreset = *patch.CoverPreset
	}
	if patch.AccentColor != nil {
		rec.AccentColor = *patch.AccentColor
	}
	if patch.Pinned != nil {
		rec.Pinned = *patch.Pinned
	}
	if patch.Hidden != nil {
		rec.Hidden = *patch.Hidden
	}

	saved, err := s.store.UpsertRecord(rec)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.scheduleBroadcast()
	svc, _ := s.findServiceInSnapshot(saved.ID)
	writeJSON(w, http.StatusOK, svc)
}

func (s *Server) handleServiceAction(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Action string `json:"action"` // stop, kill, open_folder, focus_app
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	svc, ok := s.resolveService(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "service not found")
		return
	}

	// Remote node action dispatch.
	if svc.NodeID != s.store.NodeID() {
		res, err := s.cluster.CallNode(r.Context(), svc.NodeID, "control", map[string]any{
			"action": body.Action,
			"pid":    svc.PID,
			"cwd":    svc.CWD,
		})
		if err != nil || !res.OK {
			msg := "remote action failed"
			if err != nil {
				msg = err.Error()
			} else if res.Error != "" {
				msg = res.Error
			}
			writeErr(w, http.StatusBadGateway, msg)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	switch body.Action {
	case "stop", "kill":
		if svc.PID > 0 {
			if err := scanner.KillProcessTree(svc.PID); err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			s.scanner.ScanNow()
		}
	case "open_folder":
		if svc.CWD == "" {
			writeErr(w, http.StatusBadRequest, "working directory unknown for this service")
			return
		}
		if err := scanner.OpenFolder(svc.CWD); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	case "focus_app":
		exe := svc.ExePath
		if exe == "" {
			exe = firstExecutableFromCmd(firstNonEmpty(svc.CommandLine, svc.Command))
		}
		state, err := scanner.FocusOrLaunchApp(svc.PID, exe)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "state": state})
		return
	default:
		writeErr(w, http.StatusBadRequest, "unsupported action: "+body.Action)
		return
	}

	s.scheduleBroadcast()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func firstExecutableFromCmd(cmdLine string) string {
	s := strings.TrimSpace(cmdLine)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		if end := strings.Index(s[1:], `"`); end > 0 {
			return s[1 : 1+end]
		}
	}
	if idx := strings.IndexAny(s, " \t"); idx > 0 {
		return s[:idx]
	}
	return s
}

func (s *Server) handleUploadCover(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DataURL  string `json:"data_url"`
		Filename string `json:"filename"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxCoverJSONBodyBytes)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	parts := strings.SplitN(body.DataURL, ",", 2)
	if len(parts) != 2 {
		writeErr(w, http.StatusBadRequest, "invalid data_url")
		return
	}
	header := strings.ToLower(strings.TrimSpace(parts[0]))
	if !strings.HasPrefix(header, "data:image/") {
		writeErr(w, http.StatusBadRequest, "data_url must be an image")
		return
	}
	ext := ".png"
	switch {
	case strings.Contains(header, "image/jpeg"), strings.Contains(header, "image/jpg"):
		ext = ".jpg"
	case strings.Contains(header, "image/webp"):
		ext = ".webp"
	case strings.Contains(header, "image/gif"):
		ext = ".gif"
	case strings.Contains(header, "image/svg"):
		ext = ".svg"
	}
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid base64 image")
		return
	}
	if len(decoded) == 0 || len(decoded) > maxCoverUploadBytes {
		writeErr(w, http.StatusBadRequest, "cover image exceeds 8 MB limit")
		return
	}
	fname := "cover-" + store.RandomHex(6) + ext
	dst := filepath.Join(s.store.CoverDir(), fname)
	if err := os.WriteFile(dst, decoded, 0o644); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": "/covers/" + fname})
}

func (s *Server) serveCoverFile(w http.ResponseWriter, r *http.Request) {
	s.serveStaticDirFile(w, r, strings.TrimPrefix(r.URL.Path, "/covers/"), s.store.CoverDir())
}

func (s *Server) serveIconFile(w http.ResponseWriter, r *http.Request) {
	s.serveStaticDirFile(w, r, strings.TrimPrefix(r.URL.Path, "/icons/"), s.store.IconDir())
}

func (s *Server) serveStaticDirFile(w http.ResponseWriter, r *http.Request, rel, dir string) {
	if rel == "" || rel == "." || rel == ".." || strings.ContainsAny(rel, `/\`) {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(dir, rel)
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", staticAssetCSP)
	http.ServeFile(w, r, full)
}

func (s *Server) handleUIContract(w http.ResponseWriter, r *http.Request) {
	if s.contractPath != "" {
		if raw, err := os.ReadFile(s.contractPath); err == nil {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(raw)
			return
		}
	}
	if raw, err := os.ReadFile("ui-contract.json"); err == nil {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":     "2.0",
		"description": "PortDeck Headless Passive Console UI Contract",
		"endpoints": map[string]string{
			"snapshot":       "GET /api/v1/snapshot",
			"events_sse":     "GET /api/v1/events",
			"create_service": "POST /api/v1/services",
			"patch_service":  "PATCH /api/v1/services/:id",
			"batch_organize": "POST /api/v1/services/batch-organize",
			"service_action": "POST /api/v1/services/:id/action",
			"groups":         "GET/POST /api/v1/groups",
			"deck_layout":    "POST /api/v1/deck/layout",
			"scan":           "POST /api/v1/scan",
			"themes":         "GET /api/v1/ui/themes",
			"mcp":            "POST /mcp",
		},
	})
}
