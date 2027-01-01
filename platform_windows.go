package main

import (
	"syscall"
	"unsafe"
)

func once() (func(), bool) {
	name, _ := syscall.UTF16PtrFromString("Local\\TrofeoStudioX3D")
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	return func() { syscall.CloseHandle(syscall.Handle(h)) }, h != 0 && e != syscall.ERROR_ALREADY_EXISTS
}
