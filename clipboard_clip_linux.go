package main

import (
	"bytes"
	"encoding/binary"
	"os/exec"
	"unicode/utf16"
)

func writeWindowsClipboard(bin, text string) error {
	var buf bytes.Buffer
	// clip.exe detects UTF-16LE; a BOM would become part of the pasted text.
	for _, unit := range utf16.Encode([]rune(text)) {
		_ = binary.Write(&buf, binary.LittleEndian, unit)
	}
	cmd := exec.Command(bin)
	cmd.Dir = "/mnt/c/Windows"
	cmd.Stdin = &buf
	return cmd.Run()
}
