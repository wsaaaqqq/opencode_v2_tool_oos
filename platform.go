package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const nativeMonitorEnv = "OOS_INTERNAL_NATIVE_MONITOR"

var (
	openCodeV2Version = regexp.MustCompile(`(?m)^\s*(?:opencode\s+)?v?(2\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.+-]+)?)\s*$`)
	selectedOpenCode  string // Set in a Windows process before the TUI starts.
)

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func opencodeBinary() (string, error) {
	if selectedOpenCode != "" {
		return selectedOpenCode, nil
	}
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".opencode", "bin", "opencode")
	if fileExists(path) {
		return path, nil
	}
	return exec.LookPath("opencode")
}

func openCodePath(kind string) string {
	bin, err := opencodeBinary()
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "debug", "paths", kind)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	path := strings.TrimSpace(string(out))
	if path == ":memory:" || (filepath.IsAbs(path) && !strings.ContainsAny(path, "\r\n\x00")) {
		return path
	}
	return ""
}

func sessionCommand(s Session) (*exec.Cmd, error) {
	bin, err := opencodeBinary()
	if err != nil {
		return nil, fmt.Errorf("locate OpenCode: %w", err)
	}
	cmd := exec.Command(bin, "-s", s.ID)
	cmd.Dir = existingDirectory(s.Directory)
	return cmd, nil
}

func monitorCommand(dbFile, sessionID string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := []string{"--db", dbFile, "-m"}
	if sessionID != "" {
		args = append(args, sessionID)
	}
	cmd := exec.Command(self, args...)
	if runtime.GOOS == "windows" {
		cmd.Env = append(os.Environ(), nativeMonitorEnv+"="+selectedOpenCode)
	}
	return cmd, nil
}

func displayProjectPath(path string) string {
	if isWSL() {
		return toWindowsPath(path)
	}
	return path
}

func existingDirectory(path string) string {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path
	}
	home, _ := os.UserHomeDir()
	return home
}

func startDetached(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func copyWithCommand(text, bin string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = strings.NewReader(text)
	// X11 clipboard owners can fork and retain inherited output pipes.
	return cmd.Run()
}

// debugLog appends one line to oos-debug.log in the platform temp directory
// (/tmp on Linux/WSL, %TEMP% on Windows). It is used only on the terminal
// launch path so ordinary search runs never write anything.
func debugLog(format string, args ...interface{}) {
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "oos-debug.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

func envValue(env []string, name string) string {
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

// windowsTerminalFamily derives the app execution alias directory name from a
// Windows Terminal package path:
// ...\Microsoft.WindowsTerminalPreview_1.26_x64__8wekyb3d8bbwe\WindowsTerminal.exe
// becomes Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe.
func windowsTerminalFamily(exePath string) string {
	// Windows paths use backslashes; normalize so this stays testable on any OS.
	base := path.Base(path.Dir(strings.ReplaceAll(exePath, `\`, "/")))
	parts := strings.Split(base, "_")
	if len(parts) < 2 || !strings.HasPrefix(parts[0], "Microsoft.WindowsTerminal") {
		return ""
	}
	return parts[0] + "_" + parts[len(parts)-1]
}

// mergeWSLEnv appends names to WSLENV (keeping existing entries and flags) so
// that variables set by the Windows launcher reach the WSL process.
func mergeWSLEnv(env []string, names ...string) []string {
	current := ""
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.EqualFold(key, "WSLENV") {
			current = value
			continue
		}
		out = append(out, entry)
	}
	present := make(map[string]bool)
	for _, part := range strings.Split(current, ":") {
		name, _, _ := strings.Cut(part, "/")
		present[strings.ToLower(name)] = true
	}
	for _, name := range names {
		if present[strings.ToLower(name)] {
			continue
		}
		if current != "" {
			current += ":"
		}
		current += name
		present[strings.ToLower(name)] = true
	}
	return append(out, "WSLENV="+current)
}
