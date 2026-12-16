package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInferProjectFromPackageJSONAndGit(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "apps", "web")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	pkg := `{"name":"neon-checkout","devDependencies":{"vite":"^6.0.0","react":"^19.0.0"}}`
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(pkg), 0o644); err != nil {
		t.Fatal(err)
	}
	gitDir := filepath.Join(root, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/feat/pay-fix\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	fp := InferProject("node.exe", "", sub, "node vite", 5173)
	if fp.Project != "neon-checkout" {
		t.Fatalf("want project neon-checkout, got %q", fp.Project)
	}
	if fp.Framework != "Vite" {
		t.Fatalf("want framework Vite, got %q", fp.Framework)
	}
	if fp.GitBranch != "feat/pay-fix" {
		t.Fatalf("want git branch feat/pay-fix, got %q", fp.GitBranch)
	}
}

func TestDetectKnownAIApps(t *testing.T) {
	fp := InferProject("node", "", "", "openclaw gateway --port 18789", 18789)
	if fp.AppKind != "openclaw" || fp.SuggestedName != "OpenClaw" {
		t.Fatalf("expected OpenClaw detection, got %+v", fp)
	}
	fp2 := InferProject("ollama.exe", "", "", "", 11434)
	if fp2.AppKind != "ollama" {
		t.Fatalf("expected Ollama detection, got %+v", fp2)
	}
}
