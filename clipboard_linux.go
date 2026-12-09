package main

import (
	"fmt"
	"os"
	"os/exec"
)

func clipboardWrite(text string) error {
	if isWSL() {
		if clip := windowsExe("clip.exe"); clip != "" {
			return writeWindowsClipboard(clip, text)
		}
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if bin, err := exec.LookPath("wl-copy"); err == nil {
			return copyWithCommand(text, bin)
		}
	}
	if os.Getenv("DISPLAY") != "" {
		if bin, err := exec.LookPath("xclip"); err == nil {
			return copyWithCommand(text, bin, "-selection", "clipboard")
		}
		if bin, err := exec.LookPath("xsel"); err == nil {
			return copyWithCommand(text, bin, "--clipboard", "--input")
		}
	}
	return fmt.Errorf("clipboard unavailable (requires clip.exe, wl-copy, xclip or xsel)")
}
