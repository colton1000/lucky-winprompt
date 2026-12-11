//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procGetStdHandle     = kernel32.NewProc("GetStdHandle")
	procGetConsoleMode   = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode   = kernel32.NewProc("SetConsoleMode")
	procSetConsoleTitleW = kernel32.NewProc("SetConsoleTitleW")
	procIsUserAnAdmin    = shell32.NewProc("IsUserAnAdmin")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")
)

func enableVirtualTerminal() {
	const stdOutputHandle = ^uintptr(10) // STD_OUTPUT_HANDLE (-11)
	handle, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if handle == 0 || handle == ^uintptr(0) {
		return
	}
	var mode uint32
	if ok, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return
	}
	const enableVirtualTerminalProcessing = 0x0004
	_, _, _ = procSetConsoleMode.Call(handle, uintptr(mode|enableVirtualTerminalProcessing))
}

func setConsoleTitle(title string) error {
	ptr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return err
	}
	if ok, _, callErr := procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(ptr))); ok == 0 {
		return callErr
	}
	return nil
}

func isAdministrator() bool {
	result, _, _ := procIsUserAnAdmin.Call()
	return result != 0
}

func relaunchAsAdministrator() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	app, err := syscall.UTF16PtrFromString(executable)
	if err != nil {
		return err
	}
	params, _ := syscall.UTF16PtrFromString("--admin")
	cwd, err := os.Getwd()
	if err != nil {
		cwd = filepath.Dir(executable)
	}
	dir, _ := syscall.UTF16PtrFromString(cwd)
	result, _, callErr := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(app)), uintptr(unsafe.Pointer(params)), uintptr(unsafe.Pointer(dir)), 1)
	if result <= 32 {
		if callErr != syscall.Errno(0) {
			return callErr
		}
		return fmt.Errorf("Windows ShellExecuteW error %d", result)
	}
	return nil
}
