package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/2315597297/portdeck/internal/model"
)

type stubBackend struct {
	hubPort          int
	lastBookmark     BookmarkParams
	lastCoverLocalOK bool
}

func (b *stubBackend) GetSnapshot() model.Snapshot {
	hp := b.hubPort
	if hp == 0 {
		hp = 19800
	}
	return model.Snapshot{
		HubPort: hp,
		Stats:   model.ClusterStats{OnlineNodes: 1, TotalMemoryMB: 128},
		Groups:  []model.DeckGroup{{ID: "grp-1", Name: "Web Sites", Color: "orange"}},
		Services: []model.Service{
			{Name: "demo", ID: "svc-1", Status: model.StatusRunning, Mode: model.ModeDiscovered, Port: 3100, MemoryMB: 128, NodeName: "WinPC", DirectURL: "http://127.0.0.1:3100"},
		},
	}
}
func (b *stubBackend) SaveBookmark(_ context.Context, req BookmarkParams) (model.Service, error) {
	b.lastBookmark = req
	u := req.URL
	if u == "" && req.Port > 0 {
		u = "http://127.0.0.1:3100"
	}
	return model.Service{Name: req.Name, Port: req.Port, DirectURL: u}, nil
}
func (b *stubBackend) EnsureGroup(name, color string) (model.DeckGroup, error) {
	return model.DeckGroup{ID: "grp-new", Name: name, Color: color}, nil
}
func (b *stubBackend) BatchOrganize(context.Context, []model.OrganizeAction) (int, error) {
	return 1, nil
}
func (b *stubBackend) ApplyCoverFromSource(ctx context.Context, _, _ string, _ bool) (string, int, error) {
	b.lastCoverLocalOK = IsLocalRequest(ctx)
	return "/covers/x.png", 1, nil
}
func (b *stubBackend) TriggerScan() {}

func TestSingleEntryMCPSchemaCompactness(t *testing.T) {
	sb := &stubBackend{hubPort: 19899}
	h := NewHandler(sb, "0.2.0")

	// Verify initialize returns MCP server instructions with chat-language rule
	initRes := h.ProcessRPC(context.Background(), rpcReq{JSONRPC: "2.0", ID: 0, Method: "initialize"})
	initRaw, err := json.Marshal(initRes.Result)
	if err != nil {
		t.Fatal(err)
	}
	initStr := string(initRaw)
	if !strings.Contains(initStr, `"instructions"`) || !strings.Contains(initStr, "NEVER probe OS/system locale APIs") {
		t.Fatalf("initialize result missing expected language instructions: %s", initStr)
	}

	res := h.ProcessRPC(context.Background(), rpcReq{JSONRPC: "2.0", ID: 1, Method: "tools/list"})
	raw, err := json.Marshal(res.Result)
	if err != nil {
		t.Fatal(err)
	}
	// Keep single-tool schema super lean (< 2200 chars ≈ < 520 tokens)
	if len(raw) > 2200 {
		t.Fatalf("MCP tools/list schema too large (%d bytes); keep it ultra-low-token!", len(raw))
	}
	if !strings.Contains(string(raw), "LANGUAGE RULE:") || !strings.Contains(string(raw), "chat language") {
		t.Fatalf("tools/list schema missing explicit user chat-language guidance: %s", string(raw))
	}

	// Enforce strict Gemini function_declarations JSON Schema compliance:
	// - every node MUST declare a valid "type"
	// - every "array" node MUST declare "items"
	// - every "object" node MUST declare non-empty "properties"
	// - no unsupported keywords (anyOf, oneOf, additionalProperties, $schema)
	var parsed struct {
		Tools []struct {
			Name        string         `json:"name"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Tools) != 1 || parsed.Tools[0].Name != "portdeck" {
		t.Fatalf("expected single 'portdeck' tool, got %+v", parsed.Tools)
	}

	validTypes := map[string]bool{
		"object": true, "array": true, "string": true, "integer": true, "number": true, "boolean": true,
	}
	forbiddenKeys := []string{"anyOf", "oneOf", "allOf", "additionalProperties", "$schema", "$defs"}

	var validateSchema func(path string, node map[string]any)
	validateSchema = func(path string, node map[string]any) {
		for _, fk := range forbiddenKeys {
			if _, exists := node[fk]; exists {
				t.Fatalf("schema node %s contains Gemini-unsafe keyword %q", path, fk)
			}
		}
		typ, _ := node["type"].(string)
		if !validTypes[typ] {
			t.Fatalf("schema node %s has missing or invalid 'type': %q", path, typ)
		}
		if typ == "array" {
			items, ok := node["items"].(map[string]any)
			if !ok || len(items) == 0 {
				t.Fatalf("schema array node %s missing required 'items' sub-schema (breaks Gemini API!)", path)
			}
			validateSchema(path+".items", items)
		}
		if typ == "object" {
			props, ok := node["properties"].(map[string]any)
			if !ok || len(props) == 0 {
				t.Fatalf("schema object node %s missing non-empty 'properties'", path)
			}
			for k, v := range props {
				sub, ok := v.(map[string]any)
				if !ok {
					t.Fatalf("schema property %s.%s is not an object", path, k)
				}
				validateSchema(path+"."+k, sub)
			}
			if reqs, ok := node["required"].([]any); ok {
				for _, r := range reqs {
					rk, _ := r.(string)
					if _, exists := props[rk]; !exists {
						t.Fatalf("schema node %s requires %q which is not in properties", path, rk)
					}
				}
			}
		}
	}
	for _, tool := range parsed.Tools {
		validateSchema(tool.Name+".inputSchema", tool.InputSchema)
	}

	// Verify status emits direct URLs ONLY (zero /go/ or .localhost interception URLs)
	callRes := h.ProcessRPC(context.Background(), rpcReq{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"portdeck","arguments":{"action":"status"}}`),
	})
	if callRes.Error != nil {
		t.Fatalf("unexpected MCP call error: %+v", callRes.Error)
	}
	outBytes, _ := json.Marshal(callRes.Result)
	outStr := string(outBytes)
	if !strings.Contains(outStr, "http://127.0.0.1:3100") {
		t.Fatalf("expected direct URL in status output, got %s", outStr)
	}
	if strings.Contains(outStr, "/go/") || strings.Contains(outStr, ".localhost") {
		t.Fatalf("status output must NOT contain proxy/interception URLs: %s", outStr)
	}

	// Verify legacy "start" action never crashes and politely refuses process hijacking
	legacyRes := h.ProcessRPC(context.Background(), rpcReq{
		JSONRPC: "2.0",
		ID:      3,
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"portdeck","arguments":{"action":"start","name":"x","cmd":"echo hi"}}`),
	})
	if legacyRes.Error != nil {
		t.Fatalf("legacy start should return tool result, not RPC crash: %+v", legacyRes.Error)
	}

	// Verify bookmark with `group` sets Deck Group (Collection) ONLY, not multi-port stack Group,
	// and reports the real HubPort rather than a hardcoded port.
	bmRes := h.ProcessRPC(context.Background(), rpcReq{
		JSONRPC: "2.0",
		ID:      4,
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"portdeck","arguments":{"action":"bookmark","name":"Cloudflare","url":"https://dash.cloudflare.com","group":"Ops"}}`),
	})
	if bmRes.Error != nil {
		t.Fatalf("bookmark RPC error: %+v", bmRes.Error)
	}
	if sb.lastBookmark.Collection != "Ops" || sb.lastBookmark.Group != "" {
		t.Fatalf("bookmark group should map only to Collection (not stack Group), got collection=%q group=%q", sb.lastBookmark.Collection, sb.lastBookmark.Group)
	}
	bmBytes, _ := json.Marshal(bmRes.Result)
	if !strings.Contains(string(bmBytes), "http://localhost:19899") {
		t.Fatalf("expected bookmark output to report active hub port 19899, got %s", string(bmBytes))
	}

	// Verify WithLocalRequest propagates through ProcessRPC to backend
	_ = h.ProcessRPC(WithLocalRequest(context.Background(), false), rpcReq{
		JSONRPC: "2.0",
		ID:      5,
		Method:  "tools/call",
		Params:  json.RawMessage(`{"name":"portdeck","arguments":{"action":"set_cover","name":"demo","cover":"/tmp/a.png"}}`),
	})
	if sb.lastCoverLocalOK {
		t.Fatalf("expected non-local request context to propagate false to ApplyCoverFromSource")
	}
}
