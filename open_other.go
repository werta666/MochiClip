//go:build !windows

package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
)

func openPathOS(absPath string, isDir bool) error {
	target := absPath
	if !isDir {
		target = filepath.Dir(absPath)
	}
	if runtime.GOOS == "darwin" {
		return exec.Command("open", target).Start()
	}
	return exec.Command("xdg-open", target).Start()
}
