package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func windowsExe(name string) string {
	for _, dir := range []string{"/mnt/c/Windows/System32", "/mnt/c/Windows"} {
		path := filepath.Join(dir, name)
		if fileExists(path) {
			return path
		}
	}
	if name == "powershell.exe" {
		path := "/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe"
		if fileExists(path) {
			return path
		}
	}
	path, _ := exec.LookPath(name)
	return path
}

func newTerminalAvailable() bool {
	bin, _ := linuxTerminal()
	return bin != "" || (isWSL() && currentWT() != "")
}

func linuxTerminal() (string, []string) {
	if os.Getenv("TMUX") != "" {
		if bin, err := exec.LookPath("tmux"); err == nil {
			return bin, []string{"new-window"}
		}
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", nil
	}
	for _, terminal := range []struct {
		name    string
		matches bool
		args    []string
	}{
		{"gnome-terminal", os.Getenv("GNOME_TERMINAL_SERVICE") != "", []string{"--"}},
		{"konsole", os.Getenv("KONSOLE_VERSION") != "", []string{"-e"}},
		{"kitty", os.Getenv("KITTY_WINDOW_ID") != "", nil},
		{"alacritty", os.Getenv("TERM_PROGRAM") == "Alacritty" || os.Getenv("ALACRITTY_WINDOW_ID") != "", []string{"-e"}},
		{"wezterm", os.Getenv("WEZTERM_PANE") != "", []string{"start", "--"}},
		{"xterm", os.Getenv("XTERM_VERSION") != "", []string{"-e"}},
	} {
		if !terminal.matches {
			continue
		}
		if bin, err := exec.LookPath(terminal.name); err == nil {
			return bin, terminal.args
		}
	}
	return "", nil
}

func launchTerminal(command *exec.Cmd) error {
	bin, args := linuxTerminal()
	if bin == "" {
		if isWSL() && currentWT() != "" {
			return launchWSLTerminal(command)
		}
		return fmt.Errorf("no supported terminal launcher found")
	}
	dir := existingDirectory(command.Dir)
	switch filepath.Base(bin) {
	case "tmux":
		args = append(args, "-c", dir, "--")
	case "gnome-terminal":
		args = append([]string{"--working-directory", dir}, args...)
	case "konsole":
		args = append([]string{"--workdir", dir}, args...)
	case "wezterm":
		args = []string{"start", "--cwd", dir, "--"}
	}
	cmd := exec.Command(bin, append(args, command.Args...)...)
	cmd.Dir = dir
	return startDetached(cmd)
}
