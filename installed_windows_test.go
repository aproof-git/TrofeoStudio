package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsInstallPaths(t *testing.T) {
	bin := t.TempDir()
	t.Chdir(bin)
	cache := t.TempDir()
	t.Setenv("LocalAppData", cache)
	exe := filepath.Join(bin, "TrofeoStudio.exe")
	if err := windowsPrepare(exe); err != nil {
		t.Fatal("portable", err)
	}
	if err := os.WriteFile(filepath.Join(bin, "studio-installed.flag"), []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := windowsPrepare(exe); err != nil {
		t.Fatal(err)
	}
	dir, e := os.Getwd()
	if e != nil || dir != filepath.Join(cache, "TrofeoStudio", "Data") {
		t.Fatal(dir, e)
	}
}
