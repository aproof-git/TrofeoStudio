package main

import "testing"

func TestAutomaticDevices(t *testing.T) {
	data := []byte(`{"Children":[
 {"Text":"Package","SensorId":"/amdcpu/0/power/0","Value":"46 W"},
 {"Text":"DIMM #3","SensorId":"/ram/c","Value":"38 °C"},
 {"Text":"DIMM #1","SensorId":"/ram/a","Value":"36 °C"},
 {"Text":"Composite Temperature","SensorId":"/nvme/1/temperature/0","Value":"44 °C"},
 {"Text":"Critical Temperature","SensorId":"/nvme/0/temperature/2","Value":"90 °C"},
 {"Text":"Composite Temperature","SensorId":"/nvme/0/temperature/0","Value":"40 °C"},
 {"Text":"Fan #6","Value":"3340 RPM"}]}`)
	v, _, e := extract(data, Profile{})
	if e != nil || v["CPU_W"] != 46 || v["DIMM1"] != 36 || v["DIMM2"] != 38 || v["SSD1"] != 40 || v["SSD2"] != 44 || len(v) != 5 {
		t.Fatal(v, e)
	}
	v, _, e = extract(data, Profile{Bindings: map[string]string{"DIMM2": "/ram/a", "SSD1": "off", "SSD2": "/nvme/1/temperature/0"}})
	if e != nil || v["DIMM1"] != 38 || v["DIMM2"] != 36 || v["SSD2"] != 44 || len(v) != 4 {
		t.Fatal(v, e)
	}
}
func TestAutomaticLinuxReservation(t *testing.T) {
	data := []byte(`{"Children":[
 {"Text":"NVMe A","SensorId":"/hwmon/nvme/a/temp1_input","Value":"43 °C"},
 {"Text":"NVMe B","SensorId":"/hwmon/nvme/b/temp1_input","Value":"45 °C"},
 {"Text":"NVMe A2","SensorId":"/hwmon/nvme/a/temp2_input","Value":"65 °C"}]}`)
	v, _, e := extract(data, Profile{Bindings: map[string]string{"SSD1": "/hwmon/nvme/b/temp1_input"}})
	if e != nil || v["SSD1"] != 45 || v["SSD2"] != 43 {
		t.Fatal(v, e)
	}
}
