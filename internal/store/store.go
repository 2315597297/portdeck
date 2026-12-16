package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/2315597297/portdeck/internal/model"
)

// Store manages atomic persistence under ~/.portdeck (zero CGO, human-readable).
type Store struct {
	mu         sync.RWMutex
	baseDir    string
	filePath   string
	coverDir   string
	iconDir    string
	uiDir      string
	localesDir string
	data       model.StoreData
}

// Open initializes or loads the PortDeck state store in baseDir (defaults to ~/.portdeck).
func Open(baseDir string) (*Store, error) {
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home dir: %w", err)
		}
		baseDir = filepath.Join(home, ".portdeck")
	}

	coverDir := filepath.Join(baseDir, "covers")
	iconDir := filepath.Join(baseDir, "icons")
	uiDir := filepath.Join(baseDir, "ui")
	localesDir := filepath.Join(baseDir, "locales")
	for _, d := range []string{baseDir, coverDir, iconDir, uiDir, localesDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", d, err)
		}
	}

	s := &Store{
		baseDir:    baseDir,
		filePath:   filepath.Join(baseDir, "state.json"),
		coverDir:   coverDir,
		iconDir:    iconDir,
		uiDir:      uiDir,
		localesDir: localesDir,
		data: model.StoreData{
			ActiveUI:    "builtin",
			Groups:      []model.DeckGroup{},
			CardOrder:   []string{},
			Records:     make(map[string]model.PersistedRecord),
			PairedNodes: make(map[string]model.PairedNode),
		},
	}

	if raw, err := os.ReadFile(s.filePath); err == nil && len(raw) > 0 {
		var loaded model.StoreData
		if err := json.Unmarshal(raw, &loaded); err == nil {
			s.data = loaded
			if s.data.Records == nil {
				s.data.Records = make(map[string]model.PersistedRecord)
			}
			if s.data.PairedNodes == nil {
				s.data.PairedNodes = make(map[string]model.PairedNode)
			}
			if s.data.Groups == nil {
				s.data.Groups = []model.DeckGroup{}
			}
			if s.data.CardOrder == nil {
				s.data.CardOrder = []string{}
			}
			if s.data.ActiveUI == "" {
				s.data.ActiveUI = "builtin"
			}
		}
	}

	if s.data.NodeID == "" {
		s.data.NodeID = "node-" + RandomHex(4)
		_ = s.saveLocked()
	}

	return s, nil
}

func (s *Store) BaseDir() string    { return s.baseDir }
func (s *Store) CoverDir() string   { return s.coverDir }
func (s *Store) IconDir() string    { return s.iconDir }
func (s *Store) UIDir() string      { return s.uiDir }
func (s *Store) LocalesDir() string { return s.localesDir }

// ListExternalLocales scans ~/.portdeck/locales/*.yaml (or .yml) so extra languages can be dropped in with zero rebuild.
func (s *Store) ListExternalLocales() []map[string]string {
	var out []map[string]string
	entries, err := os.ReadDir(s.localesDir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".yaml") && !strings.HasSuffix(lower, ".yml") {
			continue
		}
		ext := filepath.Ext(name)
		code := strings.TrimSuffix(name, ext)
		label := code
		// Peek meta.name if present in first lines
		if raw, err := os.ReadFile(filepath.Join(s.localesDir, name)); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				trim := strings.TrimSpace(line)
				if strings.HasPrefix(trim, "name:") {
					val := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trim, "name:")), `"'`)
					if val != "" {
						label = val
						break
					}
				}
			}
		}
		out = append(out, map[string]string{
			"code":   code,
			"name":   label,
			"source": "external",
			"file":   name,
		})
	}
	return out
}

// ReadExternalLocale returns the raw YAML bytes of an external locale pack in ~/.portdeck/locales/.
func (s *Store) ReadExternalLocale(code string) ([]byte, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" || strings.ContainsAny(trimmed, `/\`) || trimmed == "." || trimmed == ".." {
		return nil, os.ErrNotExist
	}
	clean := filepath.Base(trimmed)
	for _, ext := range []string{".yaml", ".yml", ".YAML", ".YML"} {
		p := filepath.Join(s.localesDir, clean+ext)
		if raw, err := os.ReadFile(p); err == nil {
			return raw, nil
		}
	}
	return nil, os.ErrNotExist
}

func (s *Store) NodeID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.NodeID
}

func (s *Store) ActiveUI() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.ActiveUI
}

func (s *Store) SetActiveUI(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		id = "builtin"
	}
	s.data.ActiveUI = id
	return s.saveLocked()
}

// ListExternalUIs scans ~/.portdeck/ui/* for directories containing index.html.
func (s *Store) ListExternalUIs() []model.UIThemeInfo {
	out := []model.UIThemeInfo{
		{
			ID:          "builtin",
			Name:        "PortDeck Studio (Built-in)",
			Source:      "builtin",
			Description: "Official dark and light dual-mode console",
		},
	}

	entries, err := os.ReadDir(s.uiDir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(s.uiDir, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err != nil {
			continue
		}
		info := model.UIThemeInfo{
			ID:          e.Name(),
			Name:        e.Name(),
			Source:      "external",
			Path:        dir,
			Description: "External custom UI loaded from ~/.portdeck/ui/" + e.Name(),
		}
		// Optional theme.json manifest
		if raw, err := os.ReadFile(filepath.Join(dir, "theme.json")); err == nil {
			var meta struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			}
			if json.Unmarshal(raw, &meta) == nil {
				if meta.Name != "" {
					info.Name = meta.Name
				}
				if meta.Description != "" {
					info.Description = meta.Description
				}
			}
		}
		out = append(out, info)
	}
	return out
}

func (s *Store) ResolveUIDir(id string) string {
	if id == "" || id == "builtin" {
		return ""
	}
	clean := filepath.Base(id)
	dir := filepath.Join(s.uiDir, clean)
	if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
		return dir
	}
	return ""
}

func (s *Store) ListRecords() []model.PersistedRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.PersistedRecord, 0, len(s.data.Records))
	for _, r := range s.data.Records {
		out = append(out, r)
	}
	return out
}

func (s *Store) GetRecord(id string) (model.PersistedRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.data.Records[id]
	return r, ok
}

func (s *Store) FindBySlug(slug string) (model.PersistedRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slug = strings.ToLower(strings.TrimSpace(slug))
	for _, r := range s.data.Records {
		if strings.ToLower(r.Slug) == slug || strings.ToLower(r.Name) == slug || r.ID == slug {
			return r, true
		}
	}
	return model.PersistedRecord{}, false
}

func (s *Store) FindByMatchKey(nodeID string, port int, cwd string) (model.PersistedRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	portKey := fmt.Sprintf("port:%d", port)
	var portMatch *model.PersistedRecord
	for _, r := range s.data.Records {
		if r.NodeID != "" && r.NodeID != nodeID {
			continue
		}
		if cwd != "" && r.CWD != "" && strings.EqualFold(filepath.Clean(r.CWD), filepath.Clean(cwd)) && r.Port == port {
			rec := r
			return rec, true
		}
		if r.MatchKey == portKey || (r.Port == port && r.Port > 0) {
			rec := r
			portMatch = &rec
		}
	}
	if portMatch != nil {
		return *portMatch, true
	}
	return model.PersistedRecord{}, false
}

func (s *Store) UpsertRecord(rec model.PersistedRecord) (model.PersistedRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if rec.ID == "" {
		rec.ID = "svc-" + RandomHex(5)
	}
	if existing, ok := s.data.Records[rec.ID]; ok {
		if rec.CreatedAt.IsZero() {
			rec.CreatedAt = existing.CreatedAt
		}
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = now
	}
	rec.UpdatedAt = now
	if rec.Slug == "" {
		rec.Slug = Slugify(rec.Name)
	}
	if rec.Slug == "" {
		rec.Slug = rec.ID
	}
	// Deduplicate slug if colliding with a different record
	rec.Slug = s.uniqueSlugLocked(rec.Slug, rec.ID)
	if rec.NodeID == "" {
		rec.NodeID = s.data.NodeID
	}
	s.data.Records[rec.ID] = rec
	if err := s.saveLocked(); err != nil {
		return rec, err
	}
	return rec, nil
}

func (s *Store) DeleteRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data.Records, id)
	return s.saveLocked()
}

// --- User-Defined Deck Groups & Custom Card Ordering ---

func (s *Store) ListGroups() []model.DeckGroup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.DeckGroup, len(s.data.Groups))
	copy(out, s.data.Groups)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out
}

func (s *Store) FindGroup(idOrName string) (model.DeckGroup, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(idOrName))
	if q == "" {
		return model.DeckGroup{}, false
	}
	for _, g := range s.data.Groups {
		if strings.ToLower(g.ID) == q || strings.ToLower(strings.TrimSpace(g.Name)) == q {
			return g, true
		}
	}
	return model.DeckGroup{}, false
}

// CreateGroup creates a new DeckGroup or returns the existing one if a case-insensitive name match already exists.
func (s *Store) CreateGroup(name, color string) (model.DeckGroup, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return model.DeckGroup{}, fmt.Errorf("group name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range s.data.Groups {
		if strings.EqualFold(strings.TrimSpace(g.Name), clean) {
			return g, nil
		}
	}
	if strings.TrimSpace(color) == "" {
		palette := []string{"orange", "emerald", "amber", "cyan", "rose", "zinc"}
		color = palette[len(s.data.Groups)%len(palette)]
	}
	maxOrder := -1
	for _, g := range s.data.Groups {
		if g.Order > maxOrder {
			maxOrder = g.Order
		}
	}
	grp := model.DeckGroup{
		ID:        "grp-" + RandomHex(4),
		Name:      clean,
		Color:     strings.TrimSpace(color),
		Order:     maxOrder + 1,
		CreatedAt: time.Now(),
	}
	s.data.Groups = append(s.data.Groups, grp)
	if err := s.saveLocked(); err != nil {
		return grp, err
	}
	return grp, nil
}

func (s *Store) UpdateGroup(id string, name *string, color *string, collapsed *bool, order *int) (model.DeckGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Groups {
		if s.data.Groups[i].ID == id {
			if name != nil && strings.TrimSpace(*name) != "" {
				s.data.Groups[i].Name = strings.TrimSpace(*name)
			}
			if color != nil {
				s.data.Groups[i].Color = strings.TrimSpace(*color)
			}
			if collapsed != nil {
				s.data.Groups[i].Collapsed = *collapsed
			}
			if order != nil {
				s.data.Groups[i].Order = *order
			}
			if err := s.saveLocked(); err != nil {
				return s.data.Groups[i], err
			}
			return s.data.Groups[i], nil
		}
	}
	return model.DeckGroup{}, fmt.Errorf("group %q not found", id)
}

// DeleteGroup removes a group and safely ungroups all member records (never deletes any service).
func (s *Store) DeleteGroup(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	filtered := make([]model.DeckGroup, 0, len(s.data.Groups))
	for _, g := range s.data.Groups {
		if g.ID != id {
			filtered = append(filtered, g)
		}
	}
	s.data.Groups = filtered
	for recID, rec := range s.data.Records {
		if rec.Collection == id {
			rec.Collection = ""
			rec.UpdatedAt = time.Now()
			s.data.Records[recID] = rec
		}
	}
	return s.saveLocked()
}

func (s *Store) GetCardOrder() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, len(s.data.CardOrder))
	copy(out, s.data.CardOrder)
	return out
}

func (s *Store) ApplyDeckLayout(cardOrder []string, groupOrder []string, updateCardOrder bool, updateGroupOrder bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if updateCardOrder {
		dedup := make([]string, 0, len(cardOrder))
		seen := make(map[string]bool, len(cardOrder))
		for _, k := range cardOrder {
			k = strings.TrimSpace(k)
			if k != "" && !seen[k] {
				seen[k] = true
				dedup = append(dedup, k)
			}
		}
		s.data.CardOrder = dedup
	}
	if updateGroupOrder && len(groupOrder) > 0 {
		rank := make(map[string]int, len(groupOrder))
		for idx, id := range groupOrder {
			rank[id] = idx
		}
		nextOrder := len(groupOrder)
		for i := range s.data.Groups {
			if pos, ok := rank[s.data.Groups[i].ID]; ok {
				s.data.Groups[i].Order = pos
			} else {
				s.data.Groups[i].Order = nextOrder
				nextOrder++
			}
		}
		sort.SliceStable(s.data.Groups, func(i, j int) bool {
			return s.data.Groups[i].Order < s.data.Groups[j].Order
		})
	}
	return s.saveLocked()
}

func (s *Store) UpsertPairedNode(n model.PairedNode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n.PairedAt.IsZero() {
		n.PairedAt = time.Now()
	}
	s.data.PairedNodes[n.ID] = n
	return s.saveLocked()
}

func (s *Store) GetPairedNode(id string) (model.PairedNode, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.data.PairedNodes[id]
	return n, ok
}

func (s *Store) ListPairedNodes() []model.PairedNode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.PairedNode, 0, len(s.data.PairedNodes))
	for _, n := range s.data.PairedNodes {
		out = append(out, n)
	}
	return out
}

func (s *Store) DeletePairedNode(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data.PairedNodes, id)
	return s.saveLocked()
}

func (s *Store) uniqueSlugLocked(base, selfID string) string {
	candidate := base
	for i := 2; i < 100; i++ {
		conflict := false
		for id, r := range s.data.Records {
			if id != selfID && strings.EqualFold(r.Slug, candidate) {
				conflict = true
				break
			}
		}
		if !conflict {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return base + "-" + RandomHex(2)
}

func (s *Store) saveLocked() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

var slugBadRe = regexp.MustCompile(`[^a-z0-9-]+`)
var slugDashRe = regexp.MustCompile(`-+`)

// Slugify converts a service name into a URL-safe lowercase identifier.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, ".", "-")
	s = slugBadRe.ReplaceAllString(s, "")
	s = slugDashRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = s[:48]
		s = strings.TrimRight(s, "-")
	}
	return s
}

func RandomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
