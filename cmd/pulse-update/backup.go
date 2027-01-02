package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

type snapshot struct {
	Original string
	Files    map[string]string
}

func digest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), e
}

func inventory(root string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("Link or special file / Link oder Spezialdatei: %s", p)
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		files[rel], e = digest(p)
		return e
	})
	return files, err
}

func matches(root string, want map[string]string) error {
	got, e := inventory(root)
	if e != nil {
		return e
	}
	if !maps.Equal(got, want) {
		return fmt.Errorf("Changed files / Geänderte Dateien: %s", root)
	}
	return nil
}

func backup(root string) (string, snapshot, error) {
	var s snapshot
	if !filepath.IsAbs(root) || filepath.Dir(root) == root {
		return "", s, fmt.Errorf("Invalid data path / Ungültiger Datenpfad")
	}
	info, e := os.Lstat(root)
	if e != nil {
		return "", s, e
	}
	if !info.IsDir() {
		return "", s, fmt.Errorf("Expected directory / Ordner erwartet")
	}
	s.Original = root
	s.Files, e = inventory(root)
	if e != nil {
		return "", s, e
	}
	if len(s.Files) == 0 {
		return "", s, fmt.Errorf("Empty directory / Leerer Ordner")
	}
	dir, e := os.MkdirTemp(filepath.Dir(root), ".pulse-backup-")
	if e != nil {
		return "", s, e
	}
	data := filepath.Join(dir, "data")
	if e = os.CopyFS(data, os.DirFS(root)); e == nil {
		e = matches(data, s.Files)
	}
	if e == nil {
		e = matches(root, s.Files)
	}
	if e == nil {
		var b []byte
		b, e = json.Marshal(s)
		if e == nil {
			e = os.WriteFile(filepath.Join(dir, "snapshot.json"), b, 0600)
		}
	}
	if e != nil {
		os.RemoveAll(dir)
		return "", s, e
	}
	return dir, s, nil
}

// Preserve the previous directory even after a successful switch.
func swap(original, stage string) error {
	tmp, e := os.MkdirTemp(filepath.Dir(original), ".pulse-previous-")
	if e != nil {
		return e
	}
	old := filepath.Join(tmp, "data")
	if e = os.Rename(original, old); e != nil {
		os.Remove(tmp)
		return e
	}
	if e = os.Rename(stage, original); e != nil {
		if back := os.Rename(old, original); back != nil {
			return fmt.Errorf("%w; restore manually / manuell zurückholen: %s (%v)", e, old, back)
		}
		os.Remove(tmp)
		return e
	}
	fmt.Println("Previous / Vorheriger Stand:", old)
	return nil
}

func restore(dir string) error {
	dir, e := filepath.Abs(dir)
	if e != nil {
		return e
	}
	if !strings.HasPrefix(filepath.Base(dir), ".pulse-backup-") {
		return fmt.Errorf("Invalid backup / Ungültige Sicherung")
	}
	var s snapshot
	b, e := os.ReadFile(filepath.Join(dir, "snapshot.json"))
	if e != nil {
		return e
	}
	if json.Unmarshal(b, &s) != nil || len(s.Files) == 0 || filepath.Dir(dir) != filepath.Dir(s.Original) || filepath.Clean(s.Original) != s.Original || strings.HasPrefix(filepath.Base(s.Original), ".pulse-") {
		return fmt.Errorf("Invalid snapshot / Ungültige Sicherung")
	}
	data := filepath.Join(dir, "data")
	if e = matches(data, s.Files); e != nil {
		return e
	}
	info, e := os.Lstat(s.Original)
	if e != nil {
		return e
	}
	if !info.IsDir() {
		return fmt.Errorf("Expected directory / Ordner erwartet")
	}
	fmt.Println("Restore / Wiederherstellen:", s.Original)
	if !confirm() {
		return nil
	}
	return stageRestore(dir, s)
}

func stageRestore(dir string, s snapshot) error {
	tmp, e := os.MkdirTemp(filepath.Dir(dir), ".pulse-restore-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	stage := filepath.Join(tmp, "data")
	if e = os.CopyFS(stage, os.DirFS(filepath.Join(dir, "data"))); e != nil {
		return e
	}
	if e = matches(stage, s.Files); e != nil {
		return e
	}
	if e = os.Chmod(stage, 0700); e != nil {
		return e
	}
	return swap(s.Original, stage)
}
