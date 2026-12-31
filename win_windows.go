package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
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
	args := ""
	for _, arg := range os.Args[1:] {
		if arg == "--silent" || arg == "--browser" || arg == "--app-window" {
			args += arg + " "
		}
	}
	result, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(ptr("runas"))), uintptr(unsafe.Pointer(ptr(exe))), uintptr(unsafe.Pointer(ptr(args))), 0, 1)
	if result <= 32 {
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
func init() {
	startPlatform = func(string) error {
		if displayActive() || db.Active == nil || !current() {
			startup("driver: no active profile")
			return nil
		}
		if err := startDriver(); err != nil {
			issue = err.Error()
		}
		return nil
	}
}
func startDriver() error {
	ids, err := rendererIDs()
	if err != nil {
		startup("driver: process check failed")
		return err
	}
	if len(ids) > 0 {
		startup("driver: already running")
		return nil
	}
	if err := verifyDriver(); err != nil {
		startup("driver: verification failed")
		return err
	}
	path, err := filepath.Abs(driver)
	if err != nil {
		return err
	}
	// Keep a hidden console for targeted CTRL_BREAK. --hide-console detaches it.
	args, err := rendererArgs()
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args...)
	if len(args) > 0 {
		cmd.Dir = filepath.Dir(args[1])
		cmd.Env = append(os.Environ(), "TROFEO_LAYOUTS_DIR="+filepath.Join(cmd.Dir, "layouts"))
	} else {
		cmd.Dir = filepath.Dir(path)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	if e := cmd.Start(); e != nil {
		startup("driver: launch failed")
		return fmt.Errorf("Profil installiert, Treiberstart fehlgeschlagen · %w", e)
	}
	startup(fmt.Sprintf("driver: started pid=%d", cmd.Process.Pid))
	exited := make(chan int, 1)
	go func() {
		_ = cmd.Wait()
		code := cmd.ProcessState.ExitCode()
		startup(fmt.Sprintf("driver: exited code=%d", code))
		exited <- code
	}()
	select {
	case code := <-exited:
		return fmt.Errorf("LCD-Treiber sofort beendet / LCD renderer exited immediately (code %d)", code)
	case <-time.After(900 * time.Millisecond):
		return nil
	}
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

// Query fixed task names via the scheduler API, independent of OS display language.
// No user-supplied values are evaluated as PowerShell code.
func systemProbe(script string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; "+script)
	exe, e := os.Executable()
	if e != nil {
		return "unknown"
	}
	cmd.Env = append(os.Environ(), "TROFEO_EXPECTED_EXE="+exe)
	hide(cmd)
	out, e := cmd.Output()
	if e != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}
func startupState() string {
	return systemProbe(`
 $s=New-Object -ComObject 'Schedule.Service'
 $s.Connect()
 $t=@($s.GetFolder('\').GetTasks(1) | Where-Object { $_.Name -in @('TrofeoStudio','TrofeoStudioX3D') })
 if($t.Count -eq 0){'off';exit}
 if($t.Count -ne 1){'multiple';exit}
 $d=$t[0].Definition
 $a=$d.Actions.Item(1)
 $triggers=@($d.Triggers | Where-Object { $_.Type -eq 9 -and $_.Enabled })
 if($t[0].Enabled -and $triggers.Count -gt 0 -and $d.Actions.Count -eq 1 -and $a.Path.Trim('"') -eq $env:TROFEO_EXPECTED_EXE -and $a.Arguments.Trim() -eq '--silent'){'on'}else{'mismatch'}
 `)
}
func displayState() string {
	return systemProbe(`
 $usb=@(Get-CimInstance Win32_PnPEntity -Filter "DeviceID LIKE 'USB%VID_0416%'" | Where-Object { $_.DeviceID -match 'VID_0416&PID_(5408|5409|5302)' -and $_.Present })
 if($usb.Count -eq 0){'missing'}elseif($usb[0].ConfigManagerErrorCode -eq 0){'connected'}else{'permission'}
 `)
}
