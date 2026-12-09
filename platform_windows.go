package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows/registry"
)

const nativeMonitorEnv = "OOS_INTERNAL_NATIVE_MONITOR"

func isWSL() bool              { return false }
func environmentLabel() string { return "Windows" }
func databaseError(err error) error {
	return fmt.Errorf("Windows environment: %w; run oos -d to check available environments", err)
}

func platformStartup(args []string) (bool, error) {
	if bin := os.Getenv(nativeMonitorEnv); filepath.IsAbs(bin) {
		selectedOpenCode = bin
		return false, nil
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return true, err
	}
	dir := filepath.Join(config, "oos")
	active, readErr := readEnvironmentFile[environment](dir, activeEnvironmentFile)
	if len(args) > 0 && (args[0] == "-d" || args[0] == "--detect") {
		return true, manageEnvironments(dir, active, readErr, args[1:])
	}
	if errors.Is(readErr, os.ErrNotExist) {
		list := detectEnvironments()
		if len(list) == 0 {
			return true, fmt.Errorf("OpenCode v2 was not found in WSL or Windows; run oos -d after installing it")
		}
		active = list[0].environment
		if err := saveEnvironmentFile(dir, activeEnvironmentFile, active); err != nil {
			return true, err
		}
	} else if readErr != nil {
		return true, fmt.Errorf("%w; use oos -d and oos -d <number> to replace the saved selection", readErr)
	}
	if active.Distro != "" {
		if err := runInWSL(active, args); err != nil {
			return true, fmt.Errorf("%s: %w; run oos -d to check available environments", active.label(), err)
		}
		return true, nil
	}
	// Resolve only the saved platform, without enumerating or probing WSL.
	if !filepath.IsAbs(active.Binary) || !fileExists(active.Binary) {
		return true, databaseError(fmt.Errorf("saved OpenCode executable is missing: %q", active.Binary))
	}
	selectedOpenCode = active.Binary
	return false, nil
}

func manageEnvironments(dir string, active environment, readErr error, args []string) error {
	switch len(args) {
	case 0:
		list := detectEnvironments()
		if err := saveEnvironmentFile(dir, detectedListFile, list); err != nil {
			return err
		}
		if readErr == nil {
			fmt.Printf("Current: %s\n", active.label())
		}
		if len(list) == 0 {
			fmt.Println("No OpenCode v2 installations found in WSL or Windows.")
		}
		for i, entry := range list {
			mark := ""
			if readErr == nil && entry.environment == active {
				mark = " [current]"
			}
			fmt.Printf("%d. %s — OpenCode v%s%s\n   Switch: oos -d %d\n", i+1, entry.label(), entry.Version, mark, i+1)
		}
	case 1:
		selected, err := selectEnvironment(dir, args[0], func(e environment) error {
			_, err := probeEnvironment(e)
			return err
		})
		if err != nil {
			return err
		}
		fmt.Printf("Selected: %s\n", selected.label())
	default:
		return fmt.Errorf("usage: oos -d [number]")
	}
	return nil
}

func detectEnvironments() []detectedEnvironment {
	var list []detectedEnvironment
	for _, distro := range wslDistributions() {
		if found, err := probeEnvironment(environment{Distro: distro}); err == nil {
			list = append(list, found)
		}
	}
	if found, err := probeEnvironment(environment{}); err == nil {
		list = append(list, found)
	}
	return list
}

func wslDistributions() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "wsl.exe", "--list", "--quiet").Output()
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(decodeWSLOutput(raw), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	// Quiet output does not mark the default. Read its registered name, if
	// available, and promote it without parsing a localized verbose table.
	root, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Lxss`, registry.READ)
	if err == nil {
		defer root.Close()
		if id, _, err := root.GetStringValue("DefaultDistribution"); err == nil {
			if distro, err := registry.OpenKey(root, id, registry.QUERY_VALUE); err == nil {
				defer distro.Close()
				if name, _, err := distro.GetStringValue("DistributionName"); err == nil {
					if i := slices.Index(names, name); i > 0 {
						copy(names[1:i+1], names[:i])
						names[0] = name
					}
				}
			}
		}
	}
	return names
}

func decodeWSLOutput(raw []byte) string {
	if len(raw)%2 == 0 && (strings.ContainsRune(string(raw), 0) || strings.HasPrefix(string(raw), "\xff\xfe")) {
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(raw[i*2:])
		}
		return strings.TrimPrefix(string(utf16.Decode(units)), "\ufeff")
	}
	return string(raw)
}

func windowsOpenCodeCandidates() []string {
	home, _ := os.UserHomeDir()
	localAppData := os.Getenv("LOCALAPPDATA")
	paths := []string{
		filepath.Join(home, ".opencode", "bin", "opencode.exe"),
		filepath.Join(localAppData, "OpenCode", "opencode.exe"),
		filepath.Join(home, ".bun", "bin", "opencode2.exe"),
		filepath.Join(home, ".bun", "bin", "opencode.exe"),
	}
	for _, name := range []string{"opencode2.exe", "opencode.exe"} {
		if bin, err := exec.LookPath(name); err == nil {
			paths = append(paths, bin)
		}
	}
	// npm exposes a .cmd shim, but the v2 package contains a real executable.
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		paths = append(paths, filepath.Join(dir, "node_modules", "@opencode", "cli", "bin", "opencode.exe"))
	}
	// Desktop does not put its CLI on PATH. Use the bundled CLI, not the
	// graphical launcher or a version-specific update cache.
	for _, dir := range []string{filepath.Join(localAppData, "Programs"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		paths = append(paths, filepath.Join(dir, "ai.opencode.desktop", "resources", "opencode-cli.exe"))
	}
	var bins []string
	seen := make(map[string]bool)
	for _, bin := range paths {
		key := strings.ToLower(bin)
		if filepath.IsAbs(bin) && !seen[key] && fileExists(bin) {
			bins = append(bins, bin)
			seen[key] = true
		}
	}
	return bins
}

func wslArgs(e environment) []string {
	args := []string{"--distribution", e.Distro}
	if e.User != "" {
		args = append(args, "--user", e.User)
	}
	return args
}

func probeEnvironment(e environment) (detectedEnvironment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if e.Distro != "" {
		const probe = `id -un || exit
if [ -x "$HOME/.opencode/bin/opencode" ]; then
  exec "$HOME/.opencode/bin/opencode" --version
fi
exec opencode --version`
		cmd := exec.CommandContext(ctx, "wsl.exe", append(wslArgs(e), "--cd", "~", "--exec", "sh", "-c", probe)...)
		raw, err := cmd.Output()
		if err != nil {
			return detectedEnvironment{}, err
		}
		output := strings.TrimSpace(decodeWSLOutput(raw))
		user, rest, found := strings.Cut(output, "\n")
		if !found || strings.TrimSpace(user) == "" {
			return detectedEnvironment{}, fmt.Errorf("could not identify the WSL user")
		}
		e.User = strings.TrimSpace(user)
		if match := openCodeV2Version.FindStringSubmatch(rest); match != nil {
			return detectedEnvironment{environment: e, Version: match[1]}, nil
		}
		return detectedEnvironment{}, fmt.Errorf("OpenCode v2 was not found")
	}

	bins := []string{e.Binary}
	if e.Binary == "" {
		bins = windowsOpenCodeCandidates()
	}
	for _, bin := range bins {
		if !filepath.IsAbs(bin) {
			continue
		}
		raw, err := exec.CommandContext(ctx, bin, "--version").Output()
		if err == nil {
			if match := openCodeV2Version.FindStringSubmatch(decodeWSLOutput(raw)); match != nil {
				e.Binary = bin
				return detectedEnvironment{environment: e, Version: match[1]}, nil
			}
		}
	}
	return detectedEnvironment{}, fmt.Errorf("OpenCode v2 was not found")
}

func runInWSL(e environment, args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	// The Windows release zip ships the matching Linux executable next to
	// oos.exe. Run it inside the selected distro, keeping SQLite/WAL local.
	helper := filepath.Join(filepath.Dir(self), "oos_linux_"+runtime.GOARCH)
	if !fileExists(helper) {
		return fmt.Errorf("missing %s next to oos.exe; extract the complete Windows release", filepath.Base(helper))
	}
	const launch = `helper=$(wslpath -a -u "$1") || exit
shift
exec "$helper" "$@"`
	command := append(wslArgs(e), "--exec", "sh", "-c", launch, "oos", helper)
	cmd := exec.Command("wsl.exe", append(command, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
