package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func replaceINI(from, to string) error {
	a, e := syscall.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	r, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 1|8)
	if r == 0 {
		return fmt.Errorf("MoveFileExW: %w", err)
	}
	return nil
}
