package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsInstallPaths(t *testing.T) {
	old := driver
	defer func() { driver = old }()
	bin := t.TempDir()
	t.Chdir(bin)
	cache := t.TempDir()
	t.Setenv("LocalAppData", cache)
	exe := filepath.Join(bin, "TrofeoStudio.exe")
	if err := windowsPrepare(exe); err != nil || filepath.IsAbs(driver) {
		t.Fatal("portable", err)
	}
	if err := os.WriteFile(filepath.Join(bin, "studio-installed.flag"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := windowsPrepare(exe); err != nil {
		t.Fatal(err)
	}
	args, e := rendererArgs()
	if e != nil || len(args) != 2 || args[0] != "--config" || args[1] != filepath.Join(cache, "TrofeoStudio", "Data", "trofeo.conf") || driver != filepath.Join(bin, "trofeo_lcd.exe") {
		t.Fatal(driver, args, e)
	}
}
