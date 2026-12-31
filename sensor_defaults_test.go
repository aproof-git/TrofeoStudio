//go:build linux

package main

import "testing"

func TestSensorDefaults(t *testing.T) {
	fixture(t)
	p := atlasDefaults()[0]
	p.C["lhm_cpu_fan"] = "Fan #1"
	p.Top = "Fan #3"
	p.Bindings = map[string]string{"PUMP": "fan6", "HOT": "off", "CPU_W": "package"}
	if err := persist(p, "global"); err != nil {
		t.Fatal(err)
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for _, draft := range db.Profiles {
		r := db.resolveSensors(draft)
		if r.Bindings["PUMP"] != "fan6" || r.Bindings["HOT"] != "off" || r.pins()["RAD"] != "Fan #1" || r.Top != "Fan #3" || len(draft.Bindings) != 0 {
			t.Fatal(draft.Name)
		}
	}
	q := atlasDefaults()[1]
	q.Bindings = map[string]string{"PUMP": "other", "HOT": "@auto"}
	q.C["lhm_cpu_fan"] = "Fan #2"
	if err := persist(q, "apply"); err != nil {
		t.Fatal(err)
	}
	a := db.Active
	if a.Bindings["PUMP"] != "other" || a.Bindings["HOT"] != "" || a.Bindings["CPU_W"] != "package" || a.pins()["RAD"] != "Fan #2" || db.Profiles[1].Bindings["HOT"] != "@auto" {
		t.Fatal(a.Bindings)
	}
	other := atlasDefaults()[2]
	other.C["lhm_url"] = "http://127.0.0.1:1234"
	if len(db.resolveSensors(other).Bindings) != 0 {
		t.Fatal("endpoint leak")
	}
	p.Bindings["CPU_W"] = "new"
	if err := persist(p, "global"); err != nil {
		t.Fatal(err)
	}
	if db.Active.Bindings["CPU_W"] != "package" || db.resolveSensors(db.Profiles[1]).Bindings["CPU_W"] != "new" {
		t.Fatal("snapshot")
	}
	if err := persist(db.Profiles[0], "clearGlobal"); err != nil {
		t.Fatal(err)
	}
	if len(db.Defaults) != 0 || db.resolveSensors(db.Profiles[1]).Bindings["PUMP"] != "other" {
		t.Fatal("lost override")
	}
}

func TestGlobalActivation(t *testing.T) {
	fixture(t)
	p := atlasDefaults()[0]
	p.C["lhm"] = "true"
	if err := persist(p, "global"); err != nil {
		t.Fatal(err)
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for _, draft := range db.Profiles {
		if db.resolveSensors(draft).C["lhm"] != "true" {
			t.Fatal(draft.Name)
		}
	}
	q := db.Profiles[1]
	if q.C["lhm"] != "false" {
		t.Fatal("modified original draft")
	}
	if err := persist(q, "apply"); err != nil || db.Active.C["lhm"] != "true" {
		t.Fatal("apply", err)
	}
	q.LocalActivation = true
	if err := persist(q, "save"); err != nil {
		t.Fatal(err)
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	if db.resolveSensors(db.Profiles[1]).C["lhm"] != "false" || db.resolveSensors(db.Profiles[2]).C["lhm"] != "true" || db.Active.C["lhm"] != "true" {
		t.Fatal("override or snapshot")
	}
	q.LocalActivation = false
	if err := persist(q, "save"); err != nil || db.resolveSensors(db.Profiles[1]).C["lhm"] != "true" {
		t.Fatal("inherit again", err)
	}
	other := atlasDefaults()[3]
	other.C["lhm_url"] = "http://127.0.0.1:1234"
	if db.resolveSensors(other).C["lhm"] != "false" {
		t.Fatal("endpoint leak")
	}
	if err := persist(p, "clearGlobal"); err != nil || db.resolveSensors(db.Profiles[1]).C["lhm"] != "false" {
		t.Fatal("clear", err)
	}
}
