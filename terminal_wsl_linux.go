package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

func terminalPowerShell(ctx context.Context, script string) *exec.Cmd {
	bin := windowsExe("powershell.exe")
	if bin == "" {
		bin = "powershell.exe"
	}
	cmd := exec.CommandContext(ctx, bin, "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedPowerShell(script))
	cmd.Dir = "/mnt/c/Windows"
	return cmd
}

func launchWSLTerminal(command *exec.Cmd, title string) error {
	account, err := user.Current()
	if err != nil {
		return err
	}
	// Script text travels in a file and not through Windows Terminal's command
	// line or sh's stdin. OpenCode inherits the new tab's actual terminal.
	script, err := os.CreateTemp("", "oos-terminal-*.sh")
	if err != nil {
		return err
	}
	if _, err := script.WriteString(wslTerminalScript(command)); err != nil {
		_ = script.Close()
		_ = os.Remove(script.Name())
		return err
	}
	if err := script.Close(); err != nil {
		_ = os.Remove(script.Name())
		return err
	}
	args := []string{"wsl.exe", "--distribution", os.Getenv("WSL_DISTRO_NAME"),
		"--user", account.Username, "--cd", "~", "--exec", "/bin/sh", script.Name()}
	if err := startWT(args, nil, title); err != nil {
		debugLog("launchWSLTerminal: %v", err)
		_ = os.Remove(script.Name())
		return err
	}
	debugLog("launchWSLTerminal: tab requested distro=%q user=%q", os.Getenv("WSL_DISTRO_NAME"), account.Username)
	return nil
}

func wslTerminalScript(command *exec.Cmd) string {
	var script strings.Builder
	script.WriteString("rm -f -- \"$0\"\n")
	for _, key := range []string{"OPENCODE_DB", "OPENCODE_CHANNEL", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			fmt.Fprintf(&script, "export %s=%s\n", key, shellQuote(value))
		}
	}
	fmt.Fprintf(&script, "cd -- %s || exit\n", shellQuote(existingDirectory(command.Dir)))
	// WSLg's weston aborts when an X11 client owns CLIPBOARD
	// (microsoft/wslg#1519, anomalyco/opentui#2237), so keep OpenCode on
	// Wayland reads and OSC 52 writes instead of the X11 fallback.
	script.WriteString("DISPLAY= ")
	for _, arg := range command.Args {
		script.WriteString(shellQuote(arg) + " ")
	}
	script.WriteString("\nexec \"${SHELL:-/bin/sh}\" -i\n")
	return script.String()
}
