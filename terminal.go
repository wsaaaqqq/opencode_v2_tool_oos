package main

import (
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func openSessionBg(s Session) error {
	cmd, err := sessionCommand(s)
	if err != nil {
		return err
	}
	return launchTerminal(cmd, "")
}

type terminalDoneMsg struct{ err error }

func runInCurrentTerminal(cmd *exec.Cmd) tea.Cmd {
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return terminalDoneMsg{err} })
}
