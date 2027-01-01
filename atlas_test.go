//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtlas(t *testing.T) {
	fixture(t)
	assets := t.TempDir()
	dest := filepath.Join(assets, "BG", "Atlas")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if len(atlas()) != 14 {
		t.Fatal("catalog")
	}
	for _, a := range atlas() {
		if a.Profile.C["background"] != "" {
			t.Fatal(a.Name)
		}
		if err := os.WriteFile(filepath.Join(dest, a.File+".gif"), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	installAtlas(assets)
	if err := os.WriteFile("BG/Atlas/rooms.gif", []byte("personal"), 0600); err != nil {
		t.Fatal(err)
	}
	installAtlas(assets)
	if contents("BG/Atlas/rooms.gif") != "personal" {
		t.Fatal("overwritten")
	}
	for _, a := range atlas() {
		p := a.Profile
		if p.C["background"] == "" || p.ShowSpectrum {
			t.Fatal(a.Name)
		}
		if e := validate(p); e != nil {
			t.Fatal(a.Name, e)
		}
		for k, v := range p.Other.C {
			p.C[k] = v
		}
		p.Layout = p.Other.Layout
		if e := validate(p); e != nil {
			t.Fatal(a.Name, e)
		}
	}
}

func TestPairedLibrary(t *testing.T) {
	fixture(t)
	db.Profiles = factory()
	db.Profiles[0].Name = "Personal"
	if e := save(db); e != nil {
		t.Fatal(e)
	}
	legacy := db
	for _, a := range gallery {
		dir := filepath.Join("BG", "Atlas", a.Name)
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
		for _, o := range []string{"portrait", "landscape"} {
			if e := os.WriteFile(filepath.Join(dir, o+".gif"), []byte("gif"), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	for range 2 {
		if e := load(); e != nil {
			t.Fatal(e)
		}
		if len(db.Profiles) != 14 || db.Profiles[13].Name != "Personal" || db.visible() != 14 || db.Archived["duel"] {
			t.Fatal("migration")
		}
		if e := validateLibrary(db); e != nil {
			t.Fatal(e)
		}
	}
	if e := validateLibrary(legacy); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(dbfile); e != nil {
		t.Fatal(e)
	}
	if e := load(); e != nil {
		t.Fatal(e)
	}
	if len(db.Profiles) != 13 {
		t.Fatal("fresh install")
	}
	for i, p := range db.Profiles {
		base := "BG/Atlas/" + gallery[i].Name + "/"
		if p.Name != gallery[i].Name || p.C["background"] != base+"portrait.gif" || p.Other.C["background"] != base+"landscape.gif" {
			t.Fatal(p.Name)
		}
		if persist(p, "delete") == nil {
			t.Fatal("protected")
		}
	}
	if e := validateLibrary(db); e != nil {
		t.Fatal(e)
	}
}
