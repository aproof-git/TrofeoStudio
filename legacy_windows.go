package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func legacyRunning() (bool, error) {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, err
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if strings.EqualFold(syscall.UTF16ToString(entry.ExeFile[:]), "trofeo_lcd.exe") {
			return true, nil
		}
	}
	if err == syscall.ERROR_NO_MORE_FILES {
		return false, nil
	}
	return false, err
}

// 1 process, 2 enabled task, 4 file, 8 incomplete. Never launch legacy code.
func legacyStatus() int {
	flags := 0
	if on, e := legacyRunning(); e != nil {
		flags |= 8
	} else if on {
		flags |= 1
	}
	switch systemProbe(`
 $s=New-Object -ComObject 'Schedule.Service'
 $s.Connect()
 foreach($task in $s.GetFolder('\').GetTasks(1)){
   if(-not $task.Enabled){continue}
   foreach($a in $task.Definition.Actions){
     if($a.Type -eq 0 -and [IO.Path]::GetFileName($a.Path.Trim('"')) -ieq 'trofeo_lcd.exe'){'yes';exit}
   }
 }
 'no'`) {
	case "yes":
		flags |= 2
	case "no":
	default:
		flags |= 8
	}
	exe, _ := os.Executable()
	cache, _ := os.UserCacheDir()
	dirs := []string{filepath.Dir(exe), filepath.Dir(filepath.Dir(exe)), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), cache, os.Getenv("APPDATA"), filepath.Join(cache, "Programs")}
	for _, root := range dirs {
		if !filepath.IsAbs(root) {
			continue
		}
		for _, sub := range []string{"", "Trofeo Studio", "TrofeoStudio", "TrofeoStudio/Data", "TrofeoLCD", "Trofeo LCD", "trofeo-lcd-rs", "Trofeo"} {
			if st, e := os.Lstat(filepath.Join(root, sub, "trofeo_lcd.exe")); e == nil && st.Mode().IsRegular() {
				return flags | 4
			}
		}
	}
	return flags
}
