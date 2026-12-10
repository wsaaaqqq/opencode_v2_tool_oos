package main

import (
	"context"
	"os/exec"
)

func terminalPowerShell(ctx context.Context, script string) *exec.Cmd {
	return exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedPowerShell(script))
}

func newTerminalAvailable() bool { return currentWT() != "" }

func launchTerminal(cmd *exec.Cmd) error {
	args := []string{"--startingDirectory", existingDirectory(cmd.Dir)}
	return startWT(append(args, cmd.Args...), cmd.Env)
}
