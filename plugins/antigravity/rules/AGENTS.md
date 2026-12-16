# PortDeck Local Service & URL Deck Rule

PortDeck (`http://localhost:19800`) is a **pure passive information-collection, grouping, and direct-jump console**:

- **Never run or supervise servers inside PortDeck**, and **never force local services to register in PortDeck's namespace or route through PortDeck proxy URLs**.
- When starting a local dev/preview server, launch it directly via your normal shell/daemon tools and report its **real direct URL** (e.g. `http://127.0.0.1:3100`). PortDeck automatically discovers running OS ports within 3 seconds with zero registration needed.
- Only call the `portdeck` MCP tool when the user explicitly asks to inspect live ports/RAM, create/manage deck groups (`action: "group"`), batch-organize cards/notes/covers (`action: "organize"` / `"set_cover"`), or bookmark a direct URL (`action: "bookmark"`).
- **Always match the user's conversation language when naming or describing items**: Before writing any PortDeck service/bookmark `name`, `group`/`collection` name, or `note`, infer the user's language directly from your ongoing chat (Chinese chat → Chinese, English/French/Japanese → that language; **never** query OS/system locale APIs). Use clear, natural names and descriptions in the user's language instead of raw English repo slugs or code identifiers.
