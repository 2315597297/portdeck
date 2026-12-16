# Security Policy

## Deployment & Network Model

PortDeck is designed for **local workstations and trusted home/office LANs**:

- By default, `portdeck serve` binds to `0.0.0.0:19800` so secondary machines on your LAN can pair via one-time tokens.
- If you do **not** use multi-machine LAN clustering—or whenever you are on public Wi-Fi or an untrusted network—bind strictly to loopback:

```bash
portdeck serve --host 127.0.0.1
```

## Built-in Safeguards

- **Cross-origin protection:** Mutating HTTP API requests from untrusted browser origins are rejected (`403 Forbidden`); only same-origin and loopback origins are permitted.
- **Localhost-only host actions:** Windows Firewall modification (`POST /api/v1/cluster/allow-firewall`) and local filesystem cover imports (via `POST /api/v1/covers/fetch`, `POST /api/v1/services/batch-organize`, or `POST /mcp`) are restricted to loopback requests (`127.0.0.1` / `::1`).
- **Image & asset isolation:** Local cover imports enforce an image extension allowlist and an 8 MB file size cap; uploaded data URLs require `data:image/*` MIME headers and an 8 MB cap; served `/covers/` and `/icons/` assets enforce `X-Content-Type-Options: nosniff` and `Content-Security-Policy: sandbox` so uploaded SVGs cannot execute scripts in the Hub's origin.
- **Safe binary distribution:** `GET /api/v1/cluster/binary` strictly allowlists target OS (`windows`, `darwin`, `linux`) and architecture (`amd64`, `arm64`, `386`, `arm`) identifiers to prevent path traversal.
- **One-time pairing tokens:** Cluster join codes expire after 10 minutes and are consumed on first use; paired agents authenticate via per-node random 48-hex secrets stored with `0600` permissions in `~/.portdeck/agent.json`.
- **No traffic interception:** PortDeck does not proxy or MITM local HTTP requests.

## Reporting a Vulnerability

If you discover a security vulnerability, please avoid posting exploit details in a public issue. Instead, open a private security advisory on GitHub (or contact the repository maintainers directly) with:

- A description of the issue and affected component
- Steps to reproduce
- Potential impact and any suggested remediation
