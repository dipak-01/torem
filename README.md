# Torem

A beautiful terminal personal assistant (TUI) built with **Go + Bubble Tea**, designed from the ground up so **your AI can read and write your notes and todos effortlessly**.

## Features (v1)

- **Beautiful TUI (`torem`)**:
  - **Today Dashboard (`1`)**: Greeting, live stats cards, focus todos, pinned & recent notes, and AI integration status.
  - **Todos (`2`)**: Filterable (`All`, `Active`, `Done`, `High+`), searchable (`/`), priority badges (`LOW`, `MED`, `HIGH`, `URGENT`), due dates, in-TUI modal editor (`a` / `e`), or `$EDITOR` (`E`).
  - **Notes (`3`)**: Searchable master-detail Markdown reader, pin/unpin (`p`), in-TUI editor (`n` / `e`), or `$EDITOR` (`E`).
  - **Live Sync**: Automatically reloads every 3 seconds (or press `r`) so changes made by your AI appear right in the TUI.
- **3 Ways for Your AI to Read & Write**:
  1. **Plain Markdown + YAML Frontmatter** in `~/.local/share/torem/` (override with `TOREM_DATA_DIR`):
     - `notes/<id>_<slug>.md`
     - `todos/<id>_<slug>.md`
     - Even raw `.md` files without frontmatter are parsed gracefully!
  2. **Structured JSON CLI**:
     - `torem context --json` — compact daily snapshot for AI context
     - `torem todo list|add|done|update|delete --json`
     - `torem note list|get|add|update|delete --json`
     - `torem search <query> --json`
  3. **Built-in MCP Server (`torem mcp`)**:
     - Stdio JSON-RPC 2.0 server exposing `get_daily_context`, `search_items`, `list_todos`, `create_todo`, `update_todo`, `complete_todo`, `delete_todo`, `list_notes`, `read_note`, `create_note`, `update_note`, `delete_note`.
- **v2 Roadmap**:
  - Reminders & Alarms views + background notification daemon (`internal/notify` already wired to `notify-send` via `torem notify`).

## Build & Run

```bash
go build -o torem .
./torem
```

## Connect an MCP Client

Point your AI client's MCP configuration to:

```json
{
  "mcpServers": {
    "torem": {
      "command": "/path/to/torem",
      "args": ["mcp"]
    }
  }
}
```
