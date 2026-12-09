package main

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func newTerminalAvailable() bool { return true }

func launchTerminal(cmd *exec.Cmd) error {
	// Give the interactive CLI a separate console without passing session
	// paths, arguments or queries through cmd.exe's shell parser.
	var env []uint16
	var envPtr *uint16
	if self, err := os.Executable(); err == nil && cmd.Path == self {
		if bin, err := opencodeBinary(); err == nil {
			values := os.Environ()
			values = slices.DeleteFunc(values, func(v string) bool {
				name, _, _ := strings.Cut(v, "=")
				return strings.EqualFold(name, nativeMonitorEnv)
			})
			values = append(values, nativeMonitorEnv+"="+bin)
			slices.SortFunc(values, func(a, b string) int {
				return strings.Compare(strings.ToUpper(a), strings.ToUpper(b))
			})
			env = utf16.Encode([]rune(strings.Join(values, "\x00") + "\x00\x00"))
			envPtr = &env[0]
		}
	}

	app, err := windows.UTF16PtrFromString(cmd.Path)
	if err != nil {
		return err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(cmd.Args))
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(existingDirectory(cmd.Dir))
	if err != nil {
		return err
	}
	// With no explicit std handles, the new console supplies its own TTY.
	si := windows.StartupInfo{}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	if err := windows.CreateProcess(app, line, nil, nil, false,
		windows.CREATE_NEW_CONSOLE|windows.CREATE_UNICODE_ENVIRONMENT,
		envPtr, dir, &si, &pi); err != nil {
		return err
	}
	_ = windows.CloseHandle(pi.Thread)
	return windows.CloseHandle(pi.Process)
}
