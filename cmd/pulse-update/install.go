package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"studio/internal/updates"
)

func confirm() bool {
	fmt.Print("Stop LCD output and exit Studio. Continue? / LCD-Ausgabe stoppen und Studio schließen. Fortfahren? [y/j] ")
	var answer string
	_, e := fmt.Scanln(&answer)
	return e == nil && (answer == "j" || answer == "y")
}

func installUpdate(target string, r updates.Result) error {
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	var data string
	switch target {
	case "windows":
		cache, e := os.UserCacheDir()
		if e != nil {
			return e
		}
		data = filepath.Join(cache, "TrofeoStudio", "Data")
	case "linux", "linux-portable":
		if os.Geteuid() == 0 {
			return fmt.Errorf("Run without sudo / Ohne sudo starten")
		}
		base := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, ".local", "share")
		}
		data = filepath.Join(base, "trofeo-studio")
		if target == "linux-portable" {
			break
		}
		if _, e = os.Stat(filepath.Join(home, ".local", "opt", "trofeo-studio", ".studio-install")); e != nil {
			return fmt.Errorf("Linux user installation required / Linux-Benutzerinstallation erforderlich: %w", e)
		}
	case "portable":
		data = filepath.Clean(os.Getenv("PULSE_PORTABLE"))
		if !filepath.IsAbs(data) {
			return fmt.Errorf("Set PULSE_PORTABLE to the full Studio folder / PULSE_PORTABLE auf den vollständigen Studio-Ordner setzen")
		}
		if _, e = os.Stat(filepath.Join(data, "TrofeoStudio.exe")); e != nil {
			return e
		}
		if _, e = os.Lstat(filepath.Join(data, "studio-installed.flag")); !os.IsNotExist(e) {
			return fmt.Errorf("Check installation type / Installationsart prüfen")
		}
	default:
		return fmt.Errorf("Unknown target / Unbekanntes Ziel")
	}
	fmt.Println("Backup source / Sicherungsquelle:", data)
	if !confirm() {
		return nil
	}
	dir, s, e := backup(data)
	if e != nil {
		return e
	}
	fmt.Println("Backup / Sicherung:", dir)
	if e = verifyPackage(r); e != nil {
		return e
	}
	if target == "windows" {
		// Only the fixed command is parsed as PowerShell. The path is passed as data.
		shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		if !filepath.IsAbs(shell) {
			return fmt.Errorf("SystemRoot")
		}
		cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; $p=Start-Process -FilePath $env:PULSE_SETUP -Verb RunAs -Wait -PassThru; exit $p.ExitCode")
		cmd.Env = append(os.Environ(), "PULSE_SETUP="+r.Path)
		return runInstaller(cmd)
	}
	tmp, e := os.MkdirTemp(filepath.Dir(data), ".pulse-stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if e = extract(r.Path, tmp, target); e != nil {
		return e
	}
	stage := filepath.Join(tmp, "TrofeoStudio")
	if target == "linux-portable" {
		dest := filepath.Join(filepath.Dir(data), "TrofeoStudio-"+r.Version)
		if _, err := os.Lstat(dest); !os.IsNotExist(err) {
			return fmt.Errorf("Destination occupied / Ziel belegt: %s", dest)
		}
		for _, name := range []string{"trofeo-studio", "trofeo-display"} {
			if e = os.Chmod(filepath.Join(stage, name), 0700); e != nil {
				return e
			}
		}
		if e = os.Rename(stage, dest); e != nil {
			return e
		}
		fmt.Println("Start manually / Manuell starten:", filepath.Join(dest, "trofeo-studio"))
		return nil
	}
	if target == "linux" {
		if e = matches(data, s.Files); e != nil {
			return e
		}
		return runInstaller(exec.Command("python3", "-I", filepath.Join(stage, "install.py")))
	}
	return portable(stage, s)
}

func verifyPackage(r updates.Result) error {
	h, e := digest(r.Path)
	if e != nil {
		return e
	}
	if h != r.Digest {
		return fmt.Errorf("Package changed / Paket geändert")
	}
	return nil
}

func runInstaller(cmd *exec.Cmd) error {
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func extract(path, dir, target string) error {
	root, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer root.Close()
	remaining := int64(4 << 30)
	put := func(name string, src io.Reader) error {
		if !strings.HasPrefix(name, "TrofeoStudio/") || strings.ContainsAny(name, "\\:") || !filepath.IsLocal(name) || filepath.ToSlash(filepath.Clean(name)) != name {
			return fmt.Errorf("Invalid entry / Ungültiger Eintrag: %s", name)
		}
		if e := root.MkdirAll(filepath.Dir(name), 0700); e != nil {
			return e
		}
		out, e := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		n, e := io.Copy(out, io.LimitReader(src, remaining+1))
		closeErr := out.Close()
		remaining -= n
		if remaining < 0 {
			return fmt.Errorf("Package too large / Paket zu groß")
		}
		if e != nil {
			return e
		}
		return closeErr
	}
	if target == "portable" {
		z, e := zip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			if f.FileInfo().IsDir() {
				continue
			}
			if !f.Mode().IsRegular() {
				return fmt.Errorf("Unexpected ZIP entry / Unerwarteter ZIP-Eintrag")
			}
			src, e := f.Open()
			if e != nil {
				return e
			}
			e = put(f.Name, src)
			src.Close()
			if e != nil {
				return e
			}
		}
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		return e
	}
	defer gz.Close()
	t := tar.NewReader(gz)
	for {
		h, e := t.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			return fmt.Errorf("Unexpected tar entry / Unerwarteter tar-Eintrag")
		}
		if e = put(h.Name, t); e != nil {
			return e
		}
	}
}

func portable(stage string, s snapshot) error {
	for _, file := range []string{"TrofeoStudio.exe", "trofeo-display.exe", "SHA256SUMS.txt"} {
		if _, e := os.Stat(filepath.Join(stage, file)); e != nil {
			return e
		}
	}
	manifest, e := os.ReadFile(filepath.Join(s.Original, "SHA256SUMS.txt"))
	if e != nil {
		return e
	}
	shipped := map[string]string{"SHA256SUMS.txt": s.Files["SHA256SUMS.txt"]}
	for _, line := range strings.Split(string(manifest), "\n") {
		hash, rel, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
		if ok && len(hash) == 64 {
			shipped[filepath.FromSlash(rel)] = hash
		}
	}
	for rel, h := range s.Files {
		if shipped[rel] == h {
			continue
		}
		dst := filepath.Join(stage, rel)
		if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
			return e
		}
		// Unknown or edited files must never silently overwrite a new package file.
		if e = copyExtra(filepath.Join(s.Original, rel), dst, h); e != nil {
			return e
		}
	}
	if e = matches(s.Original, s.Files); e != nil {
		return e
	}
	return swap(s.Original, stage)
}

func copyExtra(src, dst, h string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	got, e := digest(dst)
	if e != nil {
		return e
	}
	if got != h {
		return fmt.Errorf("Changed / Geändert: %s", src)
	}
	return nil
}
