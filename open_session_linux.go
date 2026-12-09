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
	if isWSL() {
		return windowsExe("powershell.exe") != "" || wslTerminalPath() != ""
	}
	bin, _ := linuxTerminal()
	return bin != ""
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
		name string
		args []string
	}{
		{"gnome-terminal", []string{"--"}},
		{"konsole", []string{"-e"}},
		{"kitty", nil},
		{"alacritty", []string{"-e"}},
		{"wezterm", []string{"start", "--"}},
		{"xfce4-terminal", []string{"-x"}},
		{"xterm", []string{"-e"}},
	} {
		if bin, err := exec.LookPath(terminal.name); err == nil {
			return bin, terminal.args
		}
	}
	return "", nil
}

func launchTerminal(command *exec.Cmd) error {
	if isWSL() {
		return launchWSLTerminal(command)
	}
	bin, args := linuxTerminal()
	if bin == "" {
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
