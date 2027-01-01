package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"studio/internal/updates"
)

// Run only when two package paths are explicitly supplied. Neither executable is launched.
func TestPulsePortablePackages(t *testing.T) {
	oldZip, nextZip := os.Getenv("PULSE_TEST_BASE_ZIP"), os.Getenv("PULSE_TEST_NEW_ZIP")
	if oldZip == "" && nextZip == "" {
		t.Skip("requires portable packages")
	}
	if !filepath.IsAbs(oldZip) || !filepath.IsAbs(nextZip) {
		t.Fatal("expected absolute package paths")
	}
	base := t.TempDir()
	if err := extract(oldZip, base, "portable"); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "TrofeoStudio")
	t.Setenv("PULSE_PORTABLE", root)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	verify := func() string {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(root, "SHA256SUMS.txt"))
		check(e)
		seen := map[string]bool{}
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			hash, rel, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
			if !ok || len(hash) != 64 || !filepath.IsLocal(rel) || seen[rel] {
				t.Fatalf("invalid manifest entry %q", line)
			}
			seen[rel] = true
			got, e := digest(filepath.Join(root, rel))
			check(e)
			if got != hash {
				t.Fatalf("package mismatch: %s", rel)
			}
		}
		for _, name := range []string{"TrofeoStudio.exe", "trofeo-display.exe", "BUILD.txt"} {
			if !seen[name] {
				t.Fatal("missing", name)
			}
		}
		build, e := os.ReadFile(filepath.Join(root, "BUILD.txt"))
		check(e)
		t.Logf("%d package files verified: %s", len(seen), strings.Split(string(build), "\n")[0])
		return string(build)
	}
	old := verify()
	if !strings.Contains(strings.SplitN(old, "\n", 2)[0], pulseBaseline(t)) {
		t.Fatal("wrong baseline")
	}
	fixtures := map[string]string{"StudioData/Probe/Profil mit Umlaut ä.json": "{\"name\":\"Pulse\"}", "BG/Probe/own.gif": "GIF89a-test", "trofeo.conf": "# Pulse test\n"}
	for rel, value := range fixtures {
		p := filepath.Join(root, rel)
		check(os.MkdirAll(filepath.Dir(p), 0700))
		f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		check(e)
		_, e = f.WriteString(value)
		check(e)
		check(f.Close())
	}
	original, e := inventory(root)
	check(e)
	hash, e := digest(nextZip)
	check(e)
	pkg := updates.Result{Path: nextZip, Digest: hash}
	input := func(answer string, action func() error) {
		t.Helper()
		r, w, e := os.Pipe()
		check(e)
		defer r.Close()
		_, e = fmt.Fprintln(w, answer)
		check(e)
		check(w.Close())
		saved := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = saved }()
		check(action())
	}
	apply := func() error { return installUpdate("portable", pkg) }
	input("n", apply)
	check(matches(root, original))
	backups := func() []string {
		files, e := os.ReadDir(base)
		check(e)
		var dirs []string
		for _, f := range files {
			if strings.HasPrefix(f.Name(), ".pulse-backup-") {
				dirs = append(dirs, filepath.Join(base, f.Name()))
			}
		}
		return dirs
	}
	if len(backups()) != 0 {
		t.Fatal("cancel created backup")
	}
	t.Log("PASS cancel before backup")
	input("j", apply)
	if verify() == old {
		t.Fatal("build did not change")
	}
	for rel, value := range fixtures {
		b, e := os.ReadFile(filepath.Join(root, rel))
		check(e)
		if string(b) != value {
			t.Fatal("lost user file", rel)
		}
	}
	if len(backups()) != 1 {
		t.Fatal("expected one backup")
	}
	dir := backups()[0]
	check(matches(filepath.Join(dir, "data"), original))
	t.Log("PASS upgrade, user data and backup")
	writeTest(t, root, "StudioData/Probe/after-update.txt", "keep after restore")
	updated, e := inventory(root)
	check(e)
	input("y", func() error { return restore(dir) })
	check(matches(root, original))
	found := false
	dirs, e := os.ReadDir(base)
	check(e)
	for _, d := range dirs {
		if strings.HasPrefix(d.Name(), ".pulse-previous-") && matches(filepath.Join(base, d.Name(), "data"), updated) == nil {
			found = true
		}
	}
	if !found {
		t.Fatal("post-update data lost")
	}
	t.Log("PASS restore, exact file hashes and retained post-update data")
}
