package main

import (
	"strings"
	"testing"
)

func TestAtlasDesktopUpgrade(t *testing.T) {
	for _, entry := range atlas() {
		for _, layout := range []string{entry.Profile.Layout, entry.Profile.Other.Layout} {
			if layout == "" || strings.Contains(layout, "opacity=36") {
				t.Fatal(entry.Name)
			}
		}
	}
	for _, file := range atlas16Layouts {
		if templateText("atlas/"+file) == "" {
			t.Fatal(file)
		}
	}
	old := "previous layout"
	key := digest(old)
	atlas16Layouts[key] = "duel.layout"
	defer delete(atlas16Layouts, key)
	p := []Profile{{ID: "user-copy", Layout: old + " edited", Other: &Variant{Layout: old}, Bindings: Config{"PUMP": "Fan #6"}}}
	if !refreshAtlasLayouts(p) || p[0].Other.Layout != templateText("atlas/duel.layout") || p[0].Layout != old+" edited" || p[0].Bindings["PUMP"] != "Fan #6" || refreshAtlasLayouts(p) {
		t.Fatal("upgrade changed custom data or repeated")
	}
}
