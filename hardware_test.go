package main

import (
	"encoding/json"
	"testing"
)

func TestDesktopIntelRadeon(t *testing.T) {
	raw := []byte(`{"Children":[
 {"SensorId":"/intelcpu/0/temperature/0","Text":"CPU Package","Value":"58 °C"},
 {"SensorId":"/intelcpu/0/power/0","Text":"CPU Package","Value":"71.2 W"},
 {"SensorId":"/intelcpu/0/load/0","Text":"CPU Total","Value":"18 %"},
 {"SensorId":"/intelcpu/0/temperature/1","Text":"P-Core #1","Value":"56 °C"},
 {"SensorId":"/intelcpu/0/temperature/2","Text":"E-Core #2","Value":"48 °C"},
 {"SensorId":"/intelcpu/0/temperature/3","Text":"P-Core #1 Distance to TjMax","Value":"89 °C"},
 {"SensorId":"/intelcpu/0/clock/1","Text":"P-Core #1","Value":"5,2 GHz"},
 {"SensorId":"/gpu-amd/0/temperature/0","Text":"GPU Core","Value":"59 °C"},
 {"SensorId":"/gpu-amd/0/temperature/1","Text":"GPU Memory","Value":"65 °C"},
 {"SensorId":"/gpu-amd/0/temperature/7","Text":"GPU Hot Spot","Value":"78 °C"},
 {"SensorId":"/gpu-amd/0/power/3","Text":"GPU Package","Value":"141 W"},
 {"SensorId":"/gpu-amd/0/power/1","Text":"GPU PPT","Value":"109 W"},
 {"SensorId":"/gpu-amd/0/clock/2","Text":"GPU Memory","Value":"2230 MHz"},
 {"SensorId":"/gpu-amd/0/data/0","Text":"GPU Memory Used","Value":"2.5 GiB"},
 {"SensorId":"/gpu-amd/0/fan/0","Text":"GPU Fan","Value":"0 RPM"},
 {"SensorId":"/gpu-amd/0/control/0","Text":"GPU Fan","Value":"30 %"}]}`)
	v, _, err := extract(raw, Profile{})
	if err != nil {
		t.Fatal(err)
	}
	for k, w := range (values{"CPU": 58, "CPU_W": 71.2, "CPU_LOAD": 18, "CPU_MAX": 56, "CPU_MHZ": 5200, "GPU": 59, "HOT": 78, "DELTA": 19, "GPU_W": 141, "GPU_PPT_W": 109, "VRAM": 65, "GPU_MEM_MHZ": 2230, "VRAM_USED": 2560, "GPU1": 0}) {
		if x, ok := v[k]; !ok || x != w {
			t.Errorf("%s %v", k, v)
		}
	}
}
func TestMixedGPU(t *testing.T) {
	raw, _ := json.Marshal(node{Children: []node{
		{SensorId: "/gpu-amd/0/temperature/0", Text: "GPU Core", Value: "51 °C"},
		{SensorId: "/gpu-amd/0/temperature/7", Text: "GPU Hot Spot", Value: "66 °C"},
		{SensorId: "/gpu-nvidia/1/temperature/0", Text: "GPU Core", Value: "34 °C"},
		{SensorId: "/gpu-nvidia/1/fan/0", Text: "GPU Fan 1", Value: "1250 RPM"},
	}})
	v, _, _ := extract(raw, Profile{Bindings: map[string]string{"GPU": "/gpu-amd/0/temperature/0"}})
	if v["GPU"] != 51 || v["DELTA"] != 15 || val(v, "GPU1") != "--" {
		t.Fatal(v)
	}
}

func TestExplicitDifferentCards(t *testing.T) {
	raw := []byte(`{"Children":[
 {"SensorId":"/gpu-amd/0/temperature/0","Text":"GPU Core","Value":"55 °C"},
 {"SensorId":"/gpu-nvidia/1/temperature/1","Text":"GPU Hot Spot","Value":"71 °C"},
 {"SensorId":"/intelcpu/0/power/0","Text":"Package","Value":"39 W"},
 {"SensorId":"/other/power/0","Text":"Package","Value":"58 W"}]}`)
	v, _, err := extract(raw, Profile{Bindings: map[string]string{"GPU": "/gpu-amd/0/temperature/0", "HOT": "/gpu-nvidia/1/temperature/1"}})
	if _, ok := v["DELTA"]; ok || err != nil || v["GPU"] != 55 || v["HOT"] != 71 || v["CPU_W"] != 39 {
		t.Fatal(v, err)
	}
}
