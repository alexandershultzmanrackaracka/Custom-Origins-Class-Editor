package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var oodlePath string

func kraken(p []byte, n int) ([]byte, error) {
	if oodlePath == "" {
		return nil, fmt.Errorf("Select your game's oo2core_6_win64.dll first")
	}
	path, e := filepath.Abs(oodlePath)
	if e != nil {
		return nil, e
	}
	dll, e := syscall.LoadDLL(path)
	if e != nil {
		return nil, e
	}
	defer dll.Release()
	size, e := dll.FindProc("OodleLZ_GetDecodeBufferSize")
	if e != nil {
		return nil, e
	}
	dec, e := dll.FindProc("OodleLZ_Decompress")
	if e != nil {
		return nil, e
	}
	capacity, _, _ := size.Call(uintptr(n), 1)
	if capacity < uintptr(n) || capacity > maxSize+1024*1024 {
		return nil, fmt.Errorf("invalid Oodle buffer size")
	}
	out := make([]byte, int(capacity))
	r, _, _ := dec.Call(uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), uintptr(unsafe.Pointer(&out[0])), uintptr(n), 1, 0, 0, 0, 0, 0, 0, 0, 0, 3)
	runtime.KeepAlive(p)
	runtime.KeepAlive(out)
	if r != uintptr(n) {
		return nil, fmt.Errorf("Kraken decompression returned %d, expected %d", r, n)
	}
	return out[:n], nil
}
