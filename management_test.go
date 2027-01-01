//go:build linux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManagedLibrary(t *testing.T) {
	fixture(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range gallery {
		dir := filepath.Join("BG", "Atlas", a.Name)
		must(os.MkdirAll(dir, 0755))
		for _, o := range []string{"portrait", "landscape"} {
			must(os.WriteFile(filepath.Join(dir, o+".gif"), []byte("gif"), 0600))
		}
	}
	if len(db.Profiles) != 13 || len(classicTemplates()) != 7 {
		t.Fatal("fresh")
	}
	db.Profiles = append(atlasDefaults(), factory()...)
	start := len(atlasDefaults())
	db.Profiles[start].Other.Layout += "\n"
	db.Profiles[start+1].Bindings = map[string]string{"RAD": "Fan #1"}
	active := db.Profiles[start+2]
	db.Active = &active
	db.Hash = digest(contents("trofeo.conf"))
	must(save(db))
	must(load())
	if len(db.Archived) != 0 || db.visible() != start+3 || db.Active.ID != "user-legacy-prism" || db.Profiles[start+1].Bindings["RAD"] != "Fan #1" {
		t.Fatal("migration")
	}
	if manageProfile("archive", *db.Active) == nil {
		t.Fatal("active")
	}
	ids, err := managedIDs()
	must(err)
	before, err := loadSnapshot(ids[0])
	must(err)
	if len(before.Profiles) != 23 {
		t.Fatal("snapshot")
	}
	must(load())
	must(validateLibrary(db))
	if db.visible() != 16 {
		t.Fatal("repeated migration")
	}
	q := db.Profiles[start]
	must(manageProfile("archive", q))
	if persist(q, "save") == nil {
		t.Fatal("hidden save")
	}
	must(manageProfile("restore", q))
	q.Name = "Custom"
	must(manageProfile("rename", q))
	must(manageProfile("archive", q))
	must(persist(q, "delete"))
	must(validateLibrary(db))
	if db.Archived[q.ID] || persist(db.Profiles[0], "delete") == nil {
		t.Fatal("delete")
	}
}
func TestNoLegacyDefaults(t *testing.T) {
	fixture(t)
	db.Profiles = append(db.Profiles, factory()...)
	if err := save(db); err != nil {
		t.Fatal(err)
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	if len(db.Profiles) != 13 || len(db.Archived) != 0 {
		t.Fatal("legacy defaults retained")
	}
	for _, p := range db.Profiles {
		if !strings.HasPrefix(p.ID, "atlas-") {
			t.Fatal(p.ID)
		}
	}
}
func TestArchiveGuard(t *testing.T) {
	fixture(t)
	q := db.Profiles[0]
	for _, p := range db.Profiles[1:] {
		mustArchive(t, p)
	}
	if manageProfile("archive", q) == nil {
		t.Fatal("last")
	}
	q.Name = strings.Repeat("x", 121)
	if manageProfile("rename", q) == nil {
		t.Fatal("name")
	}
	mustRename := os.Rename(backupDir, "backup-old")
	if mustRename != nil {
		t.Fatal(mustRename)
	}
	if manageProfile("restore", db.Profiles[1]) == nil || db.visible() != 1 {
		t.Fatal("backup guard")
	}
}
func mustArchive(t *testing.T, p Profile) {
	t.Helper()
	if e := manageProfile("archive", p); e != nil {
		t.Fatal(e)
	}
}

func TestRestoreLegacyLibrary(t *testing.T) {
	fixture(t)
	old := factory()
	old[1].Name = "My custom profile"
	if err := save(DB{Profiles: old}); err != nil {
		t.Fatal(err)
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	ids, err := managedIDs()
	if err != nil || len(ids) != 1 {
		t.Fatal(ids, err)
	}
	if err := restorePoint(ids[0]); err != nil {
		t.Fatal(err)
	}
	if len(db.Profiles) != 14 || db.Profiles[13].Name != "My custom profile" || !strings.HasPrefix(db.Profiles[13].ID, "user-") {
		t.Fatal("restore reintroduced defaults")
	}
	if err := load(); err != nil || len(db.Profiles) != 14 {
		t.Fatal(err)
	}
}

func TestClassicTitlesMatchBothLayouts(t *testing.T) {
	profiles := classicTemplates()
	if len(profiles) != 7 {
		t.Fatal("missing Classic designs")
	}
	seen := map[string]bool{}
	for _, p := range profiles {
		if p.Other == nil || seen[p.Name] || p.C["layout"] != "custom" || p.Other.C["layout"] != "custom" {
			t.Fatal(p.Name)
		}
		seen[p.Name] = true
		for _, layout := range []string{p.Layout, p.Other.Layout} {
			_, rest, ok := strings.Cut(layout, `text="`)
			label, _, closed := strings.Cut(rest, `"`)
			if !ok || !closed || label != strings.ToUpper(p.Name) {
				t.Fatalf("%s: %q", p.Name, label)
			}
		}
	}
}

func TestClassicArtworkRoute(t *testing.T) {
	for _, p := range classicTemplates() {
		for _, orientation := range []string{"portrait", "landscape"} {
			if orientation == "landscape" {
				p.Layout = p.Other.Layout
				for key, value := range p.Other.C {
					p.C[key] = value
				}
			}
			if strings.Contains(p.Layout, "rect x=0 y=0 w=100 h=100 color=#07101E opacity=100") {
				t.Fatal(p.ID, orientation, "opaque background")
			}
			p.C["background"] = "BG/Atlas/Canopy/" + orientation + ".gif"
			mode := nativeMode(p)
			if !strings.HasPrefix(mode, "canopy/"+orientation+"/") {
				t.Fatal(p.ID, orientation, mode)
			}
			request, err := serviceRequest(mode, p)
			if err != nil {
				t.Fatal(err)
			}
			q, args, err := parseServiceRequest(request)
			if err != nil || args[3] != "Canopy" || args[2] != orientation || q.Layout != p.Layout {
				t.Fatal(p.ID, orientation, "lost Classic layout or Atlas artwork", err)
			}
		}
	}
}
