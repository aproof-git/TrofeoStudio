//go:build linux

package main

import "testing"

func TestApplyRetryPoints(t *testing.T) {
	fixture(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	count := func(n int) {
		t.Helper()
		ids, err := managedIDs()
		must(err)
		if len(ids) != n {
			t.Fatalf("expected %d backups, got %d", n, len(ids))
		}
	}
	must(checkpoint("apply"))
	must(checkpoint("apply"))
	count(1)
	must(write("trofeo.conf", contents("trofeo.conf")+"\n# external\n"))
	must(checkpoint("apply"))
	count(2)
	must(persist(db.Profiles[0], "apply"))
	must(persist(db.Profiles[0], "apply"))
	count(2)
	must(persist(db.Profiles[1], "apply"))
	count(3)
	must(checkpoint("manual"))
	must(checkpoint("manual"))
	count(5)
}
