//go:build linux

package main

import (
	"strings"
	"testing"
)

func TestSpectrumOptIn(t *testing.T) {
	fixture(t)
	p := factory()[8]
	p.ID = "user-spectrum"
	original := p.Layout
	if p.ShowSpectrum || !strings.Contains(original, "spectrum ") {
		t.Fatal("default")
	}
	for _, enabled := range []bool{false, true, false} {
		p.ShowSpectrum = enabled
		if err := persist(p, "apply"); err != nil {
			t.Fatal(err)
		}
		if err := load(); err != nil {
			t.Fatal(err)
		}
		if db.Profiles[len(atlasDefaults())].Layout != original || db.Profiles[len(atlasDefaults())].ShowSpectrum != enabled || db.Active == nil {
			t.Fatal("draft or active profile lost")
		}
		for _, s := range []string{contents(p.layoutFile()), db.Active.Layout} {
			if strings.Contains(s, "spectrum ") != enabled || !strings.Contains(s, "text ") {
				t.Fatal("unexpected output", enabled)
			}
		}
	}
	p.Layout = "# example\n  spectrum x=1\r\n"
	if p.checkOutputLayers() == nil {
		t.Fatal("empty display")
	}
	p.Layout += "text text=\"spectrum remains\""
	if p.checkOutputLayers() != nil || !strings.Contains(p.outputLayout(), "spectrum remains") {
		t.Fatal("text lost")
	}
}
