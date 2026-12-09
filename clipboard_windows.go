package main

import (
	"strings"

	"github.com/atotto/clipboard"
)

func clipboardWrite(text string) error {
	return clipboard.WriteAll(strings.ReplaceAll(text, "\x00", ""))
}
