package main

import (
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func openTaskScheduler() error {
	root, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "System32")
	cmd := exec.Command(filepath.Join(dir, "mmc.exe"), filepath.Join(dir, "taskschd.msc"))
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
