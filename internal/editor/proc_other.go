//go:build !windows

package editor

import "os/exec"

func hideWindow(_ *exec.Cmd) {}
