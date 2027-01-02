package main

import (
	"reflect"
	"testing"
)

func TestRefreshAppliedDisplay(t *testing.T) {
	for _, id := range []string{"apex", "classic", "duel", "canopy"} {
		for _, orientation := range []string{"landscape", "portrait"} {
			p := Profile{Layout: "text x=10 y=20 text=Custom", Top: "Fan #3", C: Config{"flip": "true", "lhm": "false"}, Bindings: map[string]string{"pump": "Fan #6"}}
			mode := id + "/" + orientation
			req, e := serviceRequest(mode+"/30/422", p)
			if e != nil {
				t.Fatal(e)
			}
			got, next, e := refreshDisplayOptions(req, "current/keep/24/420")
			if e != nil || next != mode+"/24/420" || got.Layout != p.Layout || got.Top != p.Top || got.C["flip"] != "true" || !reflect.DeepEqual(got.Bindings, p.Bindings) {
				t.Fatal(next, got, e)
			}
			updated, e := serviceRequest(next, got)
			want, _ := serviceRequest(mode+"/24/420", p)
			if e != nil || updated != want {
				t.Fatal("unexpected output changes")
			}
			for _, bad := range []string{"current/keep/0/420", "current/keep/30/444", "current/portrait/24/420", "current/keep"} {
				if _, _, e := refreshDisplayOptions(req, bad); e == nil {
					t.Fatal(bad)
				}
			}
		}
	}
	for _, bad := range []string{"", "off", "invalid"} {
		if _, _, e := refreshDisplayOptions(bad, "current/keep/30/422"); e == nil {
			t.Fatal("unexpected fallback", bad)
		}
	}
}
