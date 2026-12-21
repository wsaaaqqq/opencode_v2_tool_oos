//go:build linux || windows

package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

var currentWT = sync.OnceValue(findCurrentWT)

func findCurrentWT() string {
	// Set by the Windows launcher after it verified the alias from the
	// process tree. It is a Windows path, so do not os.Stat it inside WSL.
	if path := os.Getenv("OOS_WT_EXE"); path != "" {
		debugLog("findCurrentWT: OOS_WT_EXE=%q", path)
		return path
	}
	if os.Getenv("WT_SESSION") == "" {
		debugLog("findCurrentWT: no OOS_WT_EXE and no WT_SESSION")
		return ""
	}
	// A WT session identifies the terminal family, not Stable vs Preview.
	// Walk this process's own ancestry instead of guessing from every running
	// edition: the hosting Windows Terminal.exe is the exact answer.
	const script = `
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$p = $PID
for ($i = 0; $i -lt 32; $i++) {
    $x = Get-CimInstance Win32_Process -Filter "ProcessId=$p" -ErrorAction SilentlyContinue
    if (-not $x) { break }
    if ($x.Name -eq 'WindowsTerminal.exe') {
        if ($x.ExecutablePath -match '\\(Microsoft\.WindowsTerminal(?:Preview|Canary)?)_[^\\]+\\WindowsTerminal\.exe$') {
            $alias = Join-Path $env:LOCALAPPDATA ('Microsoft\WindowsApps\' + $Matches[1] + '_8wekyb3d8bbwe\wt.exe')
            if (Test-Path -LiteralPath $alias) { $alias }
        }
        break
    }
    $p = $x.ParentProcessId
}`
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := terminalPowerShell(ctx, script).Output()
	if err != nil {
		debugLog("findCurrentWT: ancestry lookup failed: %v", err)
		return ""
	}
	resolved := strings.TrimSpace(string(out))
	debugLog("findCurrentWT: ancestry resolved %q", resolved)
	return resolved
}

func startWT(args []string, env []string, title string) error {
	wt := currentWT()
	if wt == "" {
		// The console's owning edition could not be identified (for example a
		// detached console). The generic execution alias still opens a tab.
		wt = defaultWTAlias()
	}
	if wt == "" {
		debugLog("startWT: no edition alias and no default alias")
		return fmt.Errorf("the current Windows Terminal edition could not be determined")
	}
	debugLog("startWT: wt=%q title=%q", wt, title)
	full := wtCommandArgs(args, title)
	for i, arg := range full {
		full[i] = windowsQuote(strings.ReplaceAll(arg, ";", `\;`))
	}
	// Start the edition-specific alias on Windows to avoid WSL's WindowsApps
	// alias resolution and keep cmd.exe out of the command-line parsing chain.
	script := "$ErrorActionPreference = 'Stop'; Start-Process -FilePath " +
		powerShellQuote(wt) + " -ArgumentList " + powerShellQuote(strings.Join(full, " "))
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := terminalPowerShell(ctx, script)
	cmd.Env = env
	if output, err := cmd.CombinedOutput(); err != nil {
		debugLog("startWT: Start-Process failed: %v: %s", err, strings.TrimSpace(string(output)))
		return fmt.Errorf("start Windows Terminal: %w: %s", err, strings.TrimSpace(string(output)))
	}
	debugLog("startWT: tab requested")
	return nil
}

func defaultWTAlias() string {
	localAppData := localAppDataPath()
	if localAppData == "" {
		return ""
	}
	alias := strings.TrimRight(localAppData, `\/`) + `\Microsoft\WindowsApps\wt.exe`
	check := alias
	if runtime.GOOS != "windows" {
		check = windowsToWSL(alias)
	}
	if fileExists(check) {
		return alias
	}
	return ""
}

func wtCommandArgs(args []string, title string) []string {
	full := []string{"-w", "0", "new-tab", "--inheritEnvironment"}
	if title != "" {
		full = append(full, "--title", title, "--suppressApplicationTitle")
	}
	return append(full, args...)
}

func powerShellQuote(arg string) string {
	return "'" + strings.ReplaceAll(arg, "'", "''") + "'"
}

func encodedPowerShell(script string) string {
	units := utf16.Encode([]rune(script))
	raw := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(raw[i*2:], unit)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func windowsQuote(arg string) string {
	var out strings.Builder
	out.WriteByte('"')
	backslashes := 0
	for _, char := range arg {
		if char == '\\' {
			backslashes++
			continue
		}
		if char == '"' {
			out.WriteString(strings.Repeat(`\`, backslashes+1))
		}
		out.WriteString(strings.Repeat(`\`, backslashes))
		backslashes = 0
		out.WriteRune(char)
	}
	out.WriteString(strings.Repeat(`\`, backslashes*2))
	out.WriteByte('"')
	return out.String()
}
