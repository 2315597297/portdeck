# Changelog

All notable changes to PortDeck will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2026-12-16

### Added
- Passive local port discovery across Windows (`GetExtendedTcpTable`), macOS (`lsof`/`ps`), and Linux (`ss`/`lsof` + `/proc`) with 2.5-second differential refresh and zero traffic interception.
- Exclusive process-tree RAM telemetry with fair-share attribution across multi-port listeners and 24-sample memory sparklines.
- Automatic project fingerprinting (`package.json`, `pyproject.toml`, `go.mod`, `Cargo.toml`, `docker-compose.yml`, `.git/HEAD` including Git worktrees) and live HTTP `<title>` / description probing.
- Multi-port app stacking and drag-and-drop custom **Deck Groups** with inline creation, color cycling, collapse preview strips, and persistent layout order.
- Native icon extraction in pure Go (Windows PE `.rsrc` icons, project icon files, and live HTTP favicons) plus dominant brand accent color sampling and custom cover uploads.
- Multi-machine LAN cluster pairing via one-time `/join/<CODE>` onboarding links, WebSocket transport, cross-OS binary staging (`~/.portdeck/bin/`), and Windows Firewall inbound check / UAC allow helper.
- Single-entry low-token MCP server (`/mcp` and `portdeck mcp-stdio`) exposing `status`, `scan`, `group`, `organize`, `bookmark`, and `set_cover`.
- Official Antigravity plugin bundle in `plugins/antigravity/`.
- Hot-swappable custom UI loading (`~/.portdeck/ui/`) with `/sdk/portdeck-sdk.js` fallback and external YAML language packs (`~/.portdeck/locales/*.yaml`).
- Bilingual documentation (`README.md`, `README.zh-CN.md`), contributor and security policies, CI workflow, and multi-platform release workflow.

### Fixed
- External custom UI themes now automatically fall back to the built-in `/sdk/portdeck-sdk.js` when not overridden by the theme, and directory paths (`/assets`, `/sdk`, etc.) return `404` instead of exposing directory listings.
- Deduplicated unpersisted discovered services targeted multiple times inside a single `batch-organize` or `deck/layout` call.
- Hardened static asset serving (`/covers/`, `/icons/`) with `X-Content-Type-Options: nosniff` and sandboxed CSP, enforced loopback guards for local file cover imports over `/mcp` and REST, and allowlisted `os`/`arch` in cluster binary downloads.
- Interpolated the active Hub port dynamically in Windows Firewall UI messages instead of hardcoding `19800`.

### Removed
- Removed the unfinished built-in AI assistant drawer and provider endpoints, as well as the legacy process supervisor package.
