package main

import (
	"context"
	"os"
	"os/exec"
)

func terminalPowerShell(ctx context.Context, script string) *exec.Cmd {
	return exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedPowerShell(script))
}

func newTerminalAvailable() bool { return currentWT() != "" }

func localAppDataPath() string { return os.Getenv("LOCALAPPDATA") }

func launchTerminal(cmd *exec.Cmd, title string) error {
	args := []string{"--startingDirectory", existingDirectory(cmd.Dir)}
	return startWT(append(args, cmd.Args...), cmd.Env, title)
}
