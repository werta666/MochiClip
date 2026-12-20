//go:build windows

package main

import (
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

func openPathOS(absPath string, isDir bool) error {
	clean := filepath.Clean(absPath)
	if isDir {
		verb, _ := syscall.UTF16PtrFromString("open")
		target, _ := syscall.UTF16PtrFromString(clean)
		// SW_SHOWNORMAL = 1; ShellExecuteW handles spaces, Unicode, and brings Explorer to foreground.
		r, _, err := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(target)), 0, 0, 1)
		if r > 32 {
			return nil
		}
		if fallbackErr := exec.Command("explorer.exe", clean).Start(); fallbackErr == nil {
			return nil
		}
		return err
	}
	// Pass raw CmdLine so Go does not wrap "/select,<path>" in outer quotes (Explorer breaks on that when path has spaces).
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: `explorer.exe /select,"` + clean + `"`,
	}
	if err := cmd.Start(); err != nil {
		// Fallback: open parent directory via ShellExecuteW.
		return openPathOS(filepath.Dir(clean), true)
	}
	return nil
}
