package main

import "strings"

// Only layout-specific options are held separately. Sensor bindings and media stay shared.
type Variant struct {
	Layout string
	C      Config
}

func wide(id string) *Variant {
	c := Config{"orientation": "landscape", "layout": "custom", "background_fit": "cover", "background_position": "center", "background_offset_x": "0", "background_offset_y": "0"}
	if id == "thermal" {
		c["layout"] = "tiles"
		c["tiles"] = parseConf(templateText("landscape/thermal.conf"))["tiles"]
	}
	if strings.HasPrefix(id, "mood-") {
		c["background_fit"] = "contain"
	}
	return &Variant{templateText("landscape/" + id + ".layout"), c}
}
func cleanLegacy(p *Profile) {
	if strings.HasPrefix(p.ID, "user-") {
		return
	}
	p.ID = strings.TrimSuffix(strings.TrimPrefix(p.ID, "x3d-"), "-x3d")
	if p.Name == "Neon X3D" {
		p.Name = "Neon"
	}
	title := "NEON"
	if p.ID == "original" {
		title = "ORIGINAL"
	}
	p.Layout = strings.NewReplacer("NEON X3D", title, "Project Neon X3D", "Neon", "X3D   /", "Trofeo Studio   /").Replace(p.Layout)
}
func bodyOnly(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "#") {
			lines = append(lines, l)
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(strings.Join(lines, "\n"), "\r", ""))
}
func upgrade(d *DB) bool {
	changed := false
	for i := range d.Profiles {
		p := &d.Profiles[i]
		if p.Other != nil {
			continue
		}
		changed = true
		cleanLegacy(p)
		if p.C == nil {
			p.C = Config{}
		}
		if p.C["orientation"] == "" {
			p.C["orientation"] = "portrait"
		}
		var base *Profile
		for _, b := range factory() {
			if b.ID == p.ID {
				base = &b
				break
			}
		}
		if base == nil {
			target := "landscape"
			if p.C["orientation"] == "landscape" {
				target = "portrait"
			}
			p.Other = &Variant{p.Layout, Config{"orientation": target}}
			for _, k := range []string{"layout", "tiles", "background_fit", "background_position", "background_offset_x", "background_offset_y"} {
				if v, ok := p.C[k]; ok {
					p.Other.C[k] = v
				}
			}
			continue
		}
		p.Other = base.Other
		if p.C["orientation"] != "landscape" {
			continue
		}
		// Repair an unmodified portrait template previously used in landscape.
		same := p.C["layout"] == base.C["layout"] && bodyOnly(p.Layout) == bodyOnly(base.Layout) && p.C["tiles"] == base.C["tiles"]
		alt := &Variant{base.Layout, Config{}}
		for k := range base.Other.C {
			if v, ok := base.C[k]; ok {
				alt.C[k] = v
			}
		}
		if same {
			p.Layout = base.Other.Layout
			if p.ID == "thermal" {
				p.C["tiles"] = base.Other.C["tiles"]
			}
		}
		p.Other = alt
	}
	if changed && d.Active != nil {
		cleanLegacy(d.Active)
	}
	return changed
}
func (p Profile) activeFile() string {
	old := parseConf(contents("trofeo.conf"))["layout"]
	if id, ok := strings.CutPrefix(p.ID, "user-legacy-"); ok && idRE.MatchString(id) && (old == "xs-"+id || old == "xs-x3d-"+id || (id == "neon" && old == "xs-neon-x3d")) {
		return "layouts/" + old + ".layout"
	}
	if old == "xs-x3d-"+p.ID || (p.ID == "neon" && old == "xs-neon-x3d") {
		return "layouts/" + old + ".layout"
	}
	return p.layoutFile()
}
