//go:build !windows

package webrender

import "os/exec"

func hideWindow(_ *exec.Cmd) {}
