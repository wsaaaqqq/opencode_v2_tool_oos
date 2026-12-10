package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWSLTerminalScriptPreservesInputAndProjectDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "oos '测试'")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	target := exec.Command("sh", "-c", `IFS= read -r input && printf '%s\n' "$PWD" "$input"`)
	target.Dir = dir
	script := filepath.Join(t.TempDir(), "resume.sh")
	if err := os.WriteFile(script, []byte(wslTerminalScript(target)), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Env = append(os.Environ(), "SHELL=/bin/true")
	const input = "open next session"
	cmd.Stdin = strings.NewReader(input + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != dir+"\n"+input+"\n" {
		t.Fatalf("resumed command did not inherit directory and stdin: %q, %v", out, err)
	}
	if _, err := os.Stat(script); !os.IsNotExist(err) {
		t.Fatalf("launch file was not removed: %v", err)
	}
}
