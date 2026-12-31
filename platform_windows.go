package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var pathQuery = kernel.NewProc("QueryFullProcessImageNameW")
var sessionQuery = kernel.NewProc("ProcessIdToSessionId")

func localRenderer(pid uint32, terminate bool) (syscall.Handle, error) {
	const queryLimited = 0x1000
	access := uint32(queryLimited | syscall.SYNCHRONIZE)
	if terminate {
		access |= syscall.PROCESS_TERMINATE
	}
	h, err := syscall.OpenProcess(access, false, pid)
	if err != nil {
		return 0, err
	}
	var ourSession, theirSession uint32
	a, _, _ := sessionQuery.Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&ourSession)))
	b, _, _ := sessionQuery.Call(uintptr(pid), uintptr(unsafe.Pointer(&theirSession)))
	path := make([]uint16, 32768)
	size := uint32(len(path))
	ok, _, _ := pathQuery.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size)))
	expected, e := filepath.Abs(driver)
	if e != nil || a == 0 || b == 0 || ourSession != theirSession || ok == 0 || !strings.EqualFold(filepath.Clean(syscall.UTF16ToString(path[:size])), expected) {
		syscall.CloseHandle(h)
		return 0, os.ErrNotExist
	}
	return h, nil
}
func rendererIDs() ([]uint32, error) {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return nil, e
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	var ids []uint32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = syscall.Process32First(h, &p); e == nil; e = syscall.Process32Next(h, &p) {
		if strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), filepath.Base(driver)) {
			handle, err := localRenderer(p.ProcessID, false)
			if err == nil {
				ids = append(ids, p.ProcessID)
				syscall.CloseHandle(handle)
			}
		}
	}
	if e != syscall.ERROR_NO_MORE_FILES {
		return nil, e
	}
	return ids, nil
}
func running() bool { ids, _ := rendererIDs(); return len(ids) > 0 }

// Calls are serialized by the Studio API mutex. Remember the creation time
// so a second confirmation cannot kill a replacement process.
var stopPID uint32
var stopTime syscall.Filetime

func stopRenderer(force bool) (bool, error) {
	ids, e := rendererIDs()
	if e != nil || len(ids) == 0 {
		return false, e
	}
	if len(ids) != 1 {
		return false, fmt.Errorf("Mehrere LCD-Prozesse dieser Installation aktiv. Bitte einzeln prüfen.")
	}
	pid := ids[0]
	h, e := localRenderer(pid, force)
	if e != nil {
		return false, e
	}
	defer syscall.CloseHandle(h)
	var created, exit, kernelTime, userTime syscall.Filetime
	if e = syscall.GetProcessTimes(h, &created, &exit, &kernelTime, &userTime); e != nil {
		return false, e
	}
	if force {
		if pid != stopPID || created != stopTime {
			return false, fmt.Errorf("Renderer changed")
		}
		stopPID = 0
		if e = syscall.TerminateProcess(h, 1); e != nil {
			return false, e
		}
	} else {
		stopPID, stopTime = pid, created
		// Never broadcast to group zero or another console.
		if ok, _, _ := kernel.NewProc("AttachConsole").Call(uintptr(pid)); ok == 0 {
			return true, nil
		}
		ok, _, _ := kernel.NewProc("GenerateConsoleCtrlEvent").Call(1, uintptr(pid))
		kernel.NewProc("FreeConsole").Call()
		if ok == 0 {
			return true, nil
		}
	}
	state, e := syscall.WaitForSingleObject(h, 5000)
	if e != nil {
		return false, e
	}
	if state == syscall.WAIT_OBJECT_0 {
		stopPID = 0
		return false, nil
	}
	if force {
		return false, fmt.Errorf("Renderer timeout")
	}
	return true, nil
}
func once() (func(), bool) {
	name, _ := syscall.UTF16PtrFromString("Local\\TrofeoStudioX3D")
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	return func() { syscall.CloseHandle(syscall.Handle(h)) }, h != 0 && e != syscall.ERROR_ALREADY_EXISTS
}
