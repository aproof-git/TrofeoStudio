package main

import (
	"os/exec"
	"slices"
	"testing"
)

func TestPulseMediaSettings(t *testing.T) {
	for _, o := range []string{"portrait", "landscape"} {
		p := Profile{Layout: "text x=1 y=2 color=#FFFFFF text=\"CPU\"", MediaOnly: true, C: Config{"layout": "custom", "orientation": o, "background": "BG/Atlas/Canopy/" + o + ".gif", "background_dim": "37", "flip": "true", "music_screen": "true", "background_color": "#234567"}}
		saved := p.Layout
		mode := nativeMode(p)
		if mode == "" || p.outputLayout() == saved {
			t.Fatal("missing background-only mode", o)
		}
		req, err := serviceRequest(mode, p)
		if err != nil {
			t.Fatal(err)
		}
		q, next, err := refreshDisplayOptions(req, "current/keep/30/422")
		if err != nil || next != "canopy/"+o+"/30/422" || q.Layout != p.outputLayout() || q.C["background"] != "" {
			t.Fatal(next, q, err)
		}
		cmd := exec.Command("unused")
		setDisplayRotation(cmd, q)
		for _, setting := range []string{"TROFEO_STUDIO_DIM=37", "TROFEO_STUDIO_COLOR=#234567", "TROFEO_STUDIO_FLIP=true"} {
			if !slices.Contains(cmd.Env, setting) {
				t.Fatal(setting)
			}
		}
		p.MediaOnly = false
		if p.outputLayout() != saved || nativeMode(p) == "" {
			t.Fatal("overlay not restored")
		}
		p.C["background"] = "BG/Studio/custom.gif"
		if nativeMode(p) != "" {
			t.Fatal("unexpected fallback")
		}
	}
}
func TestPulseInvalidMediaSettings(t *testing.T) {
	for _, c := range []Config{{"background_dim": "101"}, {"background_dim": "-1"}, {"background_dim": "xx"}, {"background_color": "#12345g"}} {
		if _, err := serviceRequest("canopy/portrait/24/420", Profile{C: c}); err == nil {
			t.Fatal(c)
		}
	}
}
