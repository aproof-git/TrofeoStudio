package main

import (
	"strings"
	"testing"
)

func TestPulseRoute(t *testing.T) {
	var p Profile
	for _, a := range atlas() {
		if a.ID == "happy2027" {
			p = a.Profile
		}
	}
	if p.Name != "Happy New 2027" || len(atlasDefaults()) != 13 {
		t.Fatal("special should be in templates only")
	}
	for _, q := range append(classicTemplates(), p) {
		if q.ID == p.ID {
			q.C["background"] = "BG/Atlas/Happy2027/portrait.gif"
		}
		q.Layout += "\ntext x=10 y=10 size=2 w=25 color=#FFFFFF text=\"Pulse\""
		mode := nativeMode(q)
		if mode == "" {
			t.Fatal(q.ID)
		}
		req, e := serviceRequest(mode, q)
		if e != nil {
			t.Fatal(e)
		}
		restored, _, e := parseServiceRequest(req)
		if e != nil || restored.Layout != q.Layout {
			t.Fatal("service lost edited layers", e)
		}
		q.ShowSpectrum = true
		if nativeMode(q) != "" {
			t.Fatal("unsupported audio")
		}
		q.ShowSpectrum = false
		q.Layout = strings.Repeat("x", 9100)
		if nativeMode(q) != "" {
			t.Fatal("oversized layout")
		}
	}
}
