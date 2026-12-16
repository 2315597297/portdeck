# Contributing to PortDeck

Thanks for your interest in contributing to PortDeck. This guide covers local setup, code layout, and the core engineering invariants that keep PortDeck lightweight, reliable, and non-intrusive.

## Prerequisites

- **Go** (1.26+ / toolchain matching `go.mod`)
- **Node.js** 20+ and **npm** 10+ (for building the embedded React UI)
- Supported OS: Windows 10/11, macOS, or Linux (`ss` or `lsof` + `ps`)

## Local Development Workflow

### 1. Run the Go Hub Backend

```bash
go run ./cmd/portdeck serve
```

The Hub listens on `http://localhost:19800` by default and stores local state under `~/.portdeck/`.

### 2. Run the Frontend with Hot Reload

```bash
cd ui
npm install
npm run dev
```

Vite runs at `http://localhost:5179` and proxies `/api`, `/mcp`, `/covers`, `/icons`, and `/join` to `http://127.0.0.1:19800`.

### 3. Build Embedded UI + Single Binary

```bash
# Using Make (macOS / Linux / Git Bash)
make build

# Or manually on any shell
cd ui && npm run build:embed && cd ..
CGO_ENABLED=0 go build -trimpath -o portdeck ./cmd/portdeck
```

Common `Makefile` targets: `make ui`, `make build`, `make test`, `make fmt`, `make cross`, `make clean`.

> **Windows build note:** Avoid passing `-ldflags="-s -w"` when compiling unsigned Windows executables. Stripping debug symbols from unsigned Go binaries frequently triggers false positives in Windows antivirus engines.

## Running Checks Before Opening a PR

```bash
# Formatting, static checks & backend tests
gofmt -l cmd internal
go vet ./...
go test -v -count=1 ./...

# Frontend type-check & production embed build
cd ui
npx tsc --noEmit
npm run build:embed
```

Cross-platform compile check:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/portdeck
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./cmd/portdeck
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./cmd/portdeck
```

## Core Engineering Principles

1. **Strictly passive discovery & direct links:** PortDeck never proxies local HTTP traffic (`*.localhost` / `/go/` interception) and never supervises or wraps user processes. All cards link directly to the target URL (`http://<ConnectHost(bind_addr)>:<port><default_path>` or bookmarked URL).
2. **Respect explicit bind addresses:** Always resolve connection hosts through `scanner.ConnectHost(bindAddr)` rather than hardcoding `127.0.0.1`, so LAN-bound services remain reachable.
3. **Strict MCP JSON Schema compatibility:** The single-entry `portdeck` tool schema in `internal/mcp/mcp.go` must stay compact (< 2,200 bytes) and strictly valid across LLM tool validators (every `array` requires `items`, every `object` requires non-empty `properties`, and keywords such as `anyOf`/`oneOf`/`additionalProperties`/`$schema` are forbidden). `TestSingleEntryMCPSchemaCompactness` enforces this automatically.
4. **Clean Windows cluster tooling:** Cluster pairing scripts and firewall helpers must avoid `powershell -ExecutionPolicy Bypass`, `irm | iex`, or hidden PowerShell invocations. Keep using native `curl.exe`, `netsh.exe`, and standard UAC (`ShellExecuteW("runas")`).
5. **No personal paths or secrets in tests/fixtures:** Use `t.TempDir()` and synthetic data in tests.

## Submitting Changes

- Keep pull requests focused on a single bug fix, feature, or refactor.
- Add or update unit tests for behavioral changes.
- Update `README.md` and `README.zh-CN.md` if user-facing behavior, CLI flags, or MCP actions change.
