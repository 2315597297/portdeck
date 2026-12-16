package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Fingerprint captures inferred project metadata discovered from CWD / CommandLine / Port.
type Fingerprint struct {
	Project       string
	CWD           string
	Framework     string
	AppKind       string
	GitBranch     string
	IsWorktree    bool
	SuggestedName string
}

var (
	// Extract quoted or unquoted paths from Windows or Unix command lines
	winPathRe  = regexp.MustCompile(`([A-Za-z]:[\\/][^"'\s;<>|]+)`)
	unixPathRe = regexp.MustCompile(`(/(?:Users|home|opt|srv|var|workspace|projects)/[^"'\s;<>|]+)`)
	versionRe  = regexp.MustCompile(`^v?\d+(\.\d+){1,4}$`)
	uuidRe     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func isUnhelpfulFolderName(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" || low == "." || low == `\` || low == "/" {
		return true
	}
	if versionRe.MatchString(low) || uuidRe.MatchString(low) {
		return true
	}
	bad := map[string]bool{
		"windows": true, "system32": true, "syswow64": true, "app": true, "bin": true,
		"dist": true, "build": true, "resources": true, "temp": true,
		"tmp": true, "local": true, "roaming": true, "programs": true,
		"runtime": true, "payload": true, "daemon": true, "sidecars": true,
	}
	return bad[low]
}

// InferProject inspects CWD, CommandLine, ProcessName, and Port to build a rich project fingerprint.
func InferProject(procName, exePath, cwd, cmdLine string, port int) Fingerprint {
	fp := Fingerprint{}

	// 1. Identify well-known AI / developer infrastructure apps right away
	if kind, label := detectKnownApp(procName, exePath, cmdLine, port); kind != "" {
		fp.AppKind = kind
		fp.Framework = label
		fp.SuggestedName = label
	}

	// 2. Resolve best directory candidate (prefer meaningful CWD, fallback to script path in cmdLine)
	bestDir := pickBestDir(cwd, cmdLine, exePath)
	if bestDir != "" {
		fp.CWD = bestDir
		// Walk up up to 6 levels to locate project root markers & Git branch
		walkUpProjectRoot(&fp, bestDir)
	}

	// 3. Infer framework/runtime hints from command line if still blank
	if fp.Framework == "" {
		fp.Framework, fp.AppKind = inferRuntimeFromCmd(procName, cmdLine)
	}

	// 4. Compute clean suggested name
	if fp.SuggestedName == "" {
		switch {
		case fp.Project != "":
			fp.SuggestedName = fp.Project
		case strings.Contains(strings.ToLower(cmdLine), "node_modules"):
			if npmName := InferNpmPackageName(cmdLine); npmName != "" {
				fp.SuggestedName = npmName
				fp.Project = npmName
			}
		case fp.CWD != "":
			base := filepath.Base(fp.CWD)
			if !isUnhelpfulFolderName(base) {
				fp.SuggestedName = base
			}
		}
	}
	if fp.SuggestedName == "" && fp.CWD != "" {
		base := filepath.Base(fp.CWD)
		if !isUnhelpfulFolderName(base) {
			fp.SuggestedName = base
		}
	}
	if fp.SuggestedName == "" {
		clean := strings.TrimSuffix(procName, ".exe")
		if clean == "" {
			clean = "service"
		}
		fp.SuggestedName = beautifyAppName(clean)
	}

	return fp
}

func detectKnownApp(procName, exePath, cmdLine string, port int) (kind, label string) {
	blob := strings.ToLower(procName + " " + exePath + " " + cmdLine)
	switch {
	case strings.Contains(blob, "openclaw"):
		return "openclaw", "OpenClaw"
	case strings.Contains(blob, "ollama") || port == 11434:
		return "ollama", "Ollama"
	case strings.Contains(blob, "comfyui") || strings.Contains(blob, "comfy"):
		return "comfyui", "ComfyUI"
	case strings.Contains(blob, "open-webui") || strings.Contains(blob, "open_webui"):
		return "openwebui", "Open WebUI"
	case strings.Contains(blob, "lmstudio") || strings.Contains(blob, "lm-studio"):
		return "lmstudio", "LM Studio"
	case strings.Contains(blob, "dify"):
		return "dify", "Dify"
	case strings.Contains(blob, "vllm"):
		return "vllm", "vLLM"
	case strings.Contains(blob, "n8n") || port == 5678:
		return "n8n", "n8n"
	case strings.Contains(blob, "postgres") || port == 5432:
		return "postgres", "PostgreSQL"
	case strings.Contains(blob, "redis") || port == 6379:
		return "redis", "Redis"
	case strings.Contains(blob, "mongod") || port == 27017:
		return "mongo", "MongoDB"
	case strings.Contains(blob, "mysql") || port == 3306:
		return "mysql", "MySQL"
	case strings.Contains(blob, "storybook"):
		return "storybook", "Storybook"
	}
	return "", ""
}

func isGenericSystemDir(dir string) bool {
	if dir == "" {
		return true
	}
	lower := strings.ToLower(filepath.Clean(dir))
	if lower == `c:\windows` || strings.Contains(lower, `\windows\system32`) || strings.Contains(lower, `\windows\syswow64`) {
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && strings.EqualFold(lower, strings.ToLower(filepath.Clean(home))) {
		return true
	}
	if lower == `c:\` || lower == `/` {
		return true
	}
	return false
}

func pickBestDir(cwd, cmdLine, exePath string) string {
	// If CWD looks like an actual project folder (not System32 or bare Home), trust it first
	if cwd != "" && !isGenericSystemDir(cwd) {
		if st, err := os.Stat(cwd); err == nil && st.IsDir() {
			return filepath.Clean(cwd)
		}
	}
	// Otherwise inspect command line tokens for script/project paths
	if cmdLine != "" {
		matches := winPathRe.FindAllString(cmdLine, -1)
		matches = append(matches, unixPathRe.FindAllString(cmdLine, -1)...)
		for i := len(matches) - 1; i >= 0; i-- {
			cand := strings.TrimRight(matches[i], `"'.,;:)`)
			lower := strings.ToLower(cand)
			// Skip interpreter binaries themselves when searching for script path
			if strings.HasSuffix(lower, `\node.exe`) || strings.HasSuffix(lower, `\python.exe`) ||
				strings.HasSuffix(lower, `\cmd.exe`) || strings.HasSuffix(lower, `\powershell.exe`) ||
				strings.Contains(lower, `\program files\`) || strings.Contains(lower, `\appdata\local\programs\`) {
				continue
			}
			// Strip node_modules tail to get real project root
			if nmIdx := strings.Index(lower, `node_modules`); nmIdx > 0 {
				cand = strings.TrimRight(cand[:nmIdx], `\/`)
			}
			if st, err := os.Stat(cand); err == nil {
				if st.IsDir() {
					return filepath.Clean(cand)
				}
				return filepath.Dir(filepath.Clean(cand))
			}
		}
	}
	if cwd != "" {
		return filepath.Clean(cwd)
	}
	if exePath != "" && !strings.Contains(strings.ToLower(exePath), `\windows\`) {
		return filepath.Dir(filepath.Clean(exePath))
	}
	return ""
}

func walkUpProjectRoot(fp *Fingerprint, startDir string) {
	cur := filepath.Clean(startDir)
	for depth := 0; depth < 6; depth++ {
		if cur == "" || isGenericSystemDir(cur) {
			break
		}

		// Check package.json
		if fp.Project == "" {
			if raw, err := os.ReadFile(filepath.Join(cur, "package.json")); err == nil {
				parsePackageJSON(fp, raw, cur)
			}
		}

		// Check pyproject.toml
		if fp.Project == "" {
			if raw, err := os.ReadFile(filepath.Join(cur, "pyproject.toml")); err == nil {
				parsePyProject(fp, string(raw), cur)
			}
		}

		// Check go.mod
		if fp.Project == "" {
			if raw, err := os.ReadFile(filepath.Join(cur, "go.mod")); err == nil {
				parseGoMod(fp, string(raw), cur)
			}
		}

		// Check Cargo.toml
		if fp.Project == "" {
			if raw, err := os.ReadFile(filepath.Join(cur, "Cargo.toml")); err == nil {
				parseCargoToml(fp, string(raw), cur)
			}
		}

		// Check docker-compose.yml / compose.yaml
		if fp.Project == "" {
			for _, name := range []string{"docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"} {
				if _, err := os.Stat(filepath.Join(cur, name)); err == nil {
					fp.Project = filepath.Base(cur)
					fp.CWD = cur
					if fp.Framework == "" {
						fp.Framework = "Docker Compose"
						fp.AppKind = "docker"
					}
					break
				}
			}
		}

		// Check .git (file = worktree, dir = standard repo)
		if fp.GitBranch == "" {
			gitPath := filepath.Join(cur, ".git")
			if st, err := os.Stat(gitPath); err == nil {
				if st.IsDir() {
					fp.GitBranch = readGitHead(filepath.Join(gitPath, "HEAD"))
				} else {
					fp.IsWorktree = true
					if raw, err := os.ReadFile(gitPath); err == nil {
						line := strings.TrimSpace(string(raw))
						if strings.HasPrefix(line, "gitdir:") {
							gd := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
							if !filepath.IsAbs(gd) {
								gd = filepath.Join(cur, gd)
							}
							fp.GitBranch = readGitHead(filepath.Join(gd, "HEAD"))
						}
					}
				}
				if fp.Project == "" {
					fp.Project = filepath.Base(cur)
					fp.CWD = cur
				}
			}
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
}

func parsePackageJSON(fp *Fingerprint, raw []byte, dir string) {
	var pkg struct {
		Name            string            `json:"name"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return
	}
	if pkg.Name != "" {
		fp.Project = pkg.Name
	} else {
		fp.Project = filepath.Base(dir)
	}
	fp.CWD = dir
	has := func(k string) bool {
		_, ok1 := pkg.Dependencies[k]
		_, ok2 := pkg.DevDependencies[k]
		return ok1 || ok2
	}
	if fp.Framework == "" {
		switch {
		case has("next"):
			fp.Framework, fp.AppKind = "Next.js", "next"
		case has("nuxt"):
			fp.Framework, fp.AppKind = "Nuxt", "nuxt"
		case has("astro"):
			fp.Framework, fp.AppKind = "Astro", "astro"
		case has("vite"):
			fp.Framework, fp.AppKind = "Vite", "vite"
		case has("@nestjs/core"):
			fp.Framework, fp.AppKind = "NestJS", "node"
		case has("fastify"):
			fp.Framework, fp.AppKind = "Fastify", "node"
		case has("express"):
			fp.Framework, fp.AppKind = "Express", "node"
		case has("hono"):
			fp.Framework, fp.AppKind = "Hono", "node"
		case has("react"):
			fp.Framework, fp.AppKind = "React", "react"
		case has("vue"):
			fp.Framework, fp.AppKind = "Vue", "vue"
		case has("svelte"):
			fp.Framework, fp.AppKind = "Svelte", "svelte"
		default:
			fp.Framework, fp.AppKind = "Node.js", "node"
		}
	}
}

func parsePyProject(fp *Fingerprint, content string, dir string) {
	fp.Project = filepath.Base(dir)
	fp.CWD = dir
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "name") && strings.Contains(trim, "=") {
			parts := strings.SplitN(trim, "=", 2)
			name := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			if name != "" {
				fp.Project = name
				break
			}
		}
	}
	lower := strings.ToLower(content)
	if fp.Framework == "" {
		switch {
		case strings.Contains(lower, "fastapi"):
			fp.Framework, fp.AppKind = "FastAPI", "fastapi"
		case strings.Contains(lower, "streamlit"):
			fp.Framework, fp.AppKind = "Streamlit", "python"
		case strings.Contains(lower, "gradio"):
			fp.Framework, fp.AppKind = "Gradio", "python"
		case strings.Contains(lower, "django"):
			fp.Framework, fp.AppKind = "Django", "python"
		case strings.Contains(lower, "flask"):
			fp.Framework, fp.AppKind = "Flask", "python"
		default:
			fp.Framework, fp.AppKind = "Python", "python"
		}
	}
}

func parseGoMod(fp *Fingerprint, content string, dir string) {
	fp.CWD = dir
	fp.Project = filepath.Base(dir)
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "module ") {
			mod := strings.TrimSpace(strings.TrimPrefix(trim, "module "))
			if idx := strings.LastIndex(mod, "/"); idx >= 0 && idx+1 < len(mod) {
				fp.Project = mod[idx+1:]
			} else if mod != "" {
				fp.Project = mod
			}
			break
		}
	}
	if fp.Framework == "" {
		fp.Framework, fp.AppKind = "Go", "go"
	}
}

func parseCargoToml(fp *Fingerprint, content string, dir string) {
	fp.CWD = dir
	fp.Project = filepath.Base(dir)
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "name") && strings.Contains(trim, "=") {
			parts := strings.SplitN(trim, "=", 2)
			name := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			if name != "" {
				fp.Project = name
				break
			}
		}
	}
	if fp.Framework == "" {
		fp.Framework, fp.AppKind = "Rust", "rust"
	}
}

func readGitHead(headPath string) string {
	raw, err := os.ReadFile(headPath)
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(raw))
	if strings.HasPrefix(s, "ref: refs/heads/") {
		return strings.TrimPrefix(s, "ref: refs/heads/")
	}
	if len(s) >= 7 {
		return s[:7]
	}
	return s
}

func inferRuntimeFromCmd(procName, cmdLine string) (string, string) {
	blob := strings.ToLower(procName + " " + cmdLine)
	switch {
	case strings.Contains(blob, "vite"):
		return "Vite", "vite"
	case strings.Contains(blob, "next"):
		return "Next.js", "next"
	case strings.Contains(blob, "uvicorn") || strings.Contains(blob, "fastapi"):
		return "FastAPI", "fastapi"
	case strings.Contains(blob, "python"):
		return "Python", "python"
	case strings.Contains(blob, "node") || strings.Contains(blob, "bun") || strings.Contains(blob, "deno"):
		return "Node.js", "node"
	case strings.Contains(blob, "java"):
		return "Java", "java"
	case strings.Contains(blob, "docker"):
		return "Docker", "docker"
	case strings.Contains(blob, "nginx") || strings.Contains(blob, "caddy"):
		return "Proxy", "proxy"
	}
	return "", ""
}
