//go:build linux

package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSystemRestore(t *testing.T) {
	fixture(t)
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(validateLibrary(db))
	must(persist(db.Profiles[8], "apply"))
	must(checkpoint("manual"))
	ids, e := managedIDs()
	must(e)
	id := ids[0]
	want := contents("trofeo.conf")
	must(persist(db.Profiles[1], "apply"))
	before, conf, layout := contents(dbfile), contents("trofeo.conf"), contents(db.Profiles[8].layoutFile())
	version := db.Version
	failure := errors.New("simulated failure")
	e = restoreWith(id, func(path, body string) error {
		if path == dbfile {
			return failure
		}
		return write(path, body)
	})
	if !errors.Is(e, failure) || contents(dbfile) != before || contents("trofeo.conf") != conf || contents(db.Profiles[8].layoutFile()) != layout || contents(journal) != "" {
		t.Fatal("rollback", e)
	}
	must(restorePoint(id))
	if db.Version != version+1 || !current() || contents("trofeo.conf") != want {
		t.Fatal("restore")
	}
	raw, e := json.Marshal(restoreJournal{Profiles: []byte(before), Conf: []byte(conf)})
	must(e)
	must(write(journal, string(raw)))
	must(write(dbfile, "!"))
	must(load())
	if contents(dbfile) != before || contents("trofeo.conf") != conf {
		t.Fatal("journal")
	}
}
func TestRecoveryLimits(t *testing.T) {
	fixture(t)
	if err := write(retentionFile, "3"); err != nil {
		t.Fatal(err)
	}
	if err := write(backupDir+"legacy.json", "keep"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if err := checkpoint("manual"); err != nil {
			t.Fatal(err)
		}
	}
	if err := trimPoints(); err != nil {
		t.Fatal(err)
	}
	ids, e := managedIDs()
	if e != nil || len(ids) != 3 || contents(backupDir+"legacy.json") != "keep" {
		t.Fatal(ids, e)
	}
	if _, e = loadSnapshot("../" + ids[0]); e == nil {
		t.Fatal("traversal")
	}
	n := backupDir + ids[0] + ".json"
	if e = write(n, strings.Replace(contents(n), "Duel", "Test", 1)); e != nil {
		t.Fatal(e)
	}
	if _, e = loadSnapshot(ids[0]); e == nil {
		t.Fatal("checksum")
	}
	d := db
	d.Profiles = append(d.Profiles, d.Profiles[0])
	if validateLibrary(d) == nil {
		t.Fatal("duplicate")
	}
	if h := health(db.Profiles[0], "unknown"); h.Provider != "off" || h.Config != "" {
		t.Fatal(h.Provider, h.Config)
	}
}
