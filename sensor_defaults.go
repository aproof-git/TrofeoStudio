package main

import "maps"

// Each endpoint has its own sensor IDs. Never modify a draft or an active snapshot.
type SensorDefaults struct {
	Bindings map[string]string
	Pins     map[string]string
}

var fanFields = map[string]string{"RAD": "lhm_cpu_fan", "REAR": "lhm_case_fan", "PUMP": "lhm_pump"}

func (d DB) resolveSensors(p Profile) Profile {
	def, shared := d.Defaults[p.C["lhm_url"]]
	local := p.pins()
	b := map[string]string{}
	for k, id := range def.Bindings {
		if local[k] == "" {
			b[k] = id
		}
	}
	for k, id := range p.Bindings {
		switch id {
		case "":
		case "@auto":
			delete(b, k)
		default:
			b[k] = id
		}
	}
	explicit := p.Bindings
	p.Bindings = b
	p.C = maps.Clone(p.C)
	// Old drafts contain lhm=false even when the user never edited them.
	// Only an explicit local override opts out of a shared sensor source.
	if shared && !p.LocalActivation && p.C != nil {
		p.C["lhm"] = "true"
	}
	for k, field := range fanFields {
		if explicit[k] == "" && local[k] == "" && def.Pins[k] != "" {
			p.C[field] = def.Pins[k]
		}
	}
	if explicit["TOP"] == "" && p.Top == "" {
		p.Top = def.Pins["TOP"]
	}
	return p
}

func (d *DB) promote(p Profile) Profile {
	resolved := d.resolveSensors(p)
	d.Defaults = maps.Clone(d.Defaults)
	if d.Defaults == nil {
		d.Defaults = map[string]SensorDefaults{}
	}
	d.Defaults[p.C["lhm_url"]] = SensorDefaults{resolved.Bindings, resolved.pins()}
	p.Bindings = map[string]string{}
	p.C = maps.Clone(p.C)
	for _, field := range fanFields {
		delete(p.C, field)
	}
	p.Top = ""
	p.LocalActivation = false
	p.C["lhm"] = "true"
	return p
}
