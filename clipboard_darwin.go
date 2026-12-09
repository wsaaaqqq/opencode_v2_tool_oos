package main

func clipboardWrite(text string) error { return copyWithCommand(text, "/usr/bin/pbcopy") }
