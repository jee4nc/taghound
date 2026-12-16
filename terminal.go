package main

func colorEnabled(terminal bool, noColor string) bool {
	return terminal && noColor == ""
}
