package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

type atlasEntry struct {
	ID, Name, File, Accent, Secondary, Tag string
	Offset                                 int
	Profile                                Profile
}

var gallery []atlasEntry

func init() {
	if err := json.Unmarshal([]byte(templateText("atlas/catalog.json")), &gallery); err != nil {
		panic(err)
	}
}

// Only copy packaged files into a separate data directory. Never replace local art.
func installAtlas(dir string) {
	src, err := os.OpenRoot(filepath.Join(dir, "BG", "Atlas"))
	if err != nil {
		return
	}
	defer src.Close()
	dst, err := os.OpenRoot("BG")
	if err != nil {
		return
	}
	defer dst.Close()
	if err = dst.Mkdir("Atlas", 0755); err != nil && !os.IsExist(err) {
		return
	}
	for _, a := range gallery {
		if err := dst.MkdirAll("Atlas/"+a.Name, 0755); err != nil {
			continue
		}
		for _, n := range []string{a.File + ".gif", a.Name + "/portrait.gif", a.Name + "/landscape.gif"} {
			target := "Atlas/" + n
			if _, err := dst.Lstat(target); !os.IsNotExist(err) {
				continue
			}
			f, err := src.Open(n)
			if err != nil {
				continue
			}
			st, err := f.Stat()
			if err == nil && st.Mode().IsRegular() && st.Size() <= 64<<20 {
				if out, e := dst.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644); e == nil {
					_, e = io.CopyN(out, f, st.Size())
					if out.Close() != nil || e != nil {
						dst.Remove(target)
					}
				}
			}
			f.Close()
		}
	}
}

func atlas() []atlasEntry {
	list := append([]atlasEntry(nil), gallery...)
	for i, a := range list {
		p := factory()[0]
		p.ID = "atlas-" + a.ID
		p.Name = a.Name
		p.Layout = templateText("atlas/" + a.ID + ".layout")
		p.C["background_fit"] = "contain"
		p.C["background_color"] = "#080810"
		p.Other.Layout = templateText("atlas/" + a.ID + ".wide.layout")
		p.Other.C["background_fit"] = "original"
		if a.File == "rooms" || a.File == "goku" {
			p.Other.C["background_fit"] = "contain"
		}
		p.Other.C["background_offset_y"] = strconv.Itoa(a.Offset)
		file := "BG/Atlas/" + a.File + ".gif"
		if mediaOK(file) {
			p.C["background"] = file
		}
		folder := "BG/Atlas/" + a.Name + "/"
		if mediaOK(folder+"portrait.gif") && mediaOK(folder+"landscape.gif") {
			p.C["background"] = folder + "portrait.gif"
			p.Other.C["background"] = folder + "landscape.gif"
			p.Other.C["background_fit"] = "contain"
			p.Other.C["background_offset_y"] = "0"
		}
		list[i].Profile = p
	}
	return list
}

func atlasDefaults() []Profile {
	var defaults []Profile
	for _, a := range atlas() {
		if a.Profile.Other.C["background"] == "" {
			return nil
		}
		defaults = append(defaults, a.Profile)
	}
	return defaults
}

// Recovery must recognize old libraries, new installs and upgraded libraries.
func libraryDefaults(d DB) []Profile {
	if len(d.Profiles) == 0 || d.Profiles[0].ID != "atlas-"+gallery[0].ID {
		return factory()
	}
	var defaults []Profile
	for _, a := range atlas() {
		defaults = append(defaults, a.Profile)
	}
	if len(d.Profiles) > len(defaults) && d.Profiles[len(defaults)].ID == "duel" {
		defaults = append(defaults, factory()...)
	}
	return defaults
}
