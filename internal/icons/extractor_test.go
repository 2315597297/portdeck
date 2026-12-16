package icons

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDominantColorAndProjectIconExtraction(t *testing.T) {
	// Verify dominant color picks saturated brand accent over neutral background.
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if x >= 8 && x < 24 && y >= 8 && y < 24 {
				img.SetNRGBA(x, y, color.NRGBA{R: 249, G: 115, B: 22, A: 255})
			} else {
				img.SetNRGBA(x, y, color.NRGBA{R: 20, G: 20, B: 22, A: 255})
			}
		}
	}
	if hex := DominantColorHex(img); hex != "#f97316" {
		t.Fatalf("expected #f97316, got %q", hex)
	}

	// Verify project directory PNG icon ingestion, caching, and brand accent sampling.
	iconDir := t.TempDir()
	projDir := t.TempDir()
	publicDir := filepath.Join(projDir, "public")
	if err := os.MkdirAll(publicDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(publicDir, "favicon.png"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	ext := NewExtractor(iconDir)
	res := ext.Resolve("", projDir, 0, false)
	if !strings.HasPrefix(res.IconURL, "/icons/") || res.Source != "project" {
		t.Fatalf("expected project icon extraction, got %+v", res)
	}
	if res.AccentColor != "#f97316" {
		t.Fatalf("expected accent #f97316, got %q", res.AccentColor)
	}
	if _, err := os.Stat(res.LocalPath); err != nil {
		t.Fatalf("expected extracted icon file at %s: %v", res.LocalPath, err)
	}
}

func TestExtractSVGAccentColor(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
		<rect width="32" height="32" fill="#111113"/>
		<circle cx="16" cy="16" r="10" fill="#10b981"/>
	</svg>`)
	if got := extractSVGAccentColor(svg); got != "#10b981" {
		t.Fatalf("expected #10b981, got %q", got)
	}
}
