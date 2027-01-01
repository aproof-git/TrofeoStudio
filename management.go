package main

import (
	"crypto/rand"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode"
)

// IDs and ordering remain stable for migration, recovery and custom layouts.
func (d DB) visible() int {
	n := 0
	for _, p := range d.Profiles {
		if !d.Archived[p.ID] {
			n++
		}
	}
	return n
}
func (d DB) archiveValid() bool {
	if d.visible() == 0 || (d.Active != nil && d.Archived[d.Active.ID]) {
		return false
	}
	n := 0
	for _, p := range d.Profiles {
		if d.Archived[p.ID] {
			n++
		}
	}
	return n == len(d.Archived)
}

// These seven layouts are templates only. Never insert them into a new library.
func classicTemplates() []Profile {
	var out []Profile
	for _, item := range []struct{ id, name string }{
		{"apex", "Apex"}, {"focus", "Focus"}, {"mood-game", "Game"},
		{"mood-focus", "Studio"}, {"thermal", "Thermal"}, {"horizon", "Cooling"}, {"neon", "Neon"},
	} {
		base := factory()[0]
		base.Name = item.name
		base.ID = item.id
		base.Layout = templateText("pulse/" + item.id + ".layout")
		base.Other.Layout = templateText("pulse/" + item.id + ".wide.layout")
		for _, c := range []Config{base.C, base.Other.C} {
			c["background_fit"] = "contain"
			c["background_offset_y"] = "0"
			c["background"] = ""
		}
		out = append(out, base)
	}
	return out
}

// Legacy definitions are needed for exact comparison and reading old backups.
// Preserve the original ID of an active display in the live file mapping.
func migrateLibrary(d DB) (DB, bool) {
	start := 0
	if len(d.Profiles) > 0 && d.Profiles[0].ID == "atlas-"+gallery[0].ID {
		start = len(atlasDefaults())
	}
	old := factory()
	if len(d.Profiles) < start+len(old) {
		return d, false
	}
	for i, x := range old {
		if d.Profiles[start+i].ID != x.ID {
			return d, false
		}
	}
	out := slices.Clone(d.Profiles[:start])
	if start == 0 {
		out = atlasDefaults()
	}
	used := map[string]bool{}
	for _, p := range d.Profiles {
		used[p.ID] = true
	}
	d.Archived = maps.Clone(d.Archived)
	for i, base := range old {
		x := d.Profiles[start+i]
		active := d.Active != nil && d.Active.ID == x.ID
		if !active && !d.Archived[x.ID] && reflect.DeepEqual(x, base) {
			continue
		}
		id := "user-legacy-" + x.ID
		for used[id] {
			id = "user-" + rand.Text()[:16]
		}
		used[id] = true
		if d.Archived[x.ID] {
			delete(d.Archived, x.ID)
			d.Archived[id] = true
		}
		if active {
			a := *d.Active
			a.ID = id
			d.Active = &a
		}
		x.ID = id
		out = append(out, x)
	}
	d.Profiles = append(out, d.Profiles[start+len(old):]...)
	return d, true
}

func saveManaged(d DB) error {
	if !d.archiveValid() {
		return errors.New("profile.protected")
	}
	if err := checkpoint("profiles"); err != nil {
		return err
	}
	if err := trimPoints(); err != nil {
		return err
	}
	return save(d)
}
func manageProfile(mode string, req Profile) error {
	d := db
	d.Archived = maps.Clone(db.Archived)
	if d.Archived == nil {
		d.Archived = make(map[string]bool)
	}
	i := slices.IndexFunc(d.Profiles, func(p Profile) bool { return req.ID == p.ID })
	if i < 0 {
		return errors.New("profile.protected")
	}
	switch mode {
	case "archive":
		if d.Archived[req.ID] {
			return errors.New("profile.protected")
		}
		d.Archived[req.ID] = true
	case "restore":
		if !d.Archived[req.ID] {
			return errors.New("profile.protected")
		}
		delete(d.Archived, req.ID)
	case "rename":
		name := strings.TrimSpace(req.Name)
		if name == "" || len(name) > 120 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			return errors.New("profile.name")
		}
		if name == d.Profiles[i].Name {
			return nil
		}
		d.Profiles = slices.Clone(db.Profiles)
		d.Profiles[i].Name = name
	default:
		return errors.New("profile.protected")
	}
	return saveManaged(d)
}
