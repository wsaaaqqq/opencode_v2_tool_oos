# oos — OpenCode v2 Session Finder

> Find any OpenCode v2 session across all projects and resume it instantly — type keywords, Enter to continue the conversation. A Go TUI session finder for Windows, WSL, macOS and Linux.

<p align="center">
  <img src="demo.gif" alt="oos for OpenCode v2 demo: search across projects, select multiple sessions, and view user questions">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/go-%2300ADD8.svg?style=flat&logo=go&logoColor=white" alt="Go">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License"></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20WSL%20%7C%20macOS%20%7C%20Linux-lightgrey" alt="Windows, WSL, macOS and Linux">
  <a href="https://github.com/wsaaaqqq/opencode_v2_tool_oos/releases/latest"><img src="https://img.shields.io/github/v/release/wsaaaqqq/opencode_v2_tool_oos" alt="Latest release"></a>
</p>

## Why

You discussed a bug fix weeks ago, across several projects. Instead of opening each project and scrolling through its sessions, run `oos`, search once, and press Enter to resume the right conversation.

This is the **OpenCode v2** successor to [oos for OpenCode v1](https://github.com/wsaaaqqq/oos). “v2” refers to the OpenCode version it supports.

跨项目搜索 OpenCode **v2** 的用户提问和助手正文。Windows CMD 可直接运行 `oos`，优先检测 WSL，也支持 Windows 原生 OpenCode；macOS、Linux 直接使用本机 OpenCode。

## Features

- **Cross-project search**: session titles, project paths, models, agents, user prompts and assistant responses.
- **Result columns**: project path, session title, matching snippet and last update.
- **Live filtering**: space-separated AND terms, `!keyword` to exclude, keyword-centered snippets.
- **Fast staged startup**: recent 100 sessions first, remaining sessions and full history loaded in the background.
- **Batch actions**: Shift+↑/↓ range selection, batch open/delete, deduplicated project-path copying.
- **Question picker**: Alt+S lists all user questions; copy a question or fork at it.
- **Live monitor**: one session with its subagents, or all top-level sessions.
- **Read-only search**: SQLite stays in the selected environment; delete and fork use OpenCode's v2 API.
- 中文搜索、路径显示和剪贴板复制。

## Install

Install the [OpenCode v2 CLI](https://opencode.ai/docs/) first. On Windows, OpenCode Desktop v2 can also be detected through its bundled CLI. Match the package to your OS and CPU. The cross-platform packages are available starting with `v1.1.1`.

| OS | x86-64 / Intel | ARM64 / Apple silicon |
|---|---|---|
| Windows | `oos_windows_amd64.zip` | `oos_windows_arm64.zip` |
| macOS | `oos_darwin_amd64` | `oos_darwin_arm64` |
| Linux / WSL | `oos_linux_amd64` | `oos_linux_arm64` |

See [Releases](https://github.com/wsaaaqqq/opencode_v2_tool_oos/releases) for downloads and `checksums.txt`.

### Windows CMD (native or WSL)

Extract the entire Windows zip to a directory on `PATH`. Keep `oos.exe` and its Linux companion together; WSL runs that companion in the selected distribution. If an older `oos.exe` or `oos.cmd` is earlier on `PATH`, move or rename it.

```bat
oos
oos -d
oos -d 2
```

On first launch, `oos` checks the default WSL distribution first, then other installed distributions, then native Windows. It saves the first OpenCode v2 environment found and reuses it on subsequent runs. WSL detection checks each distribution's default user; the selected distribution and user are pinned.

`oos -d` (also `oos --detect`) lists detected v2 installations, marks the current environment and prints numbered switch commands. It does not change the current selection. `oos -d 2` validates and saves entry `2` from the last list. If the saved environment stops working, run `oos -d` and select an available entry; `oos` does not silently change databases. Settings live in `%APPDATA%\oos`.

### macOS, Linux and direct use inside WSL

Rename the downloaded binary to `oos`, make it executable and place it on `PATH`. For example, with the Apple silicon build:

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 oos_darwin_arm64 "$HOME/.local/bin/oos"
"$HOME/.local/bin/oos" -v
```

| Environment | Session windows and clipboard |
|---|---|
| Windows native | New tab in the detected Windows Terminal edition; Windows clipboard |
| WSL | New tab in the detected Windows Terminal edition, or a new window in a supported Linux host; Windows clipboard when interop is available |
| macOS | New Terminal.app window if running there (may prompt for automation permission); `pbcopy` |
| Linux | Reuses tmux, GNOME Terminal, Konsole, Kitty, Alacritty, WezTerm or xterm when recognized; `wl-copy`, `xclip` or `xsel` |

If the current host cannot be identified (for example, both Windows Terminal Stable and Preview are running), single-session open and monitor use the current terminal and return to search afterward. Batch open requires a launcher.

### Usage

```bat
oos
oos java spring
oos bug fix !plan
oos s
oos s 10
oos -c
oos -cc
oos --print keyword
oos -m
oos -m ses_xxxxxxxx
oos -v
```

## Keyboard Shortcuts

| Key | Action |
|---|---|
| Type keywords | Real-time filtering; space-separated AND terms, `!term` excludes |
| `↑` / `↓` | Move the focused row |
| `Shift+↑` / `Shift+↓` | 连续多选；以当前行为起点扩选，反向移动缩小选区 |
| `Enter` | Open selected sessions in new tabs; more than 5 tabs requires a second Enter |
| `Alt+S` | List user questions in the focused session |
| `Ctrl+W` | Remove the last search term |
| `Alt+Q` | Copy project paths; deduplicated, one per line when multiple sessions are selected |
| `Alt+M` | Monitor the focused session; no focused session means global monitor |
| `Ctrl+D` | Delete selected sessions, including child sessions; press twice to confirm |
| `Esc` / `Ctrl+C` | Quit |

Selected rows show `[✓]` and the footer shows the selection count. Ordinary navigation returns to single selection; changing the search query clears the selection. At the first or last row, one more ↑/↓ clears the selection; moving again wraps to the other end. There are no additional select-all or non-contiguous selection bindings. `Esc` still quits immediately.

Batch open/delete runs sequentially with progress and success/failure counts. Failed items remain selected for retry. Other keys cancel a pending confirmation. Question picking, forking and monitoring stay focused on a single session.

## Cleanup and Archive Views

`oos -c` lists disposable sessions: empty ones, or a session with at most one question that lasted under five minutes. Candidates must be older than a week, idle, without children, forks or inbox items. `oos -cc` lists every archived session instead.

| Key | `oos -c` | `oos -cc` |
|---|---|---|
| `Ctrl+D` (twice) | Move to the archive | Permanently delete |
| `Enter` | Open the session | Restore the session |
| `Shift+↑/↓`, typing, `Alt+S` | Same as the search view | Same as the search view |

Both views start with nothing selected. With no selection, `Ctrl+D` covers every query result and the confirmation shows the exact count; acting on all results is blocked until loading finishes. `Esc` cancels a pending confirmation and otherwise quits. Archived sessions stay in OpenCode's own archive until you permanently delete them, so `oos -cc` also includes sessions archived outside oos.

## Spawn Recent Projects

`oos s` opens your 6 most recently used project directories, each in its own terminal running a fresh OpenCode session. `oos s 10` opens 10 (maximum 20). It mirrors the `wall` command: projects are ordered by their newest session, archived projects and missing directories are skipped, and each tab is titled with the project name. Projects are read from the same environment selected for `oos`.

## Search Scope

Keywords match session metadata (including session ID, title, slug, WSL/Windows directory path, model and agent) and the full user/assistant text history. Archived sessions and subagent sessions are hidden from the search results by default. Reasoning, tool output, system instructions and synthetic reminders are not indexed.

The search status changes from `last 100 session loaded` to `all session loaded` when loading finishes. Typing works throughout; additional matches may arrive in the background.

## User Question Picker

Select a session and press `Alt+S`. Filter its complete user-question list, then press Enter for Fork/Copy actions.

- **Fork** includes the selected question and opens the new session in a new tab. The question text is copied to the clipboard; it is **not auto-submitted** or inserted into the new TUI input.
- **Copy** copies the question text.
- `Ctrl+D` inside this picker immediately deletes **that single session**, as in the original tool. `Esc` goes back.

## Monitor

```bat
oos -m ses_xxxxxxxx
oos -m
```

Refreshes every 2 seconds. Single-session mode includes its subagent sessions; global mode shows recent messages across top-level sessions. Use ↑/↓ or PgUp/PgDn to scroll; `q`, Esc or Ctrl+C quits.

## How It Works

Locates the database with `opencode debug paths db`, using the v2 `session_v2` and `session_message` tables. `--db <path>` can specify another database; for WSL mode use a WSL path. All searching happens in memory after loading.

| Stage | Data |
|---|---|
| Startup | Most recent 100 top-level, non-archived sessions + first user prompt |
| Background sessions | Remaining matching sessions |
| History index | User prompts and assistant text responses |
| Per-keystroke filtering | In-memory keyword matching |

The database schema is version-dependent. Unsupported future schemas may require an update. Search never writes to the OpenCode database; destructive operations are routed through OpenCode.

## Build & Test

Requires **Go 1.25+**. On Linux or macOS:

```bash
go test ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -o oos .
mkdir -p "$HOME/.local/bin"
install -m 755 oos "$HOME/.local/bin/oos"
```

Selection/batch tests use synthetic data and stub workers. Optional database integration tests are read-only:

```bash
OOS_TEST_DB="$HOME/.local/share/opencode/opencode.db" go test ./...
```

On Windows, build `oos.exe` with `go build -trimpath -o oos.exe .`. To use WSL mode from a source build, also put the matching `GOOS=linux` build (`oos_linux_amd64` or `oos_linux_arm64`) next to the `.exe`.

Automatic upgrading is not implemented yet; download a newer release or rebuild to update.

## Tech Stack

| Component | Purpose |
|---|---|
| Go 1.25+ | Language |
| Bubble Tea / Bubbles / Lip Gloss | Terminal interface |
| modernc.org/sqlite | Pure-Go SQLite, no CGO |
| OpenCode v2 API | Session deletion and forking |

## Related

- [oos for OpenCode v1](https://github.com/wsaaaqqq/oos) — original project; this successor retains its MIT license and search workflow.
- [OpenCode](https://opencode.ai)
- [Releases](https://github.com/wsaaaqqq/opencode_v2_tool_oos/releases)

## License

[MIT](LICENSE) © 2026 wsaaaqqq
