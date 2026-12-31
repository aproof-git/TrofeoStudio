//go:build linux

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T) {
	oldOffline := offline
	offline = true
	t.Cleanup(func() { offline = oldOffline })
	t.Chdir(t.TempDir())
	db = DB{}
	reset()
	if e := load(); e != nil {
		t.Fatal(e)
	}
}
func TestImported(t *testing.T) {
	fixture(t)
	if len(db.Profiles) != 13 || len(classicTemplates()) != 7 || len(schema.Fields) != 389 || len(schema.Layouts) != 72 || len(builtins()) != 94 {
		t.Fatal("count")
	}
	if factory()[7].C["tiles_opacity"] != "40" || factory()[7].C["background"] != "" || !strings.Contains(factory()[8].Layout, "Sensoren @STATUS@") {
		t.Fatal("8/9")
	}
	before := contents("trofeo.conf")
	for _, p := range db.Profiles {
		if p.Log || p.C["perf_log"] != "false" || p.C["lhm"] != "false" || p.C["background"] != "" || p.C["weather_city"] != "" || p.pins()["RAD"] != "" {
			t.Fatal(p.Name)
		}
		if e := persist(p, "apply"); e != nil {
			t.Fatal(p.Name, e)
		}
		if !current() || !strings.Contains(contents("trofeo.conf"), "perf_log = false") {
			t.Fatal(p.Name)
		}
		if p.C["layout"] == "custom" && strings.Contains(contents(p.layoutFile()), "@") {
			t.Fatal("Token", p.Name)
		}
		if e := load(); e != nil || db.Active == nil || db.Active.ID != p.ID {
			t.Fatal(p.Name, e)
		}
		t.Log(p.Name, p.C["background"], "OK")
	}
	old, _ := filepath.Glob(data + "Backup/*.conf")
	if len(old) != 13 || contents(old[0]) != before {
		t.Fatal("backup")
	}
	p := db.Profiles[0]
	for k, l := range builtins() {
		p.Layout = l
		if e := validate(p); e != nil {
			t.Error(k, e)
		}
	}
	logs, _ := filepath.Glob(data + "Logs/*.csv")
	if len(logs) > 0 {
		t.Fatal("unexpected CSV")
	}
}
func TestLoggingAndOffline(t *testing.T) {
	fixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/data.json" {
			t.Error("url")
		}
		io.WriteString(w, `{"Children":[{"Text":"Board","Children":[{"Text":"Fan #6","Value":"3342 RPM"},{"Text":"Fan #3","Value":"821 RPM"}]},{"Text":"Core (Tctl/Tdie)","Value":"53,5 °C"},{"Text":"GPU A","Children":[{"Text":"GPU Fan 1","Value":"0 RPM"},{"Text":"GPU Core","Value":"2595 MHz"},{"Text":"GPU Core","Value":"47 °C"}]}]}`)
	}))
	defer srv.Close()
	for i, p := range db.Profiles {
		p.C["lhm_url"] = srv.URL
		p.C["lhm"] = "true"
		p.Top = "Fan #3"
		for _, on := range []bool{false, true} {
			p.Log = on
			if e := persist(p, "apply"); e != nil {
				t.Fatal(e)
			}
			if e := update(); e != nil {
				t.Fatal(e)
			}
			list, _ := filepath.Glob(data + "Logs/*.csv")
			if !on {
				if len(list) != i {
					t.Fatal("log disabled")
				}
				continue
			}
			if len(list) != i+1 || status != "TEILWEISE" || val(live, "GPU1") != "0" || live["GPU_MHZ"] != 2595 || high["GPU"] != 47 || live["TOP"] != 821 || !strings.Contains(contents(logfile), "53,5") {
				t.Fatal("mapping", live, status)
			}
		}
	}
	srv.Close()
	if e := update(); e != nil || status != "LHM OFF" || len(live) != 0 || high["GPU"] != 47 || !strings.Contains(contents(logfile), "LHM OFF") {
		t.Fatal(status, e)
	}
	write("trofeo.conf", "layout = tiles")
	if update() == nil || db.Active != nil {
		t.Fatal("external conf")
	}
}
func TestRejectInvalid(t *testing.T) {
	fixture(t)
	initial := contents("trofeo.conf")
	for _, tc := range [][2]string{{"lhm_url", "http://example.org:8085"}, {"performance_max_fps", "31"}, {"background", "BG/../trofeo.conf"}, {"orientation", "xx"}, {"weather_city", "a\nlayout=bad"}, {"layout", "invalid"}} {
		p := factory()[0]
		p.C[tc[0]] = tc[1]
		if persist(p, "apply") == nil {
			t.Fatal(tc)
		}
	}
	for _, l := range []string{"text x=-101", "bar value=unknown", "text text=\"@UNKNOWN@\"", "image file=\"BG/no.jpg\"", "bar max=0 min=1", "rect color=#nnnnnn", "text text=\"unclosed"} {
		p := factory()[0]
		p.Layout = l
		if validate(p) == nil {
			t.Fatal(l)
		}
	}
	p := factory()[7]
	p.C["tiles"] += ",cpu"
	if validate(p) == nil {
		t.Fatal("17 tiles")
	}
	if contents("trofeo.conf") != initial {
		t.Fatal("changed")
	}
}
func TestLocalOnly(t *testing.T) {
	fixture(t)
	h := handler("127.0.0.1:1234", "/test/")
	for _, x := range []struct {
		host, origin, path string
		code               int
	}{{"bad", "bad", "/test/api/state", 404}, {"127.0.0.1:1234", "bad", "/test/api/state", 403}, {"127.0.0.1:1234", "http://127.0.0.1:1234", "/api/state", 404}, {"127.0.0.1:1234", "http://127.0.0.1:1234", "/test/api/state", 200}, {"127.0.0.1:1234", "http://127.0.0.1:1234", "/test/api/save", 400}} {
		body, _ := json.Marshal(Request{Version: -1})
		r := httptest.NewRequest("POST", fmt.Sprintf("http://%s%s", x.host, x.path), bytes.NewReader(body))
		r.Header.Set("X-Studio", "1")
		r.Header.Set("Origin", x.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.code {
			t.Fatal(w.Code, x)
		}
	}
	if slices.Contains(library(), "trofeo.conf") {
		t.Fatal("escape")
	}
}
func TestOptionalHotspot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"Text":"CPU Package","Value":"46 °C"}`)
	}))
	defer srv.Close()
	p := factory()[8]
	p.C["lhm"] = "true"
	p.C["lhm_url"] = srv.URL
	for _, k := range columns[:16] {
		if k != "CPU" && k != "DELTA" {
			p.Bindings[k] = "off"
		}
	}
	if _, status := measure(p); status != "OK" {
		t.Fatal(status)
	}
	delete(p.Bindings, "HOT")
	if _, status := measure(p); status != "TEILWEISE" {
		t.Fatal(status)
	}
}
