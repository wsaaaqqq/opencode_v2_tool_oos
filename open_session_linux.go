package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// localAppDataPath: WSL does not export Windows variables, so ask cmd.exe.
func localAppDataPath() string {
	if value := os.Getenv("LOCALAPPDATA"); value != "" {
		return value
	}
	cmdExe := windowsExe("cmd.exe")
	if cmdExe == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, cmdExe, "/d", "/c", "echo", "%LOCALAPPDATA%")
	cmd.Dir = "/mnt/c/Windows"
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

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
	return bin != "" || (isWSL() && (currentWT() != "" || defaultWTAlias() != ""))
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

func launchTerminal(command *exec.Cmd, title string) error {
	bin, args := linuxTerminal()
	debugLog("launchTerminal: title=%q isWSL=%v WT_SESSION=%q OOS_WT_EXE=%q currentWT=%q defaultWT=%q linuxTerminal=%q DISPLAY=%q WAYLAND_DISPLAY=%q TERM_PROGRAM=%q dir=%q",
		title, isWSL(), os.Getenv("WT_SESSION"), os.Getenv("OOS_WT_EXE"), currentWT(), defaultWTAlias(),
		bin, os.Getenv("DISPLAY"), os.Getenv("WAYLAND_DISPLAY"), os.Getenv("TERM_PROGRAM"), command.Dir)
	if bin == "" {
		if isWSL() && (currentWT() != "" || defaultWTAlias() != "") {
			return launchWSLTerminal(command, title)
		}
		return fmt.Errorf("no supported terminal launcher found (WT_SESSION=%t, OOS_WT_EXE=%t)",
			os.Getenv("WT_SESSION") != "", os.Getenv("OOS_WT_EXE") != "")
	}
	dir := existingDirectory(command.Dir)
	switch filepath.Base(bin) {
	case "tmux":
		if title != "" {
			args = append(args, "-n", title)
		}
		args = append(args, "-c", dir, "--")
	case "gnome-terminal":
		if title != "" {
			args = append([]string{"--title", title}, args...)
		}
		args = append([]string{"--working-directory", dir}, args...)
	case "konsole":
		if title != "" {
			args = append([]string{"-p", "tabtitle=" + title}, args...)
		}
		args = append([]string{"--workdir", dir}, args...)
	case "kitty", "alacritty":
		if title != "" {
			args = append([]string{"--title", title}, args...)
		}
	case "wezterm":
		args = []string{"start", "--cwd", dir, "--"}
	case "xterm":
		if title != "" {
			args = append([]string{"-T", title}, args...)
		}
	}
	cmd := exec.Command(bin, append(args, command.Args...)...)
	cmd.Dir = dir
	return startDetached(cmd)
}
