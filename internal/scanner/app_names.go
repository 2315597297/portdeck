package scanner

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
)

var npmPkgRe = regexp.MustCompile(`(?i)node_modules[\\/]((?:@[^\\/]+[\\/])?[^\\/]+)`)

// InferNpmPackageName extracts a display name when Node/Bun runs a global or local package CLI
// (for example, `node_modules/@deepseek-ai/dsh/lib/bin.js` -> "Deepseek dsh").
func InferNpmPackageName(cmdLine string) string {
	m := npmPkgRe.FindStringSubmatch(cmdLine)
	if len(m) < 2 {
		return ""
	}
	pkg := strings.ReplaceAll(m[1], `\`, `/`)
	if strings.HasPrefix(pkg, "@") {
		parts := strings.SplitN(pkg[1:], "/", 2)
		if len(parts) == 2 {
			scope := strings.TrimSuffix(strings.TrimSuffix(parts[0], "-ai"), "-js")
			return titleWord(scope) + " " + parts[1]
		}
	}
	return pkg
}

func titleWord(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// IsGenericRuntimeProc reports whether the executable is a shared language runtime or shell.
func IsGenericRuntimeProc(name string) bool {
	return isGenericRuntimeProc(name)
}

func isGenericRuntimeProc(name string) bool {
	low := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), ".exe"))
	switch low {
	case "node", "python", "python3", "pythonw", "java", "javaw", "go", "bun", "deno",
		"ruby", "php", "dotnet", "cmd", "powershell", "pwsh", "bash", "sh", "zsh",
		"explorer", "svchost", "services", "wininit", "init", "systemd", "launchd", "conhost", "windowsterminal":
		return true
	}
	return false
}

// isProcessTreeBarrier marks OS session/service managers and generic shells where ancestor walking stops.
func isProcessTreeBarrier(name string) bool {
	if isGenericRuntimeProc(name) {
		return true
	}
	low := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), ".exe"))
	switch low {
	case "", "system", "idle", "csrss", "smss", "winlogon", "userinit", "lsass", "dwm",
		"sihost", "taskhostw", "runtimebroker", "wsl", "wslhost":
		return true
	}
	return false
}

// genericBareStems are broad words that must not remain as a stripped app-family stem.
var genericBareStems = map[string]bool{
	"web": true, "api": true, "app": true, "dev": true, "net": true, "sys": true,
	"win": true, "mac": true, "com": true, "org": true, "pro": true, "srv": true,
	"svc": true, "run": true, "bin": true, "cmd": true, "exe": true, "node": true,
	"go": true, "py": true, "http": true, "tcp": true, "udp": true, "dns": true,
	"vpn": true, "ssh": true, "sql": true, "log": true, "hub": true, "bus": true,
	"ipc": true, "rpc": true, "mcp": true, "cli": true, "gui": true, "tui": true,
	"core": true, "service": true, "helper": true, "daemon": true, "agent": true,
	"server": true, "worker": true, "engine": true, "proxy": true, "host": true,
	"client": true, "local": true, "main": true, "language": true,
}

// architecturalSuffixes lists common daemon/component role suffixes stripped during
// canonical app-family resolution, ordered longest-first so compound suffixes peel cleanly.
var architecturalSuffixes = []struct {
	word           string
	allowBareLower bool // whether suffix can strip without delimiter or CamelCase boundary
}{
	{"HelperService", true},
	{"Service", true},
	{"Helper", true},
	{"Daemon", true},
	{"Updater", true},
	{"Launcher", true},
	{"Sidecar", true},
	{"Backend", true},
	{"Monitor", true},
	{"Runtime", true},
	{"Worker", true},
	{"Broker", true},
	{"Server", true},
	{"Engine", false},
	{"Agent", false},
	{"Proxy", false},
	{"Bridge", false},
	{"Runner", false},
	{"Core", false},
	{"Host", false},
	{"Tray", false},
	{"App", false},
	{"CLI", false},
	{"GUI", false},
}

// CanonicalAppStem strips common architectural daemon/component suffixes (e.g.
// NetProxyHelperService -> NetProxy, NetProxyCore -> NetProxy, my-tunnel-service -> my-tunnel,
// "ollama app" -> ollama) while refusing to strip generic words like WebServer or Encore.
func CanonicalAppStem(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimSuffix(s, ".exe")
	s = strings.TrimSuffix(s, ".EXE")
	s = strings.TrimSuffix(s, ".app")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	orig := s

	for pass := 0; pass < 3; pass++ {
		stripped := false
		for _, spec := range architecturalSuffixes {
			cand, ok := stripRoleSuffix(s, spec.word, spec.allowBareLower)
			if !ok {
				continue
			}
			cand = strings.TrimRight(cand, "-_ .")
			if len(cand) < 3 || genericBareStems[strings.ToLower(cand)] {
				continue
			}
			s = cand
			stripped = true
			break
		}
		if !stripped {
			break
		}
	}
	if s == "" {
		return orig
	}
	return s
}

func stripRoleSuffix(s, suffix string, allowBareLower bool) (string, bool) {
	if len(s) <= len(suffix) {
		return "", false
	}
	tail := s[len(s)-len(suffix):]
	if !strings.EqualFold(tail, suffix) {
		return "", false
	}
	prefix := s[:len(s)-len(suffix)]
	if prefix == "" {
		return "", false
	}
	lastChar := prefix[len(prefix)-1]
	// 1. Explicit delimiter boundary: my-tunnel-service, ollama app, foo_helper
	if lastChar == '-' || lastChar == '_' || lastChar == ' ' || lastChar == '.' {
		return prefix, true
	}
	// 2. CamelCase boundary: AppProxy|Core, AppProxy|Helper|Service, Docker|Backend
	if unicode.IsUpper(rune(tail[0])) && !unicode.IsUpper(rune(lastChar)) {
		return prefix, true
	}
	// 3. Unambiguous architectural suffix on flat lowercase names: appproxyhelperservice -> appproxy
	if allowBareLower && s == strings.ToLower(s) && len(prefix) >= 4 {
		return prefix, true
	}
	return "", false
}

// IsHelperOrDaemonBinary reports whether an executable path/name represents an auxiliary daemon,
// service, core, or nested helper binary rather than the main user-facing GUI executable.
func IsHelperOrDaemonBinary(exePath string) bool {
	if exePath == "" {
		return false
	}
	norm := path.Clean(strings.ReplaceAll(exePath, `\`, `/`))
	low := strings.ToLower(norm)
	for _, marker := range []string{
		"/resources/bin/", "/payload/", "/lib/ollama/", "/sidecars/", "/helpers/", "/daemon/", "/service/",
	} {
		if strings.Contains(low, marker) {
			return true
		}
	}
	base := strings.TrimSuffix(path.Base(norm), path.Ext(norm))
	if base == "" {
		return false
	}
	if strings.EqualFold(base, "ollama") || strings.EqualFold(base, "language_server") {
		return true
	}
	return !strings.EqualFold(CanonicalAppStem(base), base)
}

func canonicalBundleRootDir(exePath string) string {
	norm := path.Clean(strings.ReplaceAll(exePath, `\`, `/`))
	lowNorm := strings.ToLower(norm)
	if strings.Contains(lowNorm, "/appdata/local/temp/") || strings.HasPrefix(lowNorm, "/tmp/") || strings.Contains(lowNorm, "/var/folders/") {
		return ""
	}
	parts := strings.Split(norm, "/")
	for i := 0; i < len(parts)-1; i++ {
		low := strings.ToLower(parts[i])
		if low == "programs" && i > 0 && strings.EqualFold(parts[i-1], "local") {
			if i+1 < len(parts) && !strings.HasSuffix(strings.ToLower(parts[i+1]), ".exe") && !isSubAppNoise(parts[i+1]) {
				return strings.Join(parts[:i+2], "/")
			}
		}
		if low == "program files" || low == "program files (x86)" {
			if i+2 < len(parts) && !strings.HasSuffix(strings.ToLower(parts[i+2]), ".exe") && !isSubAppNoise(parts[i+2]) {
				return strings.Join(parts[:i+3], "/")
			}
			if i+1 < len(parts) && !strings.HasSuffix(strings.ToLower(parts[i+1]), ".exe") {
				return strings.Join(parts[:i+2], "/")
			}
		}
		if strings.HasSuffix(low, ".app") {
			return strings.Join(parts[:i+1], "/")
		}
	}
	dir := path.Dir(norm)
	for depth := 0; depth < 6; depth++ {
		base := path.Base(dir)
		if base == "" || base == "." || base == `\` || base == "/" || strings.HasSuffix(base, ":") {
			break
		}
		if !isSubAppNoise(base) && !isUnhelpfulFolderName(base) {
			return dir
		}
		parent := path.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func extractIdentityTokens(vals ...string) map[string]bool {
	out := make(map[string]bool)
	for _, v := range vals {
		if v == "" {
			continue
		}
		base := strings.TrimSuffix(path.Base(strings.ReplaceAll(v, `\`, `/`)), ".exe")
		for _, tok := range splitAlphaNumTokens(base) {
			if len(tok) >= 3 && !genericBareStems[tok] && !isSubAppNoise(tok) {
				out[tok] = true
			}
		}
		stem := strings.ToLower(CanonicalAppStem(base))
		if len(stem) >= 3 && !genericBareStems[stem] && !isSubAppNoise(stem) {
			out[stem] = true
		}
	}
	return out
}

func splitAlphaNumTokens(s string) []string {
	var toks []string
	var cur []rune
	runes := []rune(s)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			if len(cur) > 0 {
				toks = append(toks, strings.ToLower(string(cur)))
				cur = nil
			}
			continue
		}
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) && len(cur) > 0 {
			toks = append(toks, strings.ToLower(string(cur)))
			cur = nil
		}
		cur = append(cur, r)
	}
	if len(cur) > 0 {
		toks = append(toks, strings.ToLower(string(cur)))
	}
	return toks
}

func hasSharedToken(a, b map[string]bool) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for k := range a {
		if b[k] {
			return true
		}
	}
	return false
}

// extractAppBundleName derives the application root name from an install path across Windows, macOS, and Linux.
func extractAppBundleName(exePath string) string {
	norm := path.Clean(strings.ReplaceAll(exePath, `\`, `/`))
	parts := strings.Split(norm, "/")

	// macOS: /Applications/Foo.app/Contents/MacOS/Foo -> Foo
	for _, p := range parts {
		if strings.HasSuffix(strings.ToLower(p), ".app") && len(p) > 4 {
			return p[:len(p)-4]
		}
	}

	// Avoid naming apps after temporary updater staging directories; use the executable stem instead.
	lowNorm := strings.ToLower(norm)
	if strings.Contains(lowNorm, "/appdata/local/temp/") || strings.HasPrefix(lowNorm, "/tmp/") || strings.Contains(lowNorm, "/var/folders/") {
		stem := strings.TrimSuffix(path.Base(norm), path.Ext(norm))
		if stem != "" && !isGenericRuntimeProc(stem) {
			return beautifyAppName(CanonicalAppStem(stem))
		}
	}

	// Windows: .../AppData/Local/Programs/<AppName>/...
	for i := 0; i < len(parts)-1; i++ {
		if strings.EqualFold(parts[i], "Programs") && i > 0 && strings.EqualFold(parts[i-1], "Local") {
			app := parts[i+1]
			if app != "" && !strings.HasSuffix(strings.ToLower(app), ".exe") && !isSubAppNoise(app) {
				return beautifyAppName(app)
			}
			// Handle updater staging directories such as ...\AppData\Local\Programs\old-install\App.exe.
			if isSubAppNoise(app) {
				stem := strings.TrimSuffix(path.Base(norm), path.Ext(norm))
				if stem != "" && !isGenericRuntimeProc(stem) {
					return beautifyAppName(CanonicalAppStem(stem))
				}
			}
		}
	}

	// Windows: .../Program Files/<Vendor>/<Product>/... or .../Program Files/<App>/...
	for i := 0; i < len(parts)-1; i++ {
		low := strings.ToLower(parts[i])
		if low == "program files" || low == "program files (x86)" {
			if i+2 < len(parts) && !strings.HasSuffix(strings.ToLower(parts[i+2]), ".exe") && !isSubAppNoise(parts[i+2]) {
				return beautifyAppName(parts[i+2])
			}
			if i+1 < len(parts) && !strings.HasSuffix(strings.ToLower(parts[i+1]), ".exe") {
				return beautifyAppName(parts[i+1])
			}
		}
	}

	// Linux: /opt/<App>/...
	if len(parts) >= 3 && parts[0] == "" && parts[1] == "opt" && parts[2] != "" {
		return beautifyAppName(parts[2])
	}

	// Custom portable or drive folders (e.g. D:/apps/MediaStudio/payload/0.3.4/runtime/engine/MediaEngine.exe -> MediaStudio).
	dir := path.Dir(norm)
	for depth := 0; depth < 6; depth++ {
		base := path.Base(dir)
		if base == "" || base == "." || base == `\` || base == "/" || strings.HasSuffix(base, ":") {
			break
		}
		if !isSubAppNoise(base) && !isUnhelpfulFolderName(base) {
			return beautifyAppName(base)
		}
		parent := path.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	stem := strings.TrimSuffix(path.Base(norm), path.Ext(norm))
	return beautifyAppName(CanonicalAppStem(stem))
}

func isSubAppNoise(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if versionRe.MatchString(low) || uuidRe.MatchString(low) {
		return true
	}
	if strings.HasSuffix(low, ".tmp") || strings.HasSuffix(low, ".temp") || strings.HasSuffix(low, ".old") || strings.HasSuffix(low, ".bak") {
		return true
	}
	switch low {
	case "bin", "engine", "runtime", "payload", "resources", "app", "application",
		"lib", "libexec", "sbin", "dist", "build", "sidecars", "plugins", "helpers",
		"helper", "daemon", "daemons", "service", "services", "core", "agent",
		"server", "client", "native", "shared", "common", "tools",
		"win64", "win32", "x64", "amd64", "arm64", "contents", "macos", "frameworks",
		"old-install", "old", "prev", "previous", "staging", "update", "updates",
		"backup", "current", "latest", "temp", "tmp":
		return true
	}
	return false
}

func beautifyAppName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	switch low {
	case "drive file stream", "googledrivefs":
		return "Google Drive"
	case "chrome":
		return "Google Chrome"
	case "msedge":
		return "Microsoft Edge"
	case "antigravity":
		return "Antigravity"
	case "ollama", "ollama app":
		return "Ollama"
	}
	if s == low && len(s) > 1 && !strings.ContainsAny(s, "-_ ") {
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

// DetectPortRole inspects process name, command line, HTTP probe results, and project context
// to generate a readable role label for a listening port.
func DetectPortRole(procName, cmdLine, pageTitle, project, framework string, isHTTP bool, port int) string {
	lowProc := strings.ToLower(procName)
	lowCmd := strings.ToLower(cmdLine)
	lowTitle := strings.ToLower(pageTitle)

	switch {
	case strings.Contains(lowTitle, "remote debugging") || (strings.Contains(lowCmd, "--remote-debugging-port") && isHTTP):
		return "Remote DevTools"
	case strings.Contains(lowCmd, "sidecar") && project != "":
		if isHTTP {
			return fmt.Sprintf("Sidecar Web · %s", project)
		}
		return fmt.Sprintf("Sidecar · %s", project)
	case strings.Contains(lowProc, "language_server") || strings.Contains(lowCmd, "language_server"):
		if isHTTP && pageTitle != "" {
			return fmt.Sprintf("Language Server Web · %s", pageTitle)
		}
		if isHTTP {
			return "Language Server HTTP"
		}
		return "Language Server RPC"
	case strings.Contains(lowCmd, "--remote-debugging-port") && !isHTTP:
		return "Host Bridge / IPC"
	case strings.Contains(lowCmd, " serve") || strings.HasSuffix(lowCmd, "serve"):
		return "API Server"
	case strings.Contains(lowProc, "proxy") || strings.Contains(lowCmd, "proxy") ||
		port == 7890 || port == 7892 || port == 7897 || port == 1080 || port == 10808:
		if port == 7890 || port == 7892 || port == 7897 || port == 1080 || port == 10808 {
			return "Local Proxy Port"
		}
		return "Proxy Service"
	case strings.Contains(lowProc, "helper") || strings.Contains(lowProc, "service"):
		return "Background Helper Service"
	case strings.Contains(lowProc, "app.exe"):
		if isHTTP {
			return "Desktop UI"
		}
		return "Desktop App"
	case pageTitle != "":
		return fmt.Sprintf("Web UI · %s", pageTitle)
	case framework != "" && isHTTP:
		return fmt.Sprintf("%s Web", framework)
	case framework != "":
		return framework
	case isHTTP:
		return "HTTP Service"
	default:
		clean := strings.TrimSuffix(procName, ".exe")
		if clean != "" {
			return fmt.Sprintf("%s TCP", clean)
		}
		return "TCP Listener"
	}
}
