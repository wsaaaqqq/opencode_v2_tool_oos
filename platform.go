package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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
