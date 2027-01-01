package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"studio/internal/updates"
	"testing"
)

// Explicit opt-in only. Setup runs exclusively on disposable GitHub-hosted runners.
func TestPulseInstalledPackages(t *testing.T) {
	old, next := os.Getenv("PULSE_OLD_INSTALLER"), os.Getenv("PULSE_NEW_INSTALLER")
	if old == "" && next == "" {
		t.Skip("requires installer packages")
	}
	staged := os.Getenv("PULSE_EXPECTED_DIR")
	for _, p := range []string{old, next, staged} {
		if !filepath.IsAbs(p) {
			t.Fatal("missing absolute path", p)
		}
	}
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	home := t.TempDir()
	var root, data string
	var binaries []string
	var launcher, previous string
	var previousFiles map[string]string
	switch runtime.GOOS {
	case "windows":
		if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" || os.Getenv("PULSE_SETUP_TEST") != "silent-overlay" {
			t.Fatal("hosted CI only")
		}
		root = filepath.Join(os.Getenv("ProgramFiles"), "Trofeo Studio")
		t.Setenv("LOCALAPPDATA", home)
		data = filepath.Join(os.Getenv("LOCALAPPDATA"), "TrofeoStudio", "Data")
		if !filepath.IsAbs(root) || !filepath.IsAbs(data) {
			t.Fatal("Windows environment")
		}
		for _, p := range []string{root, data} {
			if _, e := os.Lstat(p); !os.IsNotExist(e) {
				t.Fatal("occupied", p)
			}
		}
		binaries = []string{"TrofeoStudio.exe", "trofeo-display.exe", "studio-installed.flag"}
		check(runInstaller(exec.Command(old, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-", "/TASKS=desktopicon")))
		t.Cleanup(func() {
			if e := runInstaller(exec.Command(filepath.Join(root, "unins000.exe"), "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART")); e != nil {
				t.Error(e)
			}
		})
	case "linux":
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "xdg"))
		t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
		data = filepath.Join(home, "xdg", "trofeo-studio")
		root = filepath.Join(home, ".local", "opt", "trofeo-studio")
		launcher = filepath.Join(home, "xdg", "applications", "trofeo-studio.desktop")
		binaries = []string{"trofeo-studio", "trofeo-display"}
		baseline := t.TempDir()
		check(extract(old, baseline, "linux"))
		previous = filepath.Join(baseline, "TrofeoStudio")
		files, err := inventory(previous)
		check(err)
		previousFiles = files
		check(runInstaller(exec.Command("python3", "-I", filepath.Join(baseline, "TrofeoStudio", "install.py"), "--desktop")))
	default:
		t.Fatal("platform")
	}
	read := func(p string) string { t.Helper(); b, e := os.ReadFile(p); check(e); return string(b) }
	build := filepath.Join(root, "BUILD.txt")
	version := pulseBaseline(t)
	if !strings.Contains(strings.SplitN(read(build), "\n", 2)[0], version) {
		t.Fatal("baseline version")
	}
	t.Log("PASS installed", version)
	writeTest(t, data, "StudioData/Probe/Profil mit Umlaut ä.json", "{\"name\":\"Pulse\"}")
	writeTest(t, data, "BG/Probe/test.gif", "GIF89a-test")
	writeTest(t, data, "trofeo.conf", "# isolated test\n")
	before, e := inventory(data)
	check(e)
	hash, e := digest(next)
	check(e)
	pkg := updates.Result{Path: next, Digest: hash, Version: "1.8.4"}
	yes := func(replace bool, action func() error) {
		t.Helper()
		r, w, e := os.Pipe()
		check(e)
		defer r.Close()
		_, e = fmt.Fprintln(w, "j")
		check(e)
		// The Linux installer asks for its own consent after the helper.
		if replace {
			_, e = fmt.Fprintln(w, "j")
			check(e)
		}
		check(w.Close())
		saved := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = saved }()
		check(action())
	}
	verify := func(folder string) {
		t.Helper()
		if read(filepath.Join(folder, "BUILD.txt")) != read(filepath.Join(staged, "BUILD.txt")) {
			t.Fatal("wrong build")
		}
		for _, n := range binaries {
			p := filepath.Join(folder, n)
			info, e := os.Stat(p)
			check(e)
			if n == "studio-installed.flag" {
				continue
			}
			if runtime.GOOS == "linux" && info.Mode()&0111 == 0 {
				t.Fatal("not executable", n)
			}
			a, e := digest(p)
			check(e)
			b, e := digest(filepath.Join(staged, n))
			check(e)
			if a != b {
				t.Fatal("wrong binary", n)
			}
		}
	}
	yes(runtime.GOOS == "linux", func() error { return installUpdate(runtime.GOOS, pkg) })
	verify(root)
	check(matches(data, before))
	if launcher != "" {
		if !strings.Contains(read(launcher), "trofeo-studio") {
			t.Fatal("launcher")
		}
		if read(filepath.Join(home, "Desktop", "trofeo-studio.desktop")) != read(launcher) {
			t.Fatal("desktop shortcut")
		}
	}
	t.Log("PASS installed update and data")
	parent := filepath.Dir(data)
	dirs, e := os.ReadDir(parent)
	check(e)
	var dir string
	for _, d := range dirs {
		if strings.HasPrefix(d.Name(), ".pulse-backup-") {
			if dir != "" {
				t.Fatal("multiple backups")
			}
			dir = filepath.Join(parent, d.Name())
		}
	}
	if dir == "" {
		t.Fatal("missing backup")
	}
	check(matches(filepath.Join(dir, "data"), before))
	writeTest(t, data, "trofeo.conf", "# modified after upgrade\n")
	yes(false, func() error { return restore(dir) })
	check(matches(data, before))
	verify(root)
	t.Log("PASS data restore with upgraded binaries")
	if runtime.GOOS == "linux" {
		yes(false, func() error { return installUpdate("linux-portable", pkg) })
		verify(filepath.Join(parent, "TrofeoStudio-"+pkg.Version))
		check(matches(data, before))
		check(matches(previous, previousFiles))
		t.Log("PASS Linux portable extraction, unchanged old package and data")
	}
}

func pulseBaseline(t *testing.T) string {
	t.Helper()
	v := os.Getenv("PULSE_TEST_VERSION")
	switch v {
	case "1.8.0", "1.8.1", "1.8.2", "1.8.3":
		return v
	default:
		t.Fatal("unknown baseline", v)
		return ""
	}
}
