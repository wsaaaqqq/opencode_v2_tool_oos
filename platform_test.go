package main

import (
	"reflect"
	"testing"
)

func TestWindowsTerminalFamily(t *testing.T) {
	cases := map[string]string{
		`C:\Program Files\WindowsApps\Microsoft.WindowsTerminal_1.25.1.0_x64__8wekyb3d8bbwe\WindowsTerminal.exe`:           "Microsoft.WindowsTerminal_8wekyb3d8bbwe",
		`C:\Program Files\WindowsApps\Microsoft.WindowsTerminalPreview_1.26.3133.0_x64__8wekyb3d8bbwe\WindowsTerminal.exe`: "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe",
		`C:\tools\WindowsTerminal.exe`:                                  "",
		`C:\Program Files\WindowsApps\Other.App_1.0_x64__abc\Other.exe`: "",
	}
	for path, want := range cases {
		if got := windowsTerminalFamily(path); got != want {
			t.Errorf("windowsTerminalFamily(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestMergeWSLEnv(t *testing.T) {
	got := mergeWSLEnv([]string{"PATH=/bin", "WSLENV=PATH/l:FOO", "OOS_WT_EXE=x"}, "OOS_WT_EXE", "BAR")
	want := []string{"PATH=/bin", "OOS_WT_EXE=x", "WSLENV=PATH/l:FOO:OOS_WT_EXE:BAR"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mergeWSLEnv = %q, want %q", got, want)
	}
	if got := mergeWSLEnv(nil, "FOO"); !reflect.DeepEqual(got, []string{"WSLENV=FOO"}) {
		t.Fatalf("mergeWSLEnv(nil) = %q", got)
	}
}
