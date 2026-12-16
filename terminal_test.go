package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestColorEnabled(t *testing.T) {
	for _, tc := range []struct {
		name    string
		tty     bool
		noColor string
		want    bool
	}{
		{"terminal", true, "", true},
		{"terminal with NO_COLOR", true, "1", false},
		{"pipe", false, "", false},
		{"pipe with NO_COLOR", false, "1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := colorEnabled(tc.tty, tc.noColor); got != tc.want {
				t.Errorf("colorEnabled(%t, %q) = %t, want %t", tc.tty, tc.noColor, got, tc.want)
			}
		})
	}
}

func TestTerminalRejectsNonTerminals(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if stdoutIsTerminal(w) {
		t.Error("pipe writer was detected as a terminal")
	}

	f, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if stdoutIsTerminal(f) {
		t.Error("regular file was detected as a terminal")
	}
}
