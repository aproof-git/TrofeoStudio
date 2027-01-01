package main

import (
	"os/exec"
	"slices"
	"testing"
)

func TestRotationRoundTrip(t *testing.T) {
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
			for _, flip := range []string{"true", "false", ""} {
				p.C["flip"] = flip
				mode := nativeMode(p)
				if mode == "" || stockMode(p) != mode {
					t.Fatal(a.Name, o, flip)
				}
				req, err := serviceRequest(mode, p)
				if err != nil {
					t.Fatal(err)
				}
				q, args, err := parseServiceRequest(req)
				if err != nil || q.C["flip"] != flip || args[2] != o {
					t.Fatal(o, flip, err)
				}
				cmd := &exec.Cmd{}
				setDisplayRotation(cmd, q)
				want := "false"
				if flip == "true" {
					want = "true"
				}
				if !slices.Contains(cmd.Environ(), "TROFEO_STUDIO_FLIP="+want) {
					t.Fatal(want)
				}
			}
			p.C["flip"] = "90"
			if nativeMode(p) != "" {
				t.Fatal("unexpected rotation accepted")
			}
		}
	}
}
