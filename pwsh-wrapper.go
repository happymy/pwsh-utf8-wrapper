package main

import (
	"os"
	"os/exec"
	"syscall"
)

func main() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	kernel32.NewProc("SetConsoleOutputCP").Call(65001)
	kernel32.NewProc("SetConsoleCP").Call(65001)

	os.Setenv("PYTHONIOENCODING", "utf-8")

	exe, _ := exec.LookPath("pwsh.exe")
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	code := 0
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			if ws, ok := exit.Sys().(syscall.WaitStatus); ok {
				code = ws.ExitStatus()
			}
		} else {
			code = 1
		}
	}
	os.Exit(code)
}
