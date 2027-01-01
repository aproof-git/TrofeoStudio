package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
		if a.ID == "happy2027" {
			p.Name = "Happy New 2027"
		}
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
		if a.ID != "happy2027" {
			defaults = append(defaults, a.Profile)
		}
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
		if a.ID != "happy2027" {
			defaults = append(defaults, a.Profile)
		}
	}
	if len(d.Profiles) > len(defaults) && d.Profiles[len(defaults)].ID == "duel" {
		defaults = append(defaults, factory()...)
	}
	return defaults
}

// Only refresh exact factory layouts. The active LCD snapshot changes on Apply.
var atlas16Layouts = map[string]string{
	"394af573889bc056450d97136f53a4de3a6e8fd823080a08fd21b1b4e76bab4a": "allstars.wide.layout",
	"fcb6de1bc5ab2bd57f61f6b1ed01289baedfce879afe0856cea7ded1d2a4750f": "apex.layout",
	"f0f8818a2c3956075106716effb3ea50cf12f732f88ef688aeb223ae73a046d2": "apex.wide.layout",
	"624f99a3594f0f07b4f70c13e9af45defd80af6ce7408f62fb0a7cc3bf091947": "aura.layout",
	"47b38bba326a3e8ad9ad304022438025a4406c9fdbf3227a80d4bc1ca52aaa48": "aura.wide.layout",
	"4d9bfcd1f06bd6362b0b9401ab4f4728f498975791dc0c5d538ac5119e228647": "duel.layout",
	"c2089d0d805aa48b4895c1d691a724837ecc822b7ff60a17e552b7646df0cf02": "duel.wide.layout",
	"325010c0f20ad87de26ce11e04be79716357b949d9ab07a0f0877a50361af7ee": "ember.layout",
	"21ef4e92a63273b4b07bdc0b46b04b211889c9567d5f499204b1838d82a77d77": "ember.wide.layout",
	"7fb98ae9c868940813c19dfaf5f3af2a93d63c22c30f53c14790d026e0c7de24": "glacier.layout",
	"da67dea36bee4979461db2ae46b2dbd748b4ade64ee50046b428cec50c5bcaa5": "ion.layout",
	"929983973ba97b97c2691fd8f3fa878fa9fee0d98638be0b8e7b9c448657eda7": "ion.wide.layout",
	"d54309396311502d8195d4015ed424a822d886f43d3452cddfa415c11f748ed4": "meadow.layout",
	"3099d0698271dc34da6cbe6cc816051487e9b26c3d567218fdabab2d14a0e8a2": "prism.wide.layout",
	"fc1084694d637a0c672a09aab0133f4dcaf34b4057e3f11c2f01f868cb0c61c5": "raptor.wide.layout",
	"f8603be0a01b88409b9be480dbed1b9d7091491b5fdf14e477fe387f659d6ff6": "rooms.layout",
}

// Only factory profiles may migrate from numbered Atlas headers.
var numberedAtlas = map[string]string{
	"aaecd840b35a89a695d157375632fc23b18a25fac4f12e39911163b14207082b": "allstars.layout",
	"b50fe4310ca0e9f3805482956c55a01aa038a70ca14f6bda046a775715df4832": "apex.layout",
	"ec225428a141f0faf81d7d8bbb3f8fd85dc16ee84b8d5420d47a2b53aa4f486a": "aura.layout",
	"e3d193c0f9b509dd3fb8ba0bfc06a49f50d2b8f9e44a1da592fff60cbaf89dd4": "duel.layout",
	"d20109dd41db2c976beccfcc4dc024256662357ae9639787bb47df6572c13562": "horizon.layout",
	"fa406d7a6b74580f694997adb992b8480d5c0edb2f4aefb1e996cdb240f6c327": "prism.layout",
	"4113bccdc7b8f55ac92201400398213423d0f640627cfd804c62416059201474": "raptor.layout",
}

func refreshAtlasLayouts(profiles []Profile) bool {
	changed := false
	refresh := func(id string, layout *string) {
		if id == "atlas-duel" {
			for _, file := range []string{"duel.layout", "duel.wide.layout"} {
				next := templateText("atlas/" + file)
				if next != "" && next != *layout && *layout == strings.Replace(next, "DUELL", "DUEL", 1) {
					*layout = next
					changed = true
					return
				}
			}
		}
		if file, ok := numberedAtlas[digest(*layout)]; ok && id == "atlas-"+strings.TrimSuffix(file, ".layout") {
			if next := templateText("atlas/" + file); next != "" && next != *layout {
				*layout = next
				changed = true
			}
			return
		}
		if file, ok := atlas16Layouts[digest(*layout)]; ok {
			if next := templateText("atlas/" + file); next != "" && next != *layout {
				*layout = next
				changed = true
			}
		}
	}
	for i := range profiles {
		refresh(profiles[i].ID, &profiles[i].Layout)
		if profiles[i].Other != nil {
			refresh(profiles[i].ID, &profiles[i].Other.Layout)
		}
	}
	return changed
}
