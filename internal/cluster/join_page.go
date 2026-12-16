package cluster

import (
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// WindowsJoinCommand returns a universal Windows one-liner using Windows' built-in curl.exe
// (no PowerShell script eval, works identically in CMD, PowerShell 5.1/7+, and Win+R, safe for spaces in username).
func WindowsJoinCommand(hubBase, token string) string {
	return fmt.Sprintf(
		`cmd /c "cd /d %%LOCALAPPDATA%% && curl.exe -fL --noproxy * --create-dirs -o PortDeck\portdeck.exe %s/api/v1/cluster/binary/windows/amd64 && start /b PortDeck\portdeck.exe agent --hub %s --token %s"`,
		hubBase, hubBase, token,
	)
}

// UnixJoinCommand returns the macOS / Linux one-liner.
func UnixJoinCommand(hubBase, token string) string {
	return fmt.Sprintf(`curl -fsSL "%s/join/%s?script=sh" | sh`, hubBase, token)
}

// ServeJoinPage serves the browser onboarding page (/join/<token>) or helper scripts (?script=cmd|sh).
func (h *Hub) ServeJoinPage(w http.ResponseWriter, r *http.Request, token string) {
	tok, ok := h.ValidateJoinToken(token)
	if !ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusGone)
		_, _ = fmt.Fprint(w, `<!doctype html><html><body style="background:#09090b;color:#f4f4f5;font-family:system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;display:grid;place-items:center;height:100vh;margin:0"><div style="text-align:center;max-width:420px;padding:32px;border:1px solid rgba(255,255,255,.12);border-radius:16px;background:#111113"><h2 style="margin:0 0 8px">配对链接已失效 / Pairing Link Expired</h2><p style="color:#a1a1aa;font-size:14px;line-height:1.6">该一次性配对码已过期或已被使用，请在 PortDeck 主控端重新生成一个配对链接。</p></div></body></html>`)
		return
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	hubBase := fmt.Sprintf("%s://%s", scheme, r.Host)

	switch r.URL.Query().Get("script") {
	case "cmd":
		hubPort := "19800"
		if _, p, err := net.SplitHostPort(r.Host); err == nil && p != "" {
			hubPort = p
		}
		// Clean native Windows batch launcher using built-in curl.exe (zero PowerShell eval)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="portdeck-join-%s.cmd"`, tok.Token))
		lines := []string{
			"@echo off",
			"chcp 65001 >nul",
			"title PortDeck Cluster Agent",
			`set "PD_DIR=%LOCALAPPDATA%\PortDeck"`,
			`set "PD_BIN=%PD_DIR%\portdeck.exe"`,
			`echo [PortDeck] Downloading Windows agent from ` + hubBase + `...`,
			fmt.Sprintf(`curl.exe -fL --noproxy * --create-dirs -o "%%PD_BIN%%" "%s/api/v1/cluster/binary/windows/amd64"`, hubBase),
			`if errorlevel 1 (`,
			fmt.Sprintf(`  echo [PortDeck] Download failed. Check Hub LAN IP and Windows Firewall on port %s.`, hubPort),
			`  pause`,
			`  exit /b 1`,
			`)`,
			`echo [PortDeck] Starting background cluster agent...`,
			fmt.Sprintf(`start "" /b "%%PD_BIN%%" agent --hub "%s" --token "%s" > "%%PD_DIR%%\agent.log" 2>&1`, hubBase, tok.Token),
			`timeout /t 2 /nobreak >nul`,
			`echo [PortDeck] Connected! You can close this window and check your PortDeck console.`,
			`pause`,
			"",
		}
		_, _ = fmt.Fprint(w, strings.Join(lines, "\r\n"))
		return

	case "sh":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintf(w, `#!/usr/bin/env sh
set -eu
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
esac
DIR="$HOME/.portdeck/bin"
mkdir -p "$DIR"
BIN="$DIR/portdeck"
echo "[PortDeck] Downloading agent ($OS/$ARCH) from %s..."
curl -fsSL --noproxy '*' "%s/api/v1/cluster/binary/$OS/$ARCH" -o "$BIN"
chmod +x "$BIN"
echo "[PortDeck] Pairing and starting agent in background..."
nohup "$BIN" agent --hub "%s" --token "%s" > "$HOME/.portdeck/agent.log" 2>&1 &
echo "[PortDeck] Connected! Check your Hub console."
`, hubBase, hubBase, hubBase, tok.Token)
		return
	}

	psCmd := WindowsJoinCommand(hubBase, tok.Token)
	shCmd := UnixJoinCommand(hubBase, tok.Token)
	cmdDownloadURL := fmt.Sprintf("%s/join/%s?script=cmd", hubBase, tok.Token)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = joinPageTmpl.Execute(w, map[string]string{
		"Token":          tok.Token,
		"HubBase":        hubBase,
		"PsCmd":          psCmd,
		"ShCmd":          shCmd,
		"CmdDownloadURL": cmdDownloadURL,
		"ExpiresIn":      fmt.Sprintf("%d min", int(tok.ExpiresAt.Sub(tok.CreatedAt).Minutes())),
	})
}

func isAllowedBinaryOS(osName string) bool {
	switch osName {
	case "windows", "darwin", "linux":
		return true
	default:
		return false
	}
}

func isAllowedBinaryArch(arch string) bool {
	switch arch {
	case "amd64", "arm64", "386", "arm":
		return true
	default:
		return false
	}
}

// ServeBinary streams a matching PortDeck binary over LAN.
// Supports both `/api/v1/cluster/binary?os=windows&arch=amd64` and clean path `/api/v1/cluster/binary/windows/amd64`.
func (h *Hub) ServeBinary(w http.ResponseWriter, r *http.Request) {
	reqOS := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("os")))
	reqArch := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("arch")))

	if rest := strings.TrimPrefix(r.URL.Path, "/api/v1/cluster/binary/"); rest != r.URL.Path && rest != "" {
		parts := strings.Split(strings.Trim(rest, "/"), "/")
		if len(parts) >= 1 && parts[0] != "" {
			reqOS = strings.ToLower(strings.TrimSpace(parts[0]))
		}
		if len(parts) >= 2 && parts[1] != "" {
			reqArch = strings.ToLower(strings.TrimSpace(parts[1]))
		}
	}

	if reqOS == "" {
		reqOS = runtime.GOOS
	}
	if reqArch == "" {
		reqArch = runtime.GOARCH
	}
	if !isAllowedBinaryOS(reqOS) || !isAllowedBinaryArch(reqArch) {
		http.Error(w, "invalid target os or arch", http.StatusBadRequest)
		return
	}

	ext := ""
	if reqOS == "windows" {
		ext = ".exe"
	}

	// 1. Check ~/.portdeck/bin/portdeck-<os>-<arch>[.exe]
	binDir := filepath.Join(h.store.BaseDir(), "bin")
	candidate := filepath.Join(binDir, fmt.Sprintf("portdeck-%s-%s%s", reqOS, reqArch, ext))
	if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="portdeck%s"`, ext))
		http.ServeFile(w, r, candidate)
		return
	}

	// 2. If requesting the same OS/arch as the Hub, serve the Hub's running binary directly.
	if reqOS == runtime.GOOS && reqArch == runtime.GOARCH {
		if selfExe, err := os.Executable(); err == nil {
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="portdeck%s"`, ext))
			http.ServeFile(w, r, selfExe)
			return
		}
	}

	http.Error(w, fmt.Sprintf("Binary for %s/%s not staged in ~/.portdeck/bin/ (place portdeck-%s-%s%s there for LAN distribution)", reqOS, reqArch, reqOS, reqArch, ext), http.StatusNotFound)
}

var joinPageTmpl = template.Must(template.New("join").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>Join PortDeck Cluster</title>
<style>
  :root { color-scheme: dark; }
  body { margin:0; min-height:100vh; display:grid; place-items:center; background:#09090b; color:#f4f4f5; font-family:Inter,system-ui,-apple-system,'PingFang SC','Microsoft YaHei',sans-serif; padding:24px; }
  .card { width:100%; max-width:620px; background:#111113; border:1px solid rgba(255,255,255,.1); border-radius:18px; padding:32px; box-shadow:0 24px 80px rgba(0,0,0,.7); }
  .badge { display:inline-flex; align-items:center; gap:8px; font-size:12px; font-family:ui-monospace,Consolas,monospace; color:#34d399; background:rgba(16,185,129,.1); border:1px solid rgba(16,185,129,.25); padding:4px 10px; border-radius:999px; }
  .dot { width:7px; height:7px; border-radius:50%; background:#10b981; box-shadow:0 0 8px #10b981; }
  h1 { margin:16px 0 8px; font-size:21px; letter-spacing:-.02em; }
  p { margin:0 0 20px; color:#a1a1aa; font-size:13.5px; line-height:1.65; }
  .tabs { display:flex; gap:8px; margin-bottom:14px; }
  .tab { background:#18181b; border:1px solid rgba(255,255,255,.08); color:#a1a1aa; padding:7px 14px; border-radius:8px; cursor:pointer; font-size:12.5px; font-weight:500; }
  .tab.active { background:#27272a; color:#fff; border-color:rgba(255,255,255,.22); }
  pre { background:#0c0c0e; border:1px solid rgba(255,255,255,.1); border-radius:12px; padding:14px 16px; overflow-x:auto; font-family:ui-monospace,Consolas,monospace; font-size:12.5px; color:#e4e4e7; margin:0 0 12px; white-space:pre-wrap; word-break:break-all; }
  .hint { font-size:12px; color:#71717a; margin:0 0 14px; }
  .actions { display:flex; gap:10px; flex-wrap:wrap; }
  button.copy, a.dl { flex:1; min-width:180px; text-align:center; text-decoration:none; padding:11px 14px; border-radius:10px; font-weight:600; font-size:13.5px; cursor:pointer; box-sizing:border-box; }
  button.copy { border:0; background:#f4f4f5; color:#09090b; }
  button.copy:hover { background:#ffffff; }
  a.dl { border:1px solid rgba(255,255,255,.16); background:#18181b; color:#f4f4f5; }
  a.dl:hover { background:#27272a; }
  .meta { margin-top:20px; display:flex; justify-content:space-between; font-size:11.5px; color:#71717a; font-family:ui-monospace,Consolas,monospace; }
</style>
</head>
<body>
<div class="card">
  <span class="badge"><span class="dot"></span>PAIRING CODE {{.Token}}</span>
  <h1 id="title">将本机接入 PortDeck 集群</h1>
  <p id="desc">无需 SSH 或手动安装环境。复制下方命令运行（或 Windows 直接下载 .cmd 脚本双击），本机将自动从局域网主控机拉取单文件节点程序并立即上线。</p>
  <div class="tabs">
    <button class="tab" id="t-win" onclick="pick('win')">Windows (CMD / PowerShell)</button>
    <button class="tab" id="t-mac" onclick="pick('unix')">macOS / Linux</button>
  </div>
  <pre id="cmd"></pre>
  <div class="hint" id="hint"></div>
  <div class="actions">
    <button class="copy" id="copyBtn" onclick="copyCmd()">复制接入命令</button>
    <a class="dl" id="dlBtn" href="{{.CmdDownloadURL}}" download>下载 .cmd 一键双击运行</a>
  </div>
  <div class="meta">
    <span>HUB: {{.HubBase}}</span>
    <span>ONE-TIME · {{.ExpiresIn}}</span>
  </div>
</div>
<script>
const isZh = (navigator.language || '').toLowerCase().startsWith('zh');
const cmds = { win: {{.PsCmd}}, unix: {{.ShCmd}} };
let cur = navigator.platform.toLowerCase().includes('win') ? 'win' : 'unix';

if (!isZh) {
  document.getElementById('title').textContent = 'Connect This Machine to PortDeck';
  document.getElementById('desc').textContent = 'No SSH required. Run the one-liner below (or download the .cmd launcher on Windows) to pull the lightweight agent over LAN and pair automatically.';
  document.getElementById('copyBtn').textContent = 'Copy Command';
  document.getElementById('dlBtn').textContent = 'Download 1-Click .cmd';
}

function pick(k) {
  cur = k;
  document.getElementById('cmd').textContent = cmds[k];
  document.getElementById('t-win').classList.toggle('active', k === 'win');
  document.getElementById('t-mac').classList.toggle('active', k === 'unix');
  document.getElementById('dlBtn').style.display = k === 'win' ? 'inline-block' : 'none';
  document.getElementById('hint').textContent = k === 'win'
    ? (isZh ? '兼容 Windows CMD 命令提示符、PowerShell 与 Win+R 运行框，直接粘贴回车即可。' : 'Works identically in CMD, PowerShell 5.1/7+, and Win+R.')
    : (isZh ? '在 macOS 或 Linux 终端中粘贴回车即可自动后台运行。' : 'Paste into Terminal on macOS or Linux.');
}
function copyCmd() {
  navigator.clipboard.writeText(cmds[cur]);
  const b = document.getElementById('copyBtn');
  b.textContent = isZh ? '已复制到剪贴板' : 'Copied to Clipboard';
  setTimeout(() => b.textContent = isZh ? '复制接入命令' : 'Copy Command', 1800);
}
pick(cur);
</script>
</body>
</html>`))
