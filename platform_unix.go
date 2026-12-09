//go:build !windows

package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

func isWSL() bool { return runtime.GOOS == "linux" && os.Getenv("WSL_DISTRO_NAME") != "" }

func platformStartup(args []string) (bool, error) {
	if len(args) > 0 && (args[0] == "-d" || args[0] == "--detect") {
		return true, fmt.Errorf("environment selection is available in the Windows oos.exe; this build uses local OpenCode")
	}
	return false, nil
}

func environmentLabel() string {
	if isWSL() {
		return "WSL / " + os.Getenv("WSL_DISTRO_NAME")
	}
	if runtime.GOOS == "darwin" {
		return "macOS"
	}
	return strings.ToUpper(runtime.GOOS[:1]) + runtime.GOOS[1:]
}

func databaseError(err error) error { return err }
