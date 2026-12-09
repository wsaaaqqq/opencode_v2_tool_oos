package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

func wslTerminalPath() string {
	if path, err := exec.LookPath("wt.exe"); err == nil {
		return path
	}
	bin := windowsExe("cmd.exe")
	if bin == "" {
		return ""
	}
	cmd := exec.Command(bin, "/d", "/c", "echo", "%LOCALAPPDATA%")
	cmd.Dir = "/mnt/c/Windows"
	out, err := cmd.Output()
	if err == nil {
		path := filepath.Join(windowsToWSL(strings.TrimSpace(string(out))), "Microsoft", "WindowsApps", "wt.exe")
		if fileExists(path) {
			return path
		}
	}
	return ""
}

func launchWSLTerminal(command *exec.Cmd) error {
	account, err := user.Current()
	if err != nil {
		return err
	}
	// Open the same distro and user even if Windows' WSL defaults changed.
	// Encode the shell script so project paths and arguments never enter the
	// Windows Terminal or PowerShell command parsers as shell syntax.
	var script strings.Builder
	for _, key := range []string{"OPENCODE_DB", "OPENCODE_CHANNEL", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			fmt.Fprintf(&script, "export %s=%s\n", key, shellQuote(value))
		}
	}
	fmt.Fprintf(&script, "cd -- %s || exit\n", shellQuote(existingDirectory(command.Dir)))
	for _, arg := range command.Args {
		script.WriteString(shellQuote(arg) + " ")
	}
	script.WriteString("\nexec \"${SHELL:-/bin/sh}\" -i\n")
	payload := base64.StdEncoding.EncodeToString([]byte(script.String()))
	args := []string{"--distribution", os.Getenv("WSL_DISTRO_NAME"), "--user", account.Username,
		"--cd", "~", "--exec", "sh", "-c", "printf %s \"$1\" | base64 -d | sh", "oos", payload}
	if wt := wslTerminalPath(); wt != "" {
		cmd := exec.Command(wt, append([]string{"-w", "0", "new-tab", "wsl.exe"}, args...)...)
		cmd.Dir = "/mnt/c/Windows"
		return startDetached(cmd)
	}
	ps := windowsExe("powershell.exe")
	if ps == "" {
		return fmt.Errorf("Windows Terminal and PowerShell are unavailable in WSL")
	}
	// ProcessStartInfo passes each argument via a Windows command line. Quote
	// for the Windows argv parser and then for the PowerShell string literal.
	for i, arg := range args {
		args[i] = windowsQuote(arg)
	}
	launch := `Start-Process -FilePath wsl.exe -ArgumentList '` + strings.ReplaceAll(strings.Join(args, " "), "'", "''") + `'`
	units := utf16.Encode([]rune(launch))
	raw := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(raw[i*2:], unit)
	}
	cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(raw))
	cmd.Dir = "/mnt/c/Windows"
	return startDetached(cmd)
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
