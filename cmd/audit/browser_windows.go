package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func openWizardDashboard(url string) error {
	address, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	shell, err := syscall.LoadDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "shell32.dll"))
	if err != nil {
		return err
	}
	defer shell.Release()
	open, err := shell.FindProc("ShellExecuteW")
	if err != nil {
		return err
	}
	const showWithoutActivation = 4
	result, _, _ := open.Call(0, 0, uintptr(unsafe.Pointer(address)), 0, 0, showWithoutActivation)
	if result <= 32 {
		return fmt.Errorf("ShellExecuteW: %d", result)
	}
	return nil
}
