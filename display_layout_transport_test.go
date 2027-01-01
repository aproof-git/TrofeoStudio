package main

import (
	"strings"
	"testing"
)

func TestDisplayServiceEditedLayout(t *testing.T) {
	p := Profile{C: Config{}, Layout: strings.Repeat("text x=10 y=10 size=2 w=25 color=#FFFFFF text=\"Kühlung\"\n", 120), Bindings: map[string]string{"RAD": "Lüfter #1"}}
	req, err := serviceRequest("duel/portrait/24/420", p)
	if err != nil || len(req) <= 1024 {
		t.Fatal("expected long request", err)
	}
	got, ok := joinDisplayArgs(splitDisplayArgs(req))
	q, _, err := parseServiceRequest(got)
	if !ok || err != nil || q.Layout != p.Layout || q.Bindings["RAD"] != p.Bindings["RAD"] {
		t.Fatal("layout or sensor binding lost", err)
	}
}
