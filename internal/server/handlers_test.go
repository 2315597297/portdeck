package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/2315597297/portdeck/internal/model"
	"github.com/2315597297/portdeck/internal/scanner"
	"github.com/2315597297/portdeck/internal/store"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	return New(Config{
		Version:  "0.2.0",
		Port:     19800,
		BindHost: "127.0.0.1",
		Store:    st,
	})
}

func TestRemovedAIEndpointsReturn404(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/ai/providers"},
		{http.MethodGet, "/api/v1/ai/config"},
		{http.MethodPost, "/api/v1/ai/config"},
		{http.MethodPost, "/api/v1/ai/chat"},
		{http.MethodPost, "/api/v1/covers/stylize"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`))
		req.RemoteAddr = "127.0.0.1:50000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s: status = %d, want 404", tc.method, tc.path, rec.Code)
		}
	}
}

func TestCORSPolicy(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	// Trusted loopback origin should be reflected on GET and permitted on POST.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	req.Header.Set("Origin", "http://localhost:5179")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5179" {
		t.Fatalf("trusted origin header = %q, want http://localhost:5179", got)
	}

	// Untrusted origin must not receive ACAO on GET.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("untrusted origin should not receive ACAO, got %q", got)
	}

	// Untrusted origin must be blocked on mutating POST.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/groups", strings.NewReader(`{"name":"X"}`))
	req.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("untrusted cross-origin POST status = %d, want 403", rec.Code)
	}
}

func TestCoverImportSecurityAndUploadValidation(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	// Create a bookmark so cover target matches.
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/services", strings.NewReader(`{"name":"Demo App","url":"https://example.com"}`))
	createReq.RemoteAddr = "127.0.0.1:50001"
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create bookmark failed: %d %s", createRec.Code, createRec.Body.String())
	}

	tmpDir := t.TempDir()
	secretPath := filepath.Join(tmpDir, "secret.txt")
	if err := os.WriteFile(secretPath, []byte("top-secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	pngPath := filepath.Join(tmpDir, "valid.png")
	// Minimal valid 1x1 PNG header bytes.
	if err := os.WriteFile(pngPath, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Local non-image file MUST be rejected even from localhost.
	body, _ := json.Marshal(map[string]any{"target": "Demo App", "source": secretPath})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/covers/fetch", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50002"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("non-image local cover should fail 400, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Local image path from non-loopback LAN peer MUST be rejected.
	body, _ = json.Marshal(map[string]any{"target": "Demo App", "source": pngPath})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/covers/fetch", bytes.NewReader(body))
	req.RemoteAddr = "192.168.1.55:50003"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("remote local-file cover fetch should fail 400, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. Valid local PNG image from localhost MUST succeed.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/covers/fetch", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50004"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid local png cover fetch should succeed 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Data-URL cover upload rejects non-image MIME types.
	badDataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte("<script>alert(1)</script>"))
	body, _ = json.Marshal(map[string]any{"data_url": badDataURL})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/covers", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50005"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("non-image data_url upload should fail 400, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. Uploaded SVG cover MUST be served with sandbox CSP and nosniff headers.
	svgDataURL := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	body, _ = json.Marshal(map[string]any{"data_url": svgDataURL})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/covers", bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50006"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("svg upload failed: %d %s", rec.Code, rec.Body.String())
	}
	var upResp struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &upResp); err != nil || !strings.HasPrefix(upResp.URL, "/covers/") {
		t.Fatalf("unexpected upload response: %s", rec.Body.String())
	}
	getReq := httptest.NewRequest(http.MethodGet, upResp.URL, nil)
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get uploaded svg failed: %d", getRec.Code)
	}
	if getRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", getRec.Header().Get("X-Content-Type-Options"))
	}
	if !strings.Contains(getRec.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("expected sandbox CSP on /covers/, got %q", getRec.Header().Get("Content-Security-Policy"))
	}
}

func TestMCPDeckGroupCoverAndLoopbackGuard(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	tmpDir := t.TempDir()
	pngPath := filepath.Join(tmpDir, "banner.png")
	if err := os.WriteFile(pngPath, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0o644); err != nil {
		t.Fatal(err)
	}

	callMCP := func(remoteAddr string, args map[string]any) (bool, string) {
		payload, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  map[string]any{"name": "portdeck", "arguments": args},
		})
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(payload))
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out struct {
			Result struct {
				IsError bool `json:"isError"`
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"result"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode MCP response: %v (%s)", err, rec.Body.String())
		}
		text := ""
		if len(out.Result.Content) > 0 {
			text = out.Result.Content[0].Text
		}
		return out.Result.IsError, text
	}

	// 1. Bookmark two sites in the same Deck Group ("Ops") -> must stay separate (Group == "")
	if isErr, txt := callMCP("127.0.0.1:51001", map[string]any{
		"action": "bookmark", "name": "Cloudflare", "url": "https://dash.cloudflare.com", "group": "Ops",
	}); isErr {
		t.Fatalf("bookmark 1 failed: %s", txt)
	}
	if isErr, txt := callMCP("127.0.0.1:51002", map[string]any{
		"action": "bookmark", "name": "Grafana", "url": "https://grafana.example.com", "group": "Ops",
	}); isErr {
		t.Fatalf("bookmark 2 failed: %s", txt)
	}
	snap := srv.GetSnapshot()
	for _, svc := range snap.Services {
		if svc.Name == "Cloudflare" || svc.Name == "Grafana" {
			if svc.Collection == "" {
				t.Fatalf("expected %s to belong to Ops collection", svc.Name)
			}
			if svc.Group != "" {
				t.Fatalf("expected %s multi-port stack Group to be empty, got %q", svc.Name, svc.Group)
			}
		}
	}

	// 2. Non-loopback LAN MCP client MUST NOT read local Hub files via set_cover or organize
	if isErr, txt := callMCP("192.168.1.55:51003", map[string]any{
		"action": "set_cover", "group": "Ops", "cover": pngPath,
	}); !isErr {
		t.Fatalf("expected LAN MCP set_cover with local file path to be rejected, got: %s", txt)
	}
	if isErr, txt := callMCP("192.168.1.55:51004", map[string]any{
		"action": "organize", "items": []map[string]any{{"target": "Cloudflare", "cover_url": pngPath}},
	}); !isErr {
		t.Fatalf("expected LAN MCP organize with local cover_url to be rejected, got: %s", txt)
	}

	// 3. Loopback MCP set_cover targeting Deck Group "Ops" MUST match both services and import cover
	if isErr, txt := callMCP("127.0.0.1:51005", map[string]any{
		"action": "set_cover", "group": "Ops", "cover": pngPath,
	}); isErr || !strings.Contains(txt, "2 service(s)") {
		t.Fatalf("loopback set_cover on DeckGroup Ops failed: isErr=%v text=%q", isErr, txt)
	}

	// 4. Loopback organize with local cover_url MUST import into /covers/... rather than storing raw path
	if isErr, txt := callMCP("127.0.0.1:51006", map[string]any{
		"action": "organize", "items": []map[string]any{{"target": "Cloudflare", "cover_url": pngPath}},
	}); isErr {
		t.Fatalf("loopback organize with local cover_url failed: %s", txt)
	}
	for _, svc := range srv.GetSnapshot().Services {
		if svc.Name == "Cloudflare" && !strings.HasPrefix(svc.CoverURL, "/covers/") {
			t.Fatalf("expected imported /covers/ URL, got %q", svc.CoverURL)
		}
	}
}

func TestServeUIMissingStaticAssetReturns404(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()

	for _, p := range []string{"/assets/does-not-exist.js", "/sdk/missing.js"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", p, rec.Code)
		}
	}
}

func TestServeUIExternalSDKFallbackAndNoDirectoryListing(t *testing.T) {
	extDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(extDir, "index.html"), []byte("<html>custom-theme</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(extDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "assets", "app.js"), []byte("console.log('ok');"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(extDir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	srv := New(Config{
		Version:    "0.2.0",
		Port:       19800,
		BindHost:   "127.0.0.1",
		OverrideUI: extDir,
		Store:      st,
	})
	srv.builtinOverride = fstest.MapFS{
		"sdk/portdeck-sdk.js": {Data: []byte("window.PortDeckSDK = {};")},
	}
	h := srv.Handler()

	// 1. External theme index.html is served at /.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "custom-theme") {
		t.Fatalf("GET /: status=%d body=%q", rec.Code, rec.Body.String())
	}

	// 2. /sdk/portdeck-sdk.js falls back to built-in UI FS when absent from external theme.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sdk/portdeck-sdk.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PortDeckSDK") {
		t.Fatalf("GET /sdk/portdeck-sdk.js fallback: status=%d body=%q", rec.Code, rec.Body.String())
	}

	// 3. Missing SDK file still returns 404.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sdk/unknown.js", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /sdk/unknown.js: status=%d, want 404", rec.Code)
	}

	// 4. Directory paths must never expose directory listings.
	for _, dirPath := range []string{"/assets", "/assets/", "/sdk", "/sdk/", "/subdir", "/subdir/"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, dirPath, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status=%d, want 404 (body=%q)", dirPath, rec.Code, rec.Body.String())
		}
	}

	// 5. When embedded UI assets are built, verify real builtinUIFS() serves /sdk/portdeck-sdk.js for an external theme.
	if _, err := builtinUIFS().Open("sdk/portdeck-sdk.js"); err == nil {
		srv.builtinOverride = nil
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sdk/portdeck-sdk.js", nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PortDeckSDK") {
			t.Fatalf("GET /sdk/portdeck-sdk.js real builtin fallback: status=%d", rec.Code)
		}
	}

	// 6. If external theme supplies its own /sdk/portdeck-sdk.js, it takes precedence.
	if err := os.MkdirAll(filepath.Join(extDir, "sdk"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extDir, "sdk", "portdeck-sdk.js"), []byte("// custom sdk override"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sdk/portdeck-sdk.js", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "custom sdk override") {
		t.Fatalf("GET /sdk/portdeck-sdk.js override: status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestBatchOrganizeAndDeckLayoutDeduplicateDiscoveredService(t *testing.T) {
	srv := newTestServer(t)
	h := srv.Handler()
	now := time.Now()
	srv.scanner.SeedDiscovered(scanner.DiscoveredPort{
		Port:        5173,
		BindAddr:    "127.0.0.1",
		PID:         4242,
		ProcessName: "node.exe",
		CWD:         filepath.Join(t.TempDir(), "demo-web"),
		IsHTTP:      true,
		HasWebUI:    true,
		LaunchKind:  "web",
		Fingerprint: scanner.Fingerprint{SuggestedName: "Demo Web"},
		FirstSeenAt: now,
		LastSeenAt:  now,
	})

	// 1. batchOrganize targeting the same unpersisted discovered service via port:5173,
	// plain port 5173, and its newly renamed name in one call must create only ONE persisted
	// record with all fields merged.
	payload := `{"items":[
		{"target":"port:5173","name":"Demo Frontend"},
		{"target":"5173","note":"Vite dev server","collection":"Frontend"},
		{"target":"Demo Frontend","pinned":true}
	]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services/batch-organize", strings.NewReader(payload))
	req.RemoteAddr = "127.0.0.1:52001"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch-organize failed: %d %s", rec.Code, rec.Body.String())
	}
	records := srv.store.ListRecords()
	if len(records) != 1 {
		t.Fatalf("expected 1 persisted record after duplicate batch-organize, got %d: %+v", len(records), records)
	}
	if records[0].Name != "Demo Frontend" || records[0].Note != "Vite dev server" || records[0].Collection == "" || !records[0].Pinned {
		t.Fatalf("merged fields lost: %+v", records[0])
	}

	// 1b. PATCH /api/v1/services/<slug> must update the existing persisted record in-place
	// without duplicating it or wiping existing Note/Collection/Pinned fields.
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/services/"+records[0].Slug, strings.NewReader(`{"project":"web-ui"}`))
	patchReq.RemoteAddr = "127.0.0.1:52004"
	patchRec := httptest.NewRecorder()
	h.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH by slug failed: %d %s", patchRec.Code, patchRec.Body.String())
	}
	afterPatch := srv.store.ListRecords()
	if len(afterPatch) != 1 {
		t.Fatalf("PATCH by slug duplicated record: got %d records (%+v)", len(afterPatch), afterPatch)
	}
	if afterPatch[0].ID != records[0].ID || afterPatch[0].Project != "web-ui" || afterPatch[0].Note != "Vite dev server" || !afterPatch[0].Pinned {
		t.Fatalf("PATCH by slug did not preserve existing record fields: %+v", afterPatch[0])
	}

	// 2. Dead /art/ cover prefix must not be accepted as a valid static asset path.
	badCoverPayload := `{"items":[{"target":"5173","cover_url":"/art/legacy.png"}]}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/services/batch-organize", strings.NewReader(badCoverPayload))
	req.RemoteAddr = "127.0.0.1:52002"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected /art/ cover_url to fail 400, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. handleDeckLayout targeting a second unpersisted discovered service twice in one call
	// must create only ONE persisted record and remap card_order from disc-* to the new svc-* ID.
	srv.scanner.SeedDiscovered(scanner.DiscoveredPort{
		Port:        8081,
		BindAddr:    "127.0.0.1",
		PID:         9001,
		ProcessName: "api-server",
		IsHTTP:      true,
		LaunchKind:  "api",
		Fingerprint: scanner.Fingerprint{SuggestedName: "API Server"},
		FirstSeenAt: now,
		LastSeenAt:  now,
	})
	layoutBody := `{
		"card_order": ["disc-8081-9001", "other-key"],
		"assignments":[
			{"service_ids":["disc-8081-9001"],"collection":"GroupA"},
			{"service_ids":["disc-8081-9001"],"collection":"GroupB"}
		]
	}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/deck/layout", strings.NewReader(layoutBody))
	req.RemoteAddr = "127.0.0.1:52003"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("deck/layout failed: %d %s", rec.Code, rec.Body.String())
	}
	var port8081Recs []model.PersistedRecord
	for _, r := range srv.store.ListRecords() {
		if r.Port == 8081 {
			port8081Recs = append(port8081Recs, r)
		}
	}
	if len(port8081Recs) != 1 {
		t.Fatalf("expected 1 persisted record for port 8081 after duplicate deck/layout, got %d", len(port8081Recs))
	}
	grpB, ok := srv.store.FindGroup("GroupB")
	if !ok || port8081Recs[0].Collection != grpB.ID {
		t.Fatalf("expected final collection GroupB (%q), got %q", grpB.ID, port8081Recs[0].Collection)
	}
	cardOrder := srv.store.GetCardOrder()
	if len(cardOrder) != 2 || cardOrder[0] != port8081Recs[0].ID || cardOrder[1] != "other-key" {
		t.Fatalf("expected card_order[0] remapped to %q, got %v", port8081Recs[0].ID, cardOrder)
	}

	// 4. Static cover/icon directories must never expose directory listings or nested paths.
	if err := os.MkdirAll(filepath.Join(srv.store.CoverDir(), "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, badPath := range []string{"/covers/", "/covers/subdir", "/covers/subdir/file.png", "/icons/"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, badPath, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status=%d, want 404", badPath, rec.Code)
		}
	}
}
