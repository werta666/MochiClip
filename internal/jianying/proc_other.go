//go:build !windows

package jianying

import "os/exec"

func hideWindow(_ *exec.Cmd) {}
