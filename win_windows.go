package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func ptr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func shell(verb, path string) bool {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(ptr(verb))), uintptr(unsafe.Pointer(ptr(path))), 0, 0, 1)
	return r > 32
}
func alert(s string) {
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(ptr(s))), uintptr(unsafe.Pointer(ptr("Trofeo Studio"))), 48)
}
func admin(exe string) bool {
	ok, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("IsUserAnAdmin").Call()
	if ok != 0 {
		return true
	}
	if !shell("runas", exe) {
		alert("Für den Zugriff auf Trofeo bitte als Administrator starten.")
	}
	return false
}
func show(u string) {
	if !shell("open", u) {
		alert("Im Browser öffnen\n" + u)
	}
}
func hide(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func startDriver() error {
	if running() {
		return nil
	}
	path, _ := filepath.Abs(driver)
	// Keep a hidden console for targeted CTRL_BREAK. --hide-console detaches it.
	cmd := exec.Command(path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	if e := cmd.Start(); e != nil {
		return fmt.Errorf("Profil installiert, Treiberstart fehlgeschlagen · %w", e)
	}
	go cmd.Wait()
	return nil
}
func login(enable bool) error {
	exe, _ := os.Executable()
	task := "TrofeoStudio"
	legacy := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe"), "/Query", "/TN", "TrofeoStudioX3D")
	hide(legacy)
	if legacy.Run() == nil {
		task = "TrofeoStudioX3D"
	}
	args := []string{"/Delete", "/TN", task, "/F"}
	if enable {
		args = []string{"/Create", "/TN", task, "/SC", "ONLOGON", "/IT", "/RL", "HIGHEST", "/TR", `"` + exe + `" --silent`, "/F"}
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe"), args...)
	hide(cmd)
	out, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%v · %s", e, out)
	}
	return nil
}
