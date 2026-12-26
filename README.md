<div align="center">

# ✦ torem

**Your terminal personal assistant — built for humans to love and AI to read & write effortlessly.**

[![Website](https://img.shields.io/badge/Website-torem.dipakkurkute.dev-89B4FA?style=flat-square)](https://torem.dipakkurkute.dev/)
[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Charmbracelet](https://img.shields.io/badge/Built%20with-Charmbracelet-ff75b5?style=flat-square)](https://charm.sh/)
[![MCP Ready](https://img.shields.io/badge/MCP-Ready-94E2D5?style=flat-square)](https://modelcontextprotocol.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-B4BEFE?style=flat-square)](LICENSE)

*Notes • Todos • Alarms • Reminders • Terminal Startup Banner • Built-in MCP Server*

**[torem.dipakkurkute.dev](https://torem.dipakkurkute.dev/)**

</div>

---

## Why **torem**?

Most productivity apps trap your life inside opaque databases that your AI assistant can't easily read—or give you raw files with no joy to use.

**torem** bridges both worlds:
- **For Humans**: A fast, responsive, keyboard-first **Bubble Tea TUI** with Glamour-rendered Markdown, 6 light/dark themes, transparent terminal support, desktop notifications, and a sleek terminal startup banner (`torem banner`).
- **For AI Agents**: Every note, todo, alarm, and reminder is a plain **Markdown + YAML frontmatter** file—plus a structured `--json` CLI and a **built-in stdio MCP server** (`torem mcp`) exposing 20 tools out of the box.

---

## Demo & Screenshots

![Torem Demo](docs/demo.gif)

### Today Dashboard
![Today Dashboard](docs/screenshots/dashboard.jpg)

### Terminal Startup Banner (`torem banner`)
![Terminal Startup Banner](docs/screenshots/banner.jpg)

| Todos | Markdown Notes (Glamour) |
| :---: | :---: |
| ![Todos](docs/screenshots/todos.jpg) | ![Notes](docs/screenshots/notes.jpg) |

| Recurring Alarms | One-Off Reminders |
| :---: | :---: |
| ![Alarms](docs/screenshots/alarms.jpg) | ![Reminders](docs/screenshots/reminders.jpg) |

---

## Features

- **Today Dashboard (`1`)**: Live clock, 4 summary cards, focus todos (overdue & due today), upcoming alarms & reminders with countdowns, and pinned/recent notes.
- **Todos (`2`)**: Filter (`All`, `Active`, `Done`, `High+`), live search (`/`), priority badges (`URGENT`, `HIGH`, `MED`, `LOW`), due dates, and double-press delete protection.
- **Markdown Notes (`3`)**: Master-detail split view with **Charm Glamour** rendering, scrollable reader (`Enter`/`l`), pin/unpin (`p`), in-TUI editor (`e`), and `$EDITOR` support (`E`).
- **Recurring Alarms (`4`)**: 24h `HH:MM` schedules (`daily`, `weekdays`, custom days, `once`) with live countdowns and sound + critical desktop notifications (`notify-send`).
- **One-Off Reminders (`5`)**: Natural time input (`"in 30m"`, `"14:30"`, `"2026-12-28 14:30"`) with overdue indicators and notifications.
- **Background Daemon (`torem daemon`)**: Fires alarms and reminders even when the TUI is closed.
- **Terminal Startup Banner (`torem banner`)**: Prints a crisp, responsive dashboard card every time you open a terminal.
- **6 Themes + Transparent/Solid Modes**: Press `t` to cycle themes (`mocha`, `latte`, `tokyo-night`, `nord`, `gruvbox`, `mono`) and `T` to toggle transparent ↔ solid background.
- **Live AI Sync**: TUI auto-reloads every 3 seconds (or on `r`) when your AI edits files or calls MCP/CLI tools.

---

## Installation

### Build from Source (Go 1.24+)

```bash
git clone https://github.com/dipak-01/torem.git
cd torem
go build -o torem .

# Optional: add to PATH
mkdir -p ~/.local/bin
ln -sf "$(pwd)/torem" ~/.local/bin/torem
```

### Launch the TUI

```bash
torem
```

---

## Terminal Startup Dashboard (`torem banner`)

Show your daily dashboard every time you open a new terminal:

**Fish (`~/.config/fish/config.fish`)**
```fish
if status is-interactive
    pgrep -f "torem daemon" >/dev/null; or torem daemon >/dev/null 2>&1 &
    torem banner
end
```

**Bash / Zsh (`~/.bashrc` or `~/.zshrc`)**
```bash
pgrep -f "torem daemon" >/dev/null || torem daemon >/dev/null 2>&1 &
torem banner
```

---

## AI & MCP Integration

Your AI can interact with **torem** in **three ways**:

### 1. Built-in MCP Server (`torem mcp`)
Add to your MCP client config (Antigravity `~/.gemini/config/mcp_config.json`, Claude Desktop, Cursor, etc.):

```json
{
  "mcpServers": {
    "torem": {
      "command": "torem",
      "args": ["mcp"]
    }
  }
}
```

Exposed MCP tools (**20 total**):
- **Context & Search**: `get_daily_context`, `search_items`
- **Todos**: `list_todos`, `create_todo`, `update_todo`, `complete_todo`, `delete_todo`
- **Notes**: `list_notes`, `read_note`, `create_note`, `update_note`, `delete_note`
- **Alarms**: `list_alarms`, `create_alarm`, `toggle_alarm`, `delete_alarm`
- **Reminders**: `list_reminders`, `create_reminder`, `complete_reminder`, `delete_reminder`

### 2. Structured `--json` CLI
```bash
torem context --json
torem todo add "Ship v0.2" --priority high --due 2026-12-26 --json
torem reminder add "in 30m" "Stretch & hydrate" --json
torem alarm add 07:30 "Morning Standup" --days weekdays --json
torem note add "Ideas" --pinned --body "# Hello" --json
torem search "mcp" --json
```

### 3. Direct Markdown + YAML Files
All data lives in `~/.local/share/torem/` (override with `TOREM_DATA_DIR`):
```
~/.local/share/torem/
├── notes/       # *.md
├── todos/       # *.md
├── alarms/      # *.md
└── reminders/   # *.md
```

---

## Keyboard Shortcuts

| Key | Action |
| :--- | :--- |
| `1` – `5` / `Tab` / `Shift+Tab` | Switch Today / Todos / Notes / Alarms / Reminders |
| `j` / `k` or `↑` / `↓` | Move selection (or scroll note reader) |
| `Enter` / `l` | Focus Note reader (Notes) / Open Todos (Dashboard) |
| `h` / `Esc` | Return to Notes list / Dismiss alert or modal |
| `a` / `n` / `A` / `r` | New Todo (or current tab item) / Note / Alarm / Reminder |
| `Space` / `x` | Toggle Todo, Alarm, or Reminder state |
| `p` | Cycle Todo priority / Pin or unpin Note |
| `f` | Cycle Todo filter (`All` / `Active` / `Done` / `High+`) |
| `/` | Live search (Todos & Notes) |
| `e` / `E` | Edit in TUI modal / Open `.md` in `$EDITOR` |
| `d` (twice) | Safe delete with 3s confirmation |
| `t` / `T` | Cycle theme / Toggle transparent ↔ solid background |
| `s` (`Ctrl+R`) / `?` / `q` | Sync from disk / Help / Quit |

---

## Contributing

Contributions, theme presets, and bug reports are welcome! Feel free to open an issue or submit a pull request.

## License

[MIT](LICENSE)
