package main

import "testing"

func TestStockRouting(t *testing.T) {
	old := db
	defer func() { db = old }()
	db = DB{}
	for _, a := range atlas() {
		p := a.Profile
		for _, o := range []string{"portrait", "landscape"} {
			if o == "landscape" {
				p.Layout = p.Other.Layout
				for k, v := range p.Other.C {
					p.C[k] = v
				}
			}
			p.C["background"] = "BG/Atlas/" + a.Name + "/" + o + ".gif"
			p.C["background_fit"] = "contain"
			p.C["background_offset_y"] = "0"
			p.ID = "user-copy"
			p.Name = "copy"
			if got := stockMode(p); got != a.ID+"/"+o+"/24/420" {
				t.Fatalf("%s %s: %q", a.Name, o, got)
			}
			db.Active = &p
			if resumeRequest() == "" {
				t.Fatal("missing startup selection")
			}
			p.C["background"] = "BG/mine.gif"
			if stockMode(p) != "" {
				t.Fatal("replaced background")
			}
		}
	}
}
