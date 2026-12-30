package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSensorTypes(t *testing.T) {
	b := []byte(`{"Children":[{"Text":"Demo Board","Children":[{"Text":"Fans","Children":[{"Text":"Fan #1","Value":"1103 RPM"},{"Text":"Fan #2","Value":"873 RPM"},{"Text":"Fan #3","Value":"821 RPM"},{"Text":"Fan #6","Value":"3342 RPM"}]}]},{"Text":"Demo GPU","Children":[{"Text":"GPU Fan 1","Type":"Fan","Value":"0 RPM"},{"Text":"GPU Fan 2","Value":"0 RPM"},{"Text":"GPU Hot Spot","Value":"55,1 °C"},{"Text":"GPU Core","Value":"45 °C"},{"Text":"GPU Memory Junction","Value":"54 °C"}]},{"Text":"Core (Tctl/Tdie)","Value":"50,9 °C"},{"Text":"CCD1 (Tdie)","Value":"55 °C"},{"Text":"DIMM #1","Value":"40,8 °C"},{"Text":"DIMM #2","Value":"40,8 °C"},{"Text":"Thermal Sensor Critical High Limit","Value":"85 °C"},{"Text":"Device B","Children":[{"Text":"Composite Temperature","SensorId":"/b","Value":"45 °C"},{"Text":"Critical Temperature","Value":"87 °C"}]},{"Text":"Device A","Children":[{"Text":"Composite Temperature","SensorId":"/a","Value":"43 °C"}]}]}`)
	p := factory()[8]
	p.Bindings = map[string]string{"SSD1": "/a", "SSD2": "/b"}
	p.Top = "Fan #3"
	p.C["lhm_pump"] = "Fan #6"
	p.C["lhm_case_fan"] = "Fan #2"
	p.C["lhm_cpu_fan"] = "Fan #1"
	v, _, e := extract(b, p)
	if e != nil || len(v) != 16 || v["REAR"] != 873 || v["TOP"] != 821 || v["PUMP"] != 3342 || val(v, "GPU1") != "0" || val(v, "GPU_W") != "--" || val(v, "DELTA") != "10.1" || v["CPU"] != 50.9 || v["SSD2"] != 45 {
		t.Fatal(v, e)
	}
	a, _ := os.ReadFile("templates/horizon.layout")
	o, _ := os.ReadFile("templates/Horizon.json")
	var opt options
	if json.Unmarshal(o, &opt) != nil {
		t.Fatal()
	}
	m := values{"CPU": 75}
	peak(v, m)
	if m["CPU"] != 75 {
		t.Fatal()
	}
	s := draw(string(a), v, m, opt.WarnC, "OK 20:17:23")
	if strings.Contains(s, "@") || !strings.Contains(s, "PUMP 3342") {
		t.Fatal(s)
	}
	if !strings.Contains(draw(string(a), values{"CPU": 90}, m, opt.WarnC, "OK"), "#FF632D") {
		t.Fatal()
	}
	f, _ := os.CreateTemp(t.TempDir(), "log")
	defer f.Close()
	if row(f, v, time.Now(), "OK") != nil {
		t.Fatal()
	}
	data, _ := os.ReadFile(f.Name())
	if strings.Count(string(data), ";") != len(columns)+1 {
		t.Fatal()
	}
}

func TestOverrideAndAmbiguity(t *testing.T) {
	p := factory()[8]
	raw := []byte(`{"Children":[{"Text":"GPU Core","SensorId":"/gpu/a","Value":"46 °C"},{"Text":"GPU Core","SensorId":"/gpu/b","Value":"55 °C"},{"Text":"Coolant","SensorId":"/aio/t","Value":"27 °C"},{"Text":"Pump","SensorId":"/aio/f","Value":"2100 RPM"}]}`)
	v, l, e := extract(raw, p)
	if _, found := v["GPU"]; found || len(l) != 4 || e != nil {
		t.Fatal(v, l, e)
	}
	p.Bindings = map[string]string{"GPU": "/gpu/b", "PUMP": "/aio/f", "CPU": "/aio/f", "SSD1": "/aio/t"}
	v, _, _ = extract(raw, p)
	if v["GPU"] != 55 || v["PUMP"] != 2100 || v["SSD1"] != 27 || len(v) != 3 {
		t.Fatal(v)
	}
	p.Bindings["GPU"] = "off"
	v, _, _ = extract(raw, p)
	if _, found := v["GPU"]; found {
		t.Fatal(v)
	}
}

func TestDeltaLabel(t *testing.T) {
	for _, test := range []struct {
		hot, gpu float64
		want     string
	}{{61.1, 50, "11.1"}, {51.2, 41, "10.2"}, {55.1, 45.1, "10"}, {50, 50, "0"}, {49.99, 50, "0"}} {
		v := values{"DELTA": test.hot - test.gpu}
		if got := draw("@DELTA@ K / @MAXDELTA@ K", v, v, nil, ""); got != test.want+" K / "+test.want+" K" {
			t.Fatal(got)
		}
	}
	if val(nil, "DELTA") != "--" {
		t.Fatal("missing delta")
	}
}
