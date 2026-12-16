//go:build !linux && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd && !windows

package main

import "os"

func stdoutIsTerminal(*os.File) bool { return false }
