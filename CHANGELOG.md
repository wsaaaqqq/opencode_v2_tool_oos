## v1.2.0 — Cleanup and archive views

- `oos -c` finds disposable sessions (empty, or one short exchange older than a week). `Ctrl+D` twice moves them to OpenCode's archive instead of deleting them.
- `oos -cc` lists archived sessions. `Enter` restores them and `Ctrl+D` twice permanently deletes them.
- Both views reuse the search UI with keyword filtering, Shift+↑/↓ multi-selection and no initial selection. With nothing selected, `Ctrl+D` covers all query results after showing their count.
- Acting on all results is blocked until loading finishes, and `Esc` cancels a pending confirmation.
- `oos s [N]` opens the N most recently used project directories (default 6) in separate terminals, like the `wall` command. Each tab is titled with the project name.
- ↑/↓ past the first or last row clears the selection; moving again wraps to the other end.
- Batch open/archive/delete resolve the OpenCode service once and update the result list once at the end, instead of after every session.
- Reuse the Windows Terminal edition that hosts the console even when it was not started by `wt.exe` (for example, CMD opened with Windows Terminal as the default terminal application). Stable, Preview and Canary are distinguished.
- Write terminal-launch diagnostics to `oos-debug.log` in the platform temp directory when opening sessions.

## v1.1.2 — Terminal resume and session titles

- Reuse the current Windows Terminal edition, including Preview, when opening a session. If a launcher cannot be identified, a single session opens in the current terminal and returns to search on exit.
- Preserve terminal input when resuming WSL sessions so mouse control sequences are not printed as text.
- Display the session title immediately to the right of the project path. Result columns adapt to the terminal width.

## v1.1.1 — Native Windows, macOS and Linux

- Added native Windows, macOS and Linux builds for amd64 and arm64. Windows packages also include the Linux executable for WSL.
- Windows prefers WSL on first launch and remembers the selected environment. `oos -d` lists OpenCode v2 installations; `oos -d <number>` switches using the latest list.
- Windows discovery includes the CLI bundled with OpenCode Desktop, even when it is not on PATH.
- Added platform-specific terminal and clipboard support. On Linux without a desktop launcher, a single session can open in the current terminal and return to search on exit.
- Detect the session database through OpenCode v2 and keep searches and actions in the selected environment.
- Batch confirmation tests now run without assuming that a desktop terminal is available.

See the [installation guide](https://github.com/wsaaaqqq/opencode_v2_tool_oos#install) and use `checksums.txt` to verify downloads.

## v1.0.0 — Initial release

OpenCode v2 Session Finder for Windows + WSL, based on the original [oos](https://github.com/wsaaaqqq/oos) workflow.

### Features

- Search across all projects: session metadata, user prompts and assistant responses.
- Live AND/exclusion keyword filtering, Chinese text and Windows/WSL project paths.
- Recent sessions first; remaining sessions and full history load in the background.
- Shift+Up/Down range selection with batch open, confirmed delete and deduplicated path copying.
- User-question picker with Fork/Copy actions; 2-second live monitor.
- New Windows Terminal tabs; session changes use OpenCode v2 APIs, not direct database writes.

### Downloads

- `oos_linux_amd64`: Linux amd64 binary to install **inside WSL**.
- `oos.cmd`: Windows CMD launcher (defaults to `/root/.local/bin/oos`; adapt the path/distribution/user if needed).
- `checksums.txt`: SHA-256 checksums for the downloadable files.

This is version **1.0.0 of the new tool**; it targets **OpenCode v2**, not OpenCode v1. Tested with OpenCode v2.2.7 on Debian WSL. See the [README](https://github.com/wsaaaqqq/opencode_v2_tool_oos#install) for setup and shortcut details.
