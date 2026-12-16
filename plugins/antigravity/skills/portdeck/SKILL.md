---
name: portdeck
description: Passively inspect active local/cluster ports, create or organize project groups, set card covers/notes, and bookmark direct URLs on the PortDeck console (http://localhost:19800) via the single-entry `portdeck` MCP tool. Pure information collection & direct links only — never intercepts traffic or supervises processes.
---

# PortDeck — Passive Port & URL Collection Deck

PortDeck exposes a single compact MCP tool named `portdeck` (`~450` tokens, strict JSON Schema). It is strictly a **passive discovery, grouping, and direct-jump console** — local servers run independently in normal terminals and open via their real direct URLs with zero proxy interception.

## User Language Rule (Required)

Before writing any display name (`name`), deck group/collection (`group` / `collection`), stack name, or memo/description (`note`) through `portdeck`:
- **Infer the user's language directly from the current conversation** (Chinese chat → Chinese, English → English, French → French, Japanese → Japanese, etc.). **Never** query OS/system locale APIs to detect user language.
- **Write every user-facing title, group name, and note in the user's conversation language** — do not leave raw English repo slugs or code identifiers for non-English users so they never have to manually rename cards afterward.

## Quick Action Recipes

### 1. Inspect Active Local & Cluster Ports / Groups
```json
{ "action": "status" }
```
Trigger an immediate port scan:
```json
{ "action": "scan" }
```

### 2. Create a Deck Group (and Optionally Assign Services)
```json
{
  "action": "group",
  "group": "Web Projects",
  "color": "orange",
  "items": [
    { "target": "3100" },
    { "target": "5173" }
  ]
}
```

### 3. Batch Organize Cards (Group, Rename, Note, Hide, Cover)
```json
{
  "action": "organize",
  "items": [
    { "target": "3100", "collection": "Web Projects", "name": "Admin Portal", "note": "Main internal console" },
    { "target": "11434", "collection": "Local Models", "name": "Ollama Runtime", "note": "Local inference API" }
  ]
}
```

### 4. Save a Direct Web URL or Local Port Bookmark
```json
{
  "action": "bookmark",
  "name": "Cloudflare Dashboard",
  "url": "https://dash.cloudflare.com",
  "group": "Operations",
  "note": "DNS and CDN management"
}
```

### 5. Apply a Custom Cover Image
```json
{ "action": "set_cover", "group": "Admin Portal", "cover": "/path/to/cover.png" }
```
