//go:build linux || windows

package main

import (
	"reflect"
	"testing"
)

func TestWTCommandArgsSetTabTitle(t *testing.T) {
	base := []string{"wsl.exe", "--distribution", "Debian"}
	got := wtCommandArgs(base, "my project")
	want := []string{"-w", "0", "new-tab", "--inheritEnvironment",
		"--title", "my project", "--suppressApplicationTitle",
		"wsl.exe", "--distribution", "Debian"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %q, want %q", got, want)
	}
	if got := wtCommandArgs(base, ""); !reflect.DeepEqual(got, append([]string{"-w", "0", "new-tab", "--inheritEnvironment"}, base...)) {
		t.Fatalf("empty title changed the command: %q", got)
	}
}
