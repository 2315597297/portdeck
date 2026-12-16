# PortDeck Antigravity Plugin

> **Plugin Support Scope:** Official first-party plugin packaging currently **only supports Antigravity (反重力)**. Native plugins for other IDEs or agent clients may be considered in the future. Meanwhile, PortDeck's standard MCP endpoint (`http://127.0.0.1:19800/mcp` or `portdeck mcp-stdio`) can still be configured manually in standard MCP clients.

This plugin bundles:

- `mcp_config.json` — launches `portdeck mcp-stdio` (automatically starts the local Hub on demand and exposes the single-entry `portdeck` tool at ~450 tokens).
- `rules/AGENTS.md` — keeps PortDeck strictly passive (direct links only) and aligns card/group naming with your conversation language.
- `skills/portdeck/SKILL.md` — concise action recipes for `status`, `scan`, `group`, `organize`, `bookmark`, and `set_cover`.

## Installation

**No-code option:** Download a prebuilt binary from GitHub Releases (or open the PortDeck repository in Antigravity and ask the AI to compile the binary and copy `plugins/antigravity/` into your Antigravity plugins folder for you).

**Manual steps:**
1. Obtain `portdeck` (or `portdeck.exe` on Windows) from GitHub Releases or build from source, then place it on your system `PATH` (for example `$GOPATH/bin` or `/usr/local/bin`).
   - If you prefer an absolute path instead of `PATH`, update `"command"` in `mcp_config.json` to point directly to your binary.
2. Copy this `plugins/antigravity/` directory to your Antigravity plugins folder as `portdeck`:
   - **Windows:** `%USERPROFILE%\.gemini\config\plugins\portdeck`
   - **macOS / Linux:** `~/.gemini/config/plugins/portdeck`
3. Reload Antigravity. You can now ask your assistant in plain language to inspect local ports, create project groups, bookmark dashboards, or update card notes and covers.
