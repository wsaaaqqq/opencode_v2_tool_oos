//go:build windows

package main

import (
	"os"
	"testing"
)

func TestWindowsTerminalAliasFromProcessTree(t *testing.T) {
	if os.Getenv("WT_SESSION") == "" {
		t.Skip("not running inside Windows Terminal")
	}
	alias := windowsTerminalAlias()
	if alias == "" || !fileExists(alias) {
		t.Fatalf("could not resolve the hosting Windows Terminal edition: %q", alias)
	}
	t.Logf("resolved %s", alias)
}
