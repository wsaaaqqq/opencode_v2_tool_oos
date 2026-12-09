package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWindowsOpenCodeCandidatesFindDesktopWithoutPATH(t *testing.T) {
	localAppData := t.TempDir()
	t.Setenv("LOCALAPPDATA", localAppData)
	t.Setenv("PATH", t.TempDir())
	desktop := filepath.Join(localAppData, "Programs", "ai.opencode.desktop")
	cli := filepath.Join(desktop, "resources", "opencode-cli.exe")
	if err := os.MkdirAll(filepath.Dir(cli), 0700); err != nil {
		t.Fatal(err)
	}
	gui := filepath.Join(desktop, "OpenCode.exe")
	for _, path := range []string{cli, gui} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	candidates := windowsOpenCodeCandidates()
	if !slices.Contains(candidates, cli) || slices.Contains(candidates, gui) {
		t.Fatalf("expected only the bundled Desktop CLI, got %v", candidates)
	}
}
