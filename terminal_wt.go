//go:build linux || windows

package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

var currentWT = sync.OnceValue(findCurrentWT)

func findCurrentWT() string {
	if os.Getenv("WT_SESSION") == "" {
		return ""
	}
	// A WT session identifies the terminal family, not Stable vs Preview.
	// If both editions are running, don't guess which one owns this console.
	const script = `
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$families = @(Get-Process WindowsTerminal -ErrorAction SilentlyContinue | ForEach-Object {
    if ($_.Path -match '\\(Microsoft\.WindowsTerminal(?:Preview|Canary)?)_[^\\]+\\WindowsTerminal\.exe$') {
        $Matches[1]
    } else {
        'unknown'
    }
} | Sort-Object -Unique)
if ($families.Count -eq 1 -and $families[0] -ne 'unknown') {
    $alias = Join-Path $env:LOCALAPPDATA ('Microsoft\WindowsApps\' + $families[0] + '_8wekyb3d8bbwe\wt.exe')
    if (Test-Path -LiteralPath $alias) { $alias }
}`
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, err := terminalPowerShell(ctx, script).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func startWT(args []string, env []string) error {
	wt := currentWT()
	if wt == "" {
		return fmt.Errorf("the current Windows Terminal edition could not be determined")
	}
	full := []string{"-w", "0", "new-tab", "--inheritEnvironment"}
	full = append(full, args...)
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
		return fmt.Errorf("start Windows Terminal: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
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
