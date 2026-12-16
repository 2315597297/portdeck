package icons

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Result holds an extracted cached icon URL, its sampled brand accent color,
// and the SHA-1 content hash of the icon bytes for cross-directory app-identity equivalence.
type Result struct {
	IconURL     string
	LocalPath   string
	AccentColor string
	Source      string // project, http, exe, dir-ico
	ContentHash string // SHA-1 hex of decoded icon bytes
}

// Extractor discovers, extracts, decodes, and caches native app and project icons in Go without CGO.
type Extractor struct {
	iconDir    string
	httpClient *http.Client
	mu         sync.RWMutex
	memCache   map[string]Result
}

func NewExtractor(iconDir string) *Extractor {
	_ = os.MkdirAll(iconDir, 0o755)
	return &Extractor{
		iconDir: iconDir,
		httpClient: &http.Client{
			Timeout: 800 * time.Millisecond,
		},
		memCache: make(map[string]Result),
	}
}

// Resolve finds the best native icon for a service from:
// 1. Project folder icon assets (favicon/logo/icon)
// 2. Executable PE resource icon (.exe RT_GROUP_ICON / RT_ICON) or parent bundle's main .exe / .ico
// 3. Running HTTP service /favicon.ico or /favicon.png
func (e *Extractor) Resolve(exePath, cwd string, port int, isHTTP bool) Result {
	return e.ResolveWithHost(exePath, cwd, "127.0.0.1", port, isHTTP)
}

func (e *Extractor) ResolveWithHost(exePath, cwd, host string, port int, isHTTP bool) Result {
	return e.ResolveWithHints(exePath, cwd, host, port, isHTTP, "")
}

func (e *Extractor) ResolveWithHints(exePath, cwd, host string, port int, isHTTP bool, iconHref string) Result {
	if host == "" {
		host = "127.0.0.1"
	}
	cacheKey := strings.ToLower(strings.TrimSpace(exePath)) + "|" + strings.ToLower(strings.TrimSpace(cwd)) + fmt.Sprintf("|%s:%d|%s", host, port, strings.TrimSpace(iconHref))
	e.mu.RLock()
	if r, ok := e.memCache[cacheKey]; ok {
		e.mu.RUnlock()
		return r
	}
	e.mu.RUnlock()

	var res Result

	// For generic runtimes serving live HTTP (such as multi-port monorepo apps),
	// probe this port's live favicon first so each port gets its own icon
	// instead of sharing a single parent-folder asset.
	if port > 0 && isHTTP && (exePath == "" || isGenericRuntimeExe(exePath)) {
		if r, ok := e.tryHTTPFavicon(host, port, iconHref); ok {
			res = r
		}
	}

	// 1. Project folder icon files (Next.js, Vite, Electron, etc.).
	if res.IconURL == "" && cwd != "" && !isGenericDir(cwd) {
		if r, ok := e.tryProjectDirIcons(cwd); ok {
			res = r
		}
	}

	// 2. Native Windows PE .exe icon or sibling/parent app bundle .exe / .ico.
	if res.IconURL == "" && exePath != "" {
		if r, ok := e.tryExecutableAndBundle(exePath); ok {
			res = r
		}
	}

	// 3. Running HTTP favicon probe fallback.
	if res.IconURL == "" && port > 0 && isHTTP {
		if r, ok := e.tryHTTPFavicon(host, port, iconHref); ok {
			res = r
		}
	}

	e.mu.Lock()
	e.memCache[cacheKey] = res
	e.mu.Unlock()
	return res
}

func isGenericDir(dir string) bool {
	low := strings.ToLower(filepath.Clean(dir))
	return strings.Contains(low, `\windows\system32`) || strings.Contains(low, `\windows\syswow64`) || low == `c:\` || low == `/`
}

func isGenericRuntimeExe(exePath string) bool {
	base := strings.ToLower(filepath.Base(exePath))
	switch base {
	case "node.exe", "node", "python.exe", "python3.exe", "python", "python3", "pythonw.exe",
		"java.exe", "javaw.exe", "java", "go.exe", "go", "bun.exe", "bun", "deno.exe", "deno",
		"cmd.exe", "powershell.exe", "pwsh.exe", "bash", "sh", "zsh", "dotnet.exe", "ruby.exe", "php.exe":
		return true
	}
	return false
}

func (e *Extractor) tryProjectDirIcons(cwd string) (Result, bool) {
	relCandidates := []string{
		"public/favicon.svg", "public/favicon.png", "public/logo.svg", "public/logo.png", "public/icon.png", "public/apple-touch-icon.png",
		"app/icon.svg", "app/icon.png", "app/favicon.ico",
		"src/assets/logo.svg", "src/assets/logo.png", "assets/icon.png", "assets/logo.png",
		"favicon.svg", "favicon.png", "icon.png", "logo.png", "icon.ico", "app.ico",
	}
	for _, rel := range relCandidates {
		p := filepath.Join(cwd, filepath.FromSlash(rel))
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 64 && st.Size() < 4*1024*1024 {
			if r, ok := e.ingestFile(p, "project"); ok {
				return r, true
			}
		}
	}
	return Result{}, false
}

func isNestedHelperBinary(exePath string) bool {
	low := strings.ToLower(strings.ReplaceAll(exePath, `\`, `/`))
	for _, marker := range []string{"/payload/", "/runtime/", "/resources/bin/", "/engine/", "/sidecars/"} {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}

func (e *Extractor) tryExecutableAndBundle(exePath string) (Result, bool) {
	if isGenericRuntimeExe(exePath) {
		return Result{}, false
	}

	// For nested helper binaries (e.g. MediaStudio/payload/.../MediaEngine.exe), prefer the parent bundle's main .exe first.
	if !isNestedHelperBinary(exePath) {
		if r, ok := e.extractFromPEFile(exePath, "exe"); ok {
			return r, true
		}
	}

	// Walk up to 5 parent directories looking for the main app bundle icon or executable.
	cur := filepath.Dir(filepath.Clean(exePath))
	for depth := 0; depth < 5; depth++ {
		if cur == "" || isGenericDir(cur) {
			break
		}
		for _, icoName := range []string{"icon.ico", "app.ico", "resources/app.asar.unpacked/icon.ico"} {
			cand := filepath.Join(cur, filepath.FromSlash(icoName))
			if st, err := os.Stat(cand); err == nil && !st.IsDir() && st.Size() > 64 {
				if r, ok := e.ingestFile(cand, "dir-ico"); ok {
					return r, true
				}
			}
		}
		entries, err := os.ReadDir(cur)
		if err == nil {
			dirBase := strings.ToLower(filepath.Base(cur))
			var fallbackExes []string
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				name := ent.Name()
				low := strings.ToLower(name)
				if !strings.HasSuffix(low, ".exe") {
					continue
				}
				if strings.Contains(low, "unins") || strings.Contains(low, "crash") || strings.Contains(low, "update") || strings.Contains(low, "helper") {
					continue
				}
				full := filepath.Join(cur, name)
				if strings.EqualFold(full, exePath) {
					continue
				}
				// Prefer executables matching the bundle directory name.
				stem := strings.TrimSuffix(low, ".exe")
				if stem == dirBase || strings.Contains(stem, dirBase) || strings.Contains(dirBase, stem) {
					if r, ok := e.extractFromPEFile(full, "exe"); ok {
						return r, true
					}
				} else {
					fallbackExes = append(fallbackExes, full)
				}
			}
			for _, full := range fallbackExes {
				if r, ok := e.extractFromPEFile(full, "exe"); ok {
					return r, true
				}
			}
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		lowParent := strings.ToLower(filepath.Base(cur))
		if lowParent == "programs" || lowParent == "program files" || lowParent == "program files (x86)" || lowParent == "users" {
			break
		}
		cur = parent
	}

	// Fallback to the helper binary itself if no parent app icon was found.
	if isNestedHelperBinary(exePath) {
		if r, ok := e.extractFromPEFile(exePath, "exe"); ok {
			return r, true
		}
	}

	return Result{}, false
}

func (e *Extractor) tryHTTPFavicon(host string, port int, iconHref string) (Result, bool) {
	if host == "" {
		host = "127.0.0.1"
	}
	candidates := make([]string, 0, 6)
	if h := strings.TrimSpace(iconHref); h != "" && !strings.HasPrefix(strings.ToLower(h), "data:") {
		if strings.HasPrefix(h, "http://") || strings.HasPrefix(h, "https://") {
			candidates = append(candidates, h)
		} else {
			if !strings.HasPrefix(h, "/") {
				h = "/" + h
			}
			candidates = append(candidates, fmt.Sprintf("http://%s:%d%s", host, port, h))
		}
	}
	for _, p := range []string{"/favicon.svg", "/icon.svg", "/favicon.png", "/apple-touch-icon.png", "/favicon.ico"} {
		candidates = append(candidates, fmt.Sprintf("http://%s:%d%s", host, port, p))
	}

	seen := make(map[string]bool, len(candidates))
	for _, u := range candidates {
		if seen[u] {
			continue
		}
		seen[u] = true
		resp, err := e.httpClient.Get(u)
		if err != nil {
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		resp.Body.Close()
		if readErr != nil || resp.StatusCode != 200 || len(data) < 64 {
			continue
		}
		key := hashKey("http:" + u)
		if (strings.Contains(ct, "svg") || strings.Contains(strings.ToLower(u), ".svg")) && bytes.Contains(bytes.ToLower(data), []byte("<svg")) {
			return e.saveRawIcon(key, ".svg", data, extractSVGAccentColor(data), "http")
		}
		if r, ok := e.decodeAndSave(key, data, "http"); ok {
			return r, true
		}
	}
	return Result{}, false
}

func (e *Extractor) ingestFile(path, source string) (Result, bool) {
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 32 {
		return Result{}, false
	}
	key := hashKey("file:" + strings.ToLower(filepath.Clean(path)))
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".svg" && bytes.Contains(bytes.ToLower(data), []byte("<svg")) {
		return e.saveRawIcon(key, ".svg", data, extractSVGAccentColor(data), source)
	}
	return e.decodeAndSave(key, data, source)
}

func (e *Extractor) extractFromPEFile(exePath, source string) (Result, bool) {
	key := hashKey("pe:" + strings.ToLower(filepath.Clean(exePath)))
	cachedPNG := filepath.Join(e.iconDir, key+".png")
	if raw, err := os.ReadFile(cachedPNG); err == nil && len(raw) > 64 {
		accent := accentFromImageBytes(raw)
		return Result{
			IconURL:     "/icons/" + key + ".png",
			LocalPath:   cachedPNG,
			AccentColor: accent,
			Source:      source,
			ContentHash: hashBytes(raw),
		}, true
	}

	rawIcon, err := extractBestPEIcon(exePath)
	if err != nil || len(rawIcon) < 32 {
		return Result{}, false
	}
	return e.decodeAndSave(key, rawIcon, source)
}

func (e *Extractor) decodeAndSave(key string, raw []byte, source string) (Result, bool) {
	var img image.Image
	var pngBytes []byte

	switch {
	case bytes.HasPrefix(raw, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		decoded, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return Result{}, false
		}
		img = decoded
		pngBytes = raw
	case len(raw) >= 6 && raw[0] == 0 && raw[1] == 0 && raw[2] == 1 && raw[3] == 0:
		best, err := extractBestFromICO(raw)
		if err != nil {
			return Result{}, false
		}
		return e.decodeAndSave(key, best, source)
	case len(raw) >= 40 && binary.LittleEndian.Uint32(raw[0:4]) == 40:
		decoded, err := decodeIconDIB(raw)
		if err != nil {
			return Result{}, false
		}
		img = decoded
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return Result{}, false
		}
		pngBytes = buf.Bytes()
	default:
		decoded, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return Result{}, false
		}
		img = decoded
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return Result{}, false
		}
		pngBytes = buf.Bytes()
	}

	accent := DominantColorHex(img)
	return e.saveRawIcon(key, ".png", pngBytes, accent, source)
}

func (e *Extractor) saveRawIcon(key, ext string, data []byte, accent, source string) (Result, bool) {
	fname := key + ext
	outPath := filepath.Join(e.iconDir, fname)
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return Result{}, false
	}
	return Result{
		IconURL:     "/icons/" + fname,
		LocalPath:   outPath,
		AccentColor: accent,
		Source:      source,
		ContentHash: hashBytes(data),
	}, true
}

func hashKey(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:8])
}

func hashBytes(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:8])
}
