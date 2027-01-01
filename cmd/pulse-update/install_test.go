package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"os"
	"path/filepath"
	"studio/internal/updates"
	"testing"
)

func writeTest(t *testing.T, root, rel, value string) string {
	t.Helper()
	p := filepath.Join(root, rel)
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(value), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}

func TestPortableAndRestore(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "Portable Studio")
	old := writeTest(t, root, "TrofeoStudio.exe", "old")
	h, e := digest(old)
	if e != nil {
		t.Fatal(e)
	}
	writeTest(t, root, "SHA256SUMS.txt", h+"  TrofeoStudio.exe\n")
	writeTest(t, root, "StudioData/user.json", "user")
	dir, s, e := backup(root)
	if e != nil {
		t.Fatal(e)
	}
	stage := filepath.Join(base, "new")
	for _, name := range []string{"TrofeoStudio.exe", "trofeo-display.exe", "SHA256SUMS.txt"} {
		writeTest(t, stage, name, "new")
	}
	if e = portable(stage, s); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(old)
	u, _ := os.ReadFile(filepath.Join(root, "StudioData/user.json"))
	if string(b) != "new" || string(u) != "user" {
		t.Fatal("portable switch")
	}
	if e = stageRestore(dir, s); e != nil {
		t.Fatal(e)
	}
	if e = matches(root, s.Files); e != nil {
		t.Fatal(e)
	}
	writeTest(t, dir, "data/TrofeoStudio.exe", "tampered")
	if stageRestore(dir, s) == nil {
		t.Fatal("corrupt backup accepted")
	}
	if swap(root, filepath.Join(base, "missing")) == nil {
		t.Fatal("bad stage accepted")
	}
	if e = matches(root, s.Files); e != nil {
		t.Fatal(e)
	}
}

func TestConflictsAndIntegrity(t *testing.T) {
	root := t.TempDir()
	p := writeTest(t, root, "test", "original")
	h, _ := digest(p)
	r := updates.Result{Path: p, Digest: h}
	if e := verifyPackage(r); e != nil {
		t.Fatal(e)
	}
	writeTest(t, root, "test", "changed")
	if verifyPackage(r) == nil {
		t.Fatal("tampered package")
	}
	dst := writeTest(t, root, "occupied", "keep")
	if copyExtra(p, dst, h) == nil {
		t.Fatal("overwritten")
	}
	if b, _ := os.ReadFile(dst); string(b) != "keep" {
		t.Fatal("lost file")
	}
	if os.Symlink(p, filepath.Join(root, "link")) == nil {
		if _, e := inventory(root); e == nil {
			t.Fatal("link accepted")
		}
	}
}

func TestArchive(t *testing.T) {
	for _, target := range []string{"portable", "linux"} {
		for _, rel := range []string{"TrofeoStudio/install.py", "TrofeoStudio/../other", "TrofeoStudio/../../escape", "TrofeoStudio/a:b"} {
			t.Run(target+"-"+rel, func(t *testing.T) {
				dir := t.TempDir()
				f, e := os.Create(filepath.Join(dir, "pkg"))
				if e != nil {
					t.Fatal(e)
				}
				if target == "portable" {
					z := zip.NewWriter(f)
					w, e := z.Create(rel)
					if e != nil {
						t.Fatal(e)
					}
					w.Write([]byte("ok"))
					if e = z.Close(); e != nil {
						t.Fatal(e)
					}
				} else {
					g := gzip.NewWriter(f)
					z := tar.NewWriter(g)
					if e = z.WriteHeader(&tar.Header{Name: rel, Size: 2, Mode: 0600}); e != nil {
						t.Fatal(e)
					}
					z.Write([]byte("ok"))
					if e = z.Close(); e != nil {
						t.Fatal(e)
					}
					g.Close()
				}
				f.Close()
				dst := filepath.Join(dir, "stage")
				os.Mkdir(dst, 0700)
				e = extract(f.Name(), dst, target)
				if rel == "TrofeoStudio/install.py" {
					b, _ := os.ReadFile(filepath.Join(dst, rel))
					if e != nil || string(b) != "ok" {
						t.Fatal(e)
					}
				} else if e == nil {
					t.Fatal("unsafe name accepted")
				}
			})
		}
	}
}
