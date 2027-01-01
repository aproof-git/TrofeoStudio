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
		p.ID = "user-" + p.ID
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
			if db.Profiles[len(atlasDefaults())+idx].Layout != p.Layout {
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
	if !upgrade(&d) {
		t.Fatal("missing upgrade")
	}
	if e := load(); e != nil {
		t.Fatal(e)
	}
	files, _ := filepath.Glob(data + "Backup/*-profiles.json")
	if len(files) != 1 || old == contents(dbfile) || db.Profiles[len(atlasDefaults())].ID != "user-legacy-duel" || db.Profiles[len(atlasDefaults())+1].Bindings["CPU"] != "custom" {
		t.Fatal("migration")
	}
	for i, b := range factory() {
		p := d.Profiles[i]
		if p.ID != b.ID || p.Name != b.Name || p.Other == nil {
			t.Fatal(i)
		}
	}
	if d.Profiles[0].Layout != wide("duel").Layout || d.Profiles[1].Bindings["CPU"] != "custom" || !strings.HasSuffix(d.Profiles[1].Layout, "# edit") || upgrade(&d) {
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
