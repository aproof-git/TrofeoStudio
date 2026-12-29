package main

import (
	"strings"
	"syscall"
	"unsafe"
)

func running() bool {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(h, &p); e == nil; e = syscall.Process32Next(h, &p) {
		if strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), "trofeo_lcd.exe") {
			return true
		}
	}
	return false
}
func once() (func(), bool) {
	name, _ := syscall.UTF16PtrFromString("Local\\TrofeoStudioX3D")
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	return func() { syscall.CloseHandle(syscall.Handle(h)) }, h != 0 && e != syscall.ERROR_ALREADY_EXISTS
}
