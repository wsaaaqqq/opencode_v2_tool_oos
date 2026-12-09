package main

import (
	"os/exec"
	"strings"
)

func newTerminalAvailable() bool { return fileExists("/usr/bin/osascript") }

func launchTerminal(command *exec.Cmd) error {
	const script = `on run argv
tell application "Terminal"
    activate
    do script (item 1 of argv)
end tell
end run`
	parts := []string{"cd --", shellQuote(existingDirectory(command.Dir)), "&&"}
	for _, arg := range command.Args {
		parts = append(parts, shellQuote(arg))
	}
	cmd := exec.Command("/usr/bin/osascript", "-e", script, strings.Join(parts, " "))
	return cmd.Run()
}
