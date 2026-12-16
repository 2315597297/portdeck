<div align="center">

# PortDeck

**A passive, zero-interception console for every local dev server, desktop service, URL bookmark, and home-cluster machine.**

[English](README.md) | [简体中文](README.zh-CN.md)

[![CI](https://github.com/2315597297/portdeck/actions/workflows/ci.yml/badge.svg)](https://github.com/2315597297/portdeck/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-Pure%20Go%20(CGO__ENABLED%3D0)-00ADD8.svg)](go.mod)

</div>

---

## Screenshots

![PortDeck Obsidian Dark Overview](docs/screenshots/overview-dark-en.png)

| Tactile Ceramic Light | Multi-Port App Roster |
| :---: | :---: |
| ![PortDeck Light Mode](docs/screenshots/overview-light-en.png) | ![PortDeck Multi-Port Roster](docs/screenshots/inspector-roster-en.png) |

| Process-Tree RAM & Git Worktree | 10-Second Multi-Machine LAN Cluster |
| :---: | :---: |
| ![PortDeck Inspector Drawer](docs/screenshots/inspector-en.png) | ![PortDeck Cluster Pairing](docs/screenshots/cluster-en.png) |

---

## Why PortDeck Is Built This Way

When you run multiple local web apps, Git worktrees, databases, desktop tools, and a second machine on your home LAN, `localhost` quickly turns into guesswork: you forget which project owns `:5173`, wonder what is silently eating 4 GB of RAM, and keep re-typing local URLs.

Many local port dashboards try to solve this by wrapping your processes in a custom supervisor or routing every request through a local `*.localhost` reverse proxy. PortDeck intentionally takes the **opposite** approach:

1. **Strictly passive & direct-link-only (zero interception, zero process wrapping)**
   Putting a reverse proxy or process wrapper in front of dev servers breaks HMR WebSockets, masks stack traces, creates a single point of failure, and forces every terminal workflow to bend around the dashboard. PortDeck stays completely out of the data path: you start and stop servers normally in whatever terminal or tool you already use. PortDeck passively reads the OS TCP table every 2.5 seconds and links straight to the real address (`http://127.0.0.1:5173`, an explicit LAN IP bind, or a saved `https://` URL). Closing PortDeck never interrupts a single running service.

2. **Exclusive process-tree RAM + fair-share multi-port attribution**
   Looking only at the listening PID misses child workers spawned by `npm`, `vite`, `uvicorn`, or shell wrappers. Conversely, recursively summing descendants without boundaries lets an IDE or launcher swallow the RAM of independent child servers, and a single process listening on 10 ports would get counted 10 times. PortDeck walks each listener's process tree **exclusively** (stopping at child PIDs that listen on their own ports) and attributes shared-PID memory proportionally across cards—so totals always reconcile cleanly with real machine usage.

3. **One compact MCP tool (~450 tokens) instead of dozens of noisy endpoints**
   Exposing 15–20 separate MCP tools bloats the model's context window on every turn and increases tool-selection mistakes. PortDeck consolidates everything into a single `portdeck` tool (`status`, `scan`, `group`, `organize`, `bookmark`, `set_cover`) with a strict JSON Schema validated by automated tests for cross-model compatibility.

4. **Single zero-CGO Go binary with native OS APIs and clean Windows ergonomics**
   On Windows, PortDeck queries the kernel TCP table directly via `GetExtendedTcpTable` (`< 1 ms`, no admin prompt, no `netstat` subprocess spam), extracts native PE `.exe` icons directly in Go, and pairs LAN machines using built-in `curl.exe` and `netsh.exe` instead of `powershell -ExecutionPolicy Bypass` or `irm | iex` one-liners that trigger antivirus alerts.

---

## Key Features

- **Zero-Elevation Live Port Discovery** — Native Windows kernel TCP table scanning (`iphlpapi.dll`), Linux `ss`/`lsof` + `/proc`, and macOS `lsof`/`ps`, refreshing every 2.5 seconds with deterministic ordering and zero card flicker.
- **Automatic Project Fingerprinting & Git Worktree Awareness** — Traces listening port → PID → working directory / command line → `package.json`, `pyproject.toml`, `go.mod`, `Cargo.toml`, `docker-compose.yml`, `.git/HEAD` (including Worktrees), plus live HTML `<title>` and `<meta name="description">`.
- **Smart Multi-Port App Stacking & Deck Groups** — Automatically stacks multiple ports belonging to the same desktop bundle or project into one tidy card (expandable into a full vertical Port Roster), while letting you drag-and-drop cards into custom color-coded **Deck Groups** and persist your exact layout.
- **Native Icon Extraction & Brand Accent Sampling** — Automatically pulls crisp icons from Windows PE executables, project `public/` directories, or live HTTP favicons and samples their dominant brand color for card headers—plus custom uploaded or linked cover art.
- **Web Links & Desktop App Focus** — Opens web UIs directly in the browser, brings native desktop apps (even when minimized to the system tray) straight to the foreground, and stores external web URL bookmarks alongside local services.
- **10-Second Multi-Machine LAN Cluster (Zero SSH)** — Generate a one-time 6-character pairing code from the **Cluster** modal, open `/join/<CODE>` on your Mac mini, Linux box, or second Windows PC, and run a single command to pull the agent over LAN. Includes one-click Windows Firewall inbound rule detection and UAC allow helper.
- **Decoupled, Hot-Swappable UI & YAML Locale Packs** — Ships with built-in **Obsidian Dark** and **Tactile Ceramic Light** finishes, English and Simplified Chinese packs, plus zero-rebuild hot-loading for custom UIs in `~/.portdeck/ui/` and custom languages in `~/.portdeck/locales/*.yaml`.

---

## Using PortDeck with AI Assistants (MCP Guide)

> **You do not need to know how to code to use this.** Think of **MCP (Model Context Protocol)** as a standard USB port between your AI assistant and local apps: once plugged in, your assistant can read and organize your PortDeck board directly from ordinary conversation.

### What Your AI Assistant Can Do via MCP

PortDeck includes a built-in MCP server exposing a single lightweight tool named `portdeck` (~450 tokens). Your AI assistant can use it to:

- Check which local and LAN services are currently running and how much RAM each uses
- Trigger an immediate port scan
- Create project groups and move cards into them
- Batch rename cards, add short notes, hide noisy services, or group related ports
- Bookmark external websites or local URLs with descriptions
- Set custom cover images from local image files or URLs

PortDeck's MCP instructions also tell your assistant to **match the language of your conversation** automatically (for example, Chinese chat produces natural Chinese card names and notes; English chat produces English names).

### Everyday Examples ("Just Say This to Your AI")

| What you want | Just ask your AI assistant |
| --- | --- |
| See what is running and eating memory | *"Check PortDeck and tell me which local services are using the most RAM right now."* |
| Create a group and tidy up active servers | *"Create a 'Frontend' group in PortDeck and move ports 5173 and 3000 into it with clear names."* |
| Bookmark useful web consoles | *"Bookmark `https://dash.cloudflare.com` in PortDeck under 'Ops' with the note 'DNS & CDN'."* |
| Add notes so you remember what a port is for | *"Update port 8080 in PortDeck to be named 'Billing API' with the note 'Local webhook testing'."* |
| Set a card cover image | *"Set `/path/to/banner.png` as the cover image for 'Admin Portal' in PortDeck."* |

### Plugin Support Notice

> **Currently, official first-party plugin integration only supports Antigravity (反重力).**
> Dedicated plugin packages for other AI editors or clients may be considered in the future.
>
> If you use another standard MCP client, you can still connect directly to PortDeck's standard MCP endpoints using the JSON snippets below.

#### Option 1: Antigravity Plugin (Official First-Party Support)

A ready-to-install Antigravity plugin bundle lives in [`plugins/antigravity/`](plugins/antigravity/README.md).

**Easiest path (no coding required):**
- Download the prebuilt executable for your OS from **GitHub Releases** (published automatically whenever a `v*` tag is released), **or** simply download/clone this repository, open the folder in **Antigravity**, and tell the AI:
  > *"Build PortDeck for my machine, install the `plugins/antigravity` plugin into my Antigravity plugins folder, and point its `mcp_config.json` to the built binary."*
- Reload Antigravity and start talking to your assistant normally.

**Manual installation steps:**
1. **Get the `portdeck` binary** — Download a prebuilt release binary or follow [Build from Source](#build-from-source) below to produce `portdeck.exe` (Windows) or `portdeck` (macOS / Linux), then place it on your `PATH` (or edit `"command"` in `plugins/antigravity/mcp_config.json` to the binary's full path).
2. **Copy the plugin folder** — Copy `plugins/antigravity/` into your Antigravity plugins directory named `portdeck`:
   - **Windows:** `%USERPROFILE%\.gemini\config\plugins\portdeck`
   - **macOS / Linux:** `~/.gemini/config/plugins/portdeck`
3. **Reload Antigravity & talk to your AI** — `portdeck mcp-stdio` automatically boots the local PortDeck Hub on demand whenever the tool is called. You can also verify the MCP endpoint any time from the web console by clicking **MCP** in the top bar and pressing **Run Live MCP Call**.

#### Option 2: Standard MCP Clients (Manual Config)

- **STDIO Bridge (Recommended — automatically starts the local Hub on demand):**

```json
{
  "mcpServers": {
    "portdeck": {
      "command": "portdeck",
      "args": ["mcp-stdio"]
    }
  }
}
```

- **Streamable HTTP (when the PortDeck Hub is already running):**

```json
{
  "mcpServers": {
    "portdeck": {
      "url": "http://127.0.0.1:19800/mcp"
    }
  }
}
```

#### MCP Tool Actions Reference

| Action | Purpose | Key Arguments |
| --- | --- | --- |
| `status` | List active nodes, groups, non-system services, RAM, and direct URLs | — |
| `scan` | Trigger an immediate OS port scan | — |
| `group` | Create a deck group (and optionally assign items) | `group`, `color?`, `items?` |
| `organize` | Batch rename, group, stack, annotate, hide, or set cover on cards | `items: [{ target, name?, collection?, group?, note?, cover_url?, hidden? }]` |
| `bookmark` | Save an external URL or local port shortcut | `name`, `url` or `port`, `group?`, `default_path?`, `note?`, `cover?` |
| `set_cover` | Import a local image or image URL and apply it to a card or group | `name` or `group`, `cover` |

---

## Dependencies & Prerequisites

### Runtime Dependencies (Built Binary)

The compiled `portdeck` executable is a **single standalone binary** (`CGO_ENABLED=0`) with the web UI embedded inside it—no Node.js, database, or runtime libraries are required to run it.

| Platform | Runtime Requirements |
| --- | --- |
| **Windows 10 / 11** | None (uses built-in Win32 APIs: `iphlpapi.dll`, `psapi.dll`, `user32.dll`, `shell32.dll`; built-in `curl.exe` & `netsh.exe` for LAN pairing/firewall) |
| **macOS** | Built-in `lsof`, `ps`, `sysctl`, `open` |
| **Linux** | Standard `ss` (from `iproute2`) or `lsof`, plus `ps` and `/proc` |

### Build Dependencies (From Source)

| Dependency | Version | Purpose |
| --- | --- | --- |
| **Go** | `1.26+` (matches `go.mod`) | Compiles the single zero-CGO backend & CLI binary |
| **Node.js & npm** | Node `20+` / npm `10+` | Builds the React 19 + Tailwind CSS v4 + Motion frontend into `internal/server/uidist` |

Go module dependencies (minimal):
- `github.com/gorilla/websocket` — Hub ↔ Agent LAN WebSocket transport
- `golang.org/x/sys` — Direct Win32 kernel/registry/process inspection on Windows

---

## Installation & Quick Start

### Option A: Prebuilt Binary (Fastest, No Build Tools Required)

Once a release tag (`v*`) is published on **GitHub Releases**, download the standalone binary for your OS and architecture (`portdeck-windows-amd64.exe`, `portdeck-darwin-arm64`, `portdeck-darwin-amd64`, `portdeck-linux-amd64`, or `portdeck-linux-arm64`), optionally verify it against `checksums.txt`, and run it directly.

### Option B: Build from Source

```bash
# 1. Clone the repository
git clone https://github.com/2315597297/portdeck.git
cd portdeck

# 2. Build the frontend into Go's embedded asset directory
cd ui
npm install
npm run build:embed
cd ..

# 3. Compile a standalone zero-CGO binary
# Windows (do NOT pass -ldflags="-s -w" on unsigned Windows builds to avoid AV false positives)
CGO_ENABLED=0 go build -trimpath -o portdeck.exe ./cmd/portdeck

# macOS / Linux (or simply run: make build)
CGO_ENABLED=0 go build -trimpath -o portdeck ./cmd/portdeck
```

### Launch the Console

```bash
# Start Hub on default port 19800 (accessible on localhost and LAN for cluster pairing)
./portdeck

# Or bind strictly to localhost if you do not need LAN cluster pairing
./portdeck serve --host 127.0.0.1 --port 19800
```

Open **`http://localhost:19800`** in your browser. All runtime state (`state.json`, extracted icons, custom covers, external UIs, locale packs) is stored cleanly under `~/.portdeck/`.

### CLI Reference

```text
portdeck [serve] [--port 19800] [--host 0.0.0.0]         Start Hub console & passive scanner
portdeck agent --hub <url> [--token <code>] [--name ...] Connect this machine to a Hub over LAN
portdeck ls [--all]                                      List active services & process-tree RAM
portdeck bookmark --name <n> (--url <u> | --port <p>)    Save a direct URL or local port bookmark
portdeck stop <name-or-id>                               Terminate a discovered local process tree
portdeck mcp-stdio                                       Bridge stdio MCP client to Hub /mcp
portdeck version                                         Print binary version
```

### Connect a Second Machine Over LAN (Cluster)

1. Click **Cluster** in the PortDeck header (`http://localhost:19800`).
2. *(Windows Hub)* If Windows Firewall blocks inbound LAN access to port `19800`, click **Allow Port (UAC)** right inside the modal.
3. *(Optional cross-OS distribution)* If your secondary machine runs a different OS/arch from the Hub, pre-stage cross-compiled binaries in `~/.portdeck/bin/`:
   ```bash
   CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o ~/.portdeck/bin/portdeck-darwin-arm64 ./cmd/portdeck
   CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o ~/.portdeck/bin/portdeck-linux-amd64  ./cmd/portdeck
   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ~/.portdeck/bin/portdeck-windows-amd64.exe ./cmd/portdeck
   ```
4. Open the generated `http://<hub-lan-ip>:19800/join/<CODE>` link on your second machine and run the one-line command (or download the 1-click `.cmd` on Windows).

---

## Custom UIs & Extra Languages (Zero Rebuild)

- **Custom UI Hot-Swap:** Drop any standalone `index.html` (and optional `theme.json`) into `~/.portdeck/ui/<theme-name>/`, connect via `/sdk/portdeck-sdk.js`, and switch from the header Palette icon. See [`docs/CUSTOM_UI_GUIDE.md`](docs/CUSTOM_UI_GUIDE.md) and [`ui-contract.json`](ui-contract.json).
- **Custom YAML Language Packs:** Copy [`ui/src/locales/en.yaml`](ui/src/locales/en.yaml), translate its values, and drop it into `~/.portdeck/locales/ja.yaml` (or any locale code). PortDeck discovers and loads it automatically in the header language switcher.

---

## Project Architecture

```text
portdeck/
├── cmd/portdeck/               # CLI entrypoint, Hub/Agent launchers, mcp-stdio auto-start bridge
├── internal/
│   ├── model/                  # Canonical domain types (Service, Node, DeckGroup, Snapshot, OrganizeAction)
│   ├── scanner/                # Native TCP scanner, process-tree RAM, fingerprinting, grouping & app_names
│   ├── icons/                  # Pure-Go Windows PE .rsrc icon extractor, ICO/DIB decoder & dominant color sampler
│   ├── store/                  # Atomic JSON persistence (~/.portdeck/state.json), external UI & locale discovery
│   ├── server/                 # Hub HTTP control plane (server.go, snapshot.go, handlers.go, organize.go, sse.go, unify.go)
│   ├── cluster/                # LAN WebSocket Hub/Agent, /join onboarding page, binary staging & Windows Firewall check
│   └── mcp/                    # Single-entry ~450-token JSON-RPC 2.0 MCP server + strict schema tests
├── ui/                         # React 19 + TypeScript + Tailwind CSS v4 + Motion frontend (embedded into Go binary)
│   ├── public/sdk/             # Zero-dependency PortDeckSDK for custom drop-in UIs
│   └── src/
│       ├── components/         # DeckBoard (deck/), ServiceCard (card/), InspectorDrawer (inspector/), Header & Modals
│       └── locales/            # Built-in YAML language packs (en.yaml, zh-CN.yaml)
├── plugins/antigravity/        # Official first-party Antigravity plugin bundle (MCP config, rules, SKILL.md)
├── docs/                       # Custom UI guide & screenshot showcase directory
├── Makefile                    # Common build, test, format, and cross-compile targets
├── CHANGELOG.md                # Release history
└── ui-contract.json            # Machine-readable REST / SSE / Snapshot contract
```

---

## Data Storage & Uninstall

All local state lives in one directory (`~/.portdeck/`, or `%USERPROFILE%\.portdeck\` on Windows):

| Path | Contents |
| --- | --- |
| `~/.portdeck/state.json` | Saved bookmarks, Deck Groups, custom names/notes, card layout order, paired LAN nodes |
| `~/.portdeck/icons/` | Cached native icons extracted from executables, project folders, and favicons |
| `~/.portdeck/covers/` | Uploaded or imported card cover images |
| `~/.portdeck/ui/` | Optional custom hot-swappable UI themes |
| `~/.portdeck/locales/` | Optional extra YAML language packs |
| `~/.portdeck/bin/` | Optional staged cross-OS binaries for LAN cluster distribution |

To **reset** PortDeck to a fresh state or **uninstall** it completely:
1. Stop any running `portdeck` process.
2. Delete the `portdeck` / `portdeck.exe` binary (and `~/.gemini/config/plugins/portdeck` if you installed the Antigravity plugin).
3. Delete `~/.portdeck/` if you want to remove all saved bookmarks, groups, and cached assets.

---

## FAQ & Troubleshooting

- **Port `19800` is already in use — how do I change it?**
  Run `portdeck serve --port 19900` (and pass `--hub http://127.0.0.1:19900` or set `PORTDECK_HUB=http://127.0.0.1:19900` when using `mcp-stdio` or CLI commands).
- **Does PortDeck require Administrator / `sudo` privileges?**
  No. Standard port discovery, RAM telemetry, icon extraction, and direct links work with normal user privileges. On Windows, UAC is only requested if you explicitly click **Allow Port (UAC)** inside the Cluster modal to add a Windows Firewall inbound rule for LAN pairing.
- **Windows Defender / SmartScreen warns about an unrecognized app on first launch.**
  Open-source builds without a paid Authenticode code-signing certificate can trigger a first-run SmartScreen prompt. Either verify the SHA-256 checksum from `checksums.txt` (or build from source yourself) and click **More info → Run anyway**.
- **Another machine on my LAN cannot open `/join/<CODE>`.**
  Make sure PortDeck was started without `--host 127.0.0.1` (default binds `0.0.0.0`), both machines are on the same LAN subnet, and your OS firewall allows inbound TCP traffic on PortDeck's Hub port. On Windows, open **Cluster** in the top bar and use the built-in **Allow Port (UAC)** button.

---

## Security Note

PortDeck is built for local development machines and trusted LANs. On public or untrusted networks, launch with `--host 127.0.0.1` so the Hub only listens on loopback. See [`SECURITY.md`](SECURITY.md) for details on CORS rules, localhost-only restrictions, and vulnerability reporting.

## Contributing & License

Contributions are welcome—please read [`CONTRIBUTING.md`](CONTRIBUTING.md) before opening a pull request.

Released under the [MIT License](LICENSE).
