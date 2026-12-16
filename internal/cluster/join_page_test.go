package cluster

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/2315597297/portdeck/internal/store"
)

func TestServeBinaryRejectsPathTraversalAndInvalidTargets(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	hub := NewHub(st, nil)

	// Stage a legitimate binary inside bin/
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "portdeck-linux-amd64"), []byte("FAKE-ELF"), 0o755); err != nil {
		t.Fatal(err)
	}

	badPaths := []string{
		"/api/v1/cluster/binary?os=a&arch=/../../state.json",
		"/api/v1/cluster/binary?os=..&arch=amd64",
		"/api/v1/cluster/binary?os=windows&arch=../../state.json",
		"/api/v1/cluster/binary/plan9/amd64",
		"/api/v1/cluster/binary/linux/mips64",
	}
	for _, p := range badPaths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		hub.ServeBinary(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s: status = %d, want 400 (body=%q)", p, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "node_id") {
			t.Fatalf("GET %s leaked state.json!", p)
		}
	}

	// Valid staged target must succeed
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cluster/binary/linux/amd64", nil)
	rec := httptest.NewRecorder()
	hub.ServeBinary(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "FAKE-ELF" {
		t.Fatalf("valid binary download failed: status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestJoinTokenValidationAndConsumption(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub(st, nil)

	tok := hub.CreateJoinToken("Mac-Mini")
	if len(tok.Token) != 6 {
		t.Fatalf("expected 6-char token, got %q", tok.Token)
	}
	if _, ok := hub.ValidateJoinToken(tok.Token); !ok {
		t.Fatal("fresh token should validate")
	}
	if !hub.consumeJoinToken(tok.Token) {
		t.Fatal("first consume should succeed")
	}
	if hub.consumeJoinToken(tok.Token) {
		t.Fatal("second consume must fail (one-time token)")
	}
	if _, ok := hub.ValidateJoinToken(tok.Token); ok {
		t.Fatal("consumed token should no longer validate")
	}
}
