//go:build linux

package main

import (
	"bytes"
	"image"
	"image/png"
	"path/filepath"
	"strings"
	"testing"
)

func TestLandscape(t *testing.T) {
	fixture(t)
	for idx, p := range factory() {
		t.Run(p.ID, func(t *testing.T) {
			for k, v := range p.Other.C {
				p.C[k] = v
			}
			p.Layout = p.Other.Layout
			p.Other = &Variant{Layout: "portrait test", C: Config{"orientation": "portrait"}}
			if e := persist(p, "apply"); e != nil {
				t.Fatal(e)
			}
			if !strings.Contains(contents("trofeo.conf"), "orientation = landscape") {
				t.Fatal("config")
			}
			if p.C["layout"] == "custom" && (contents(p.layoutFile()) == "" || strings.Contains(contents(p.layoutFile()), "@")) {
				t.Fatal("layout")
			}
			if e := load(); e != nil || db.Active == nil || db.Active.Layout != p.outputLayout() || db.Active.Other.Layout != "portrait test" {
				t.Fatal("reload", e)
			}
			if db.Profiles[idx].Layout != p.Layout {
				t.Fatal("draft layout changed")
			}
		})
	}
}
func TestUpgrade(t *testing.T) {
	fixture(t)
	d := DB{Profiles: factory()}
	for i := range d.Profiles {
		p := &d.Profiles[i]
		p.Other = nil
		p.ID = "x3d-" + p.ID
	}
	d.Profiles[9].ID = "neon-x3d"
	d.Profiles[9].Name = "Neon X3D"
	d.Profiles[0].C["orientation"] = "landscape"
	d.Profiles[1].Layout += "# edit"
	d.Profiles[1].Bindings["CPU"] = "custom"
	if e := save(d); e != nil {
		t.Fatal(e)
	}
	old := contents(dbfile)
	if e := load(); e != nil {
		t.Fatal(e)
	}
	files, _ := filepath.Glob(data + "Backup/*-pre-1.6.json")
	if len(files) != 1 || contents(files[0]) != old {
		t.Fatal("backup")
	}
	for i, b := range factory() {
		p := db.Profiles[i]
		if p.ID != b.ID || p.Name != b.Name || p.Other == nil {
			t.Fatal(i)
		}
	}
	if db.Profiles[0].Layout != wide("duel").Layout || db.Profiles[1].Bindings["CPU"] != "custom" || !strings.HasSuffix(db.Profiles[1].Layout, "# edit") || upgrade(&db) {
		t.Fatal("upgrade")
	}
}

func TestPreviewResolution(t *testing.T) {
	c := factory()[0].C
	var b bytes.Buffer
	if e := png.Encode(&b, image.NewGray(image.Rect(0, 0, 1920, 462))); e != nil {
		t.Fatal(e)
	}
	if checkPNG(c, b.Bytes()) == nil {
		t.Fatal("wrong orientation accepted")
	}
	c["orientation"] = "landscape"
	if e := checkPNG(c, b.Bytes()); e != nil {
		t.Fatal(e)
	}
	if checkPNG(c, b.Bytes()[:10]) == nil {
		t.Fatal("broken header")
	}
}
