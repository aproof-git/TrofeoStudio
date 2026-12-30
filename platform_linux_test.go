package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeSensors(t *testing.T) {
	root := t.TempDir()
	for _, s := range [][3]string{{"k10temp", "temp1", "53500"}, {"it8696", "fan6", "3358"}, {"it8696", "fan1", "0"}, {"nvme", "temp1", "47000"}, {"amdgpu", "temp2", "67000"}} {
		dir := filepath.Join(root, "hwmon"+s[0])
		os.MkdirAll(dir, 0700)
		write(filepath.Join(dir, "name"), s[0])
		write(filepath.Join(dir, s[1]+"_input"), s[2])
		if s[0] == "k10temp" {
			write(filepath.Join(dir, s[1]+"_label"), "Tctl")
		}
		if s[0] == "amdgpu" {
			write(filepath.Join(dir, s[1]+"_label"), "junction")
		}
	}
	devs := append(hwmon(root), nvidia("0000:01:00.0, 46, 75.1, 2595, 70")...)
	b, _ := json.Marshal(map[string]any{"Children": devs})
	p := factory()[8]
	p.C["lhm_pump"] = "fan6"
	p.C["lhm_cpu_fan"] = "fan1"
	v, list, e := extract(b, p)
	if e != nil || len(list) != 9 || v["CPU"] != 53.5 || val(v, "GPU") != "--" || v["PUMP"] != 3358 || val(v, "RAD") != "0" || val(v, "HOT") != "--" {
		t.Fatalf("%v %v %v", v, list, e)
	}
}
func TestLinuxBridge(t *testing.T) {
	fixture(t)
	old := bridgeURL
	defer func() { bridgeURL = old }()
	bridgeURL = "http://127.0.0.1:1234/test-id/data.json"
	p := factory()[0]
	p.C["lhm_url"] = "hwmon"
	p.C["lhm"] = "true"
	if e := validate(p); e != nil || !strings.Contains(p.conf(), bridgeURL) {
		t.Fatal(e)
	}
	h := handler("127.0.0.1:1234", "/editor/")
	for _, tc := range []struct {
		path string
		want int
	}{{bridgeURL, 200}, {"http://127.0.0.1:1234/data.json", 404}, {"http://example.org/test-id/data.json", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.want {
			t.Fatal(w.Code)
		}
	}
}
func TestLinuxLockAndAutostart(t *testing.T) {
	t.Chdir(t.TempDir())
	closeOne, ok := once()
	if !ok {
		t.Fatal("lock")
	}
	defer closeOne()
	if release, ok := once(); ok {
		release()
		t.Fatal("duplicate instance")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	savedPath, savedWork := studioPath, workPath
	defer func() { studioPath, workPath = savedPath, savedWork }()
	studioPath = "/opt/Test Studio/100%"
	workPath = "/tmp/Desktop Data"
	if startupState() != "off" {
		t.Fatal("expected no startup entry")
	}
	if e := login(true); e != nil {
		t.Fatal(e)
	}
	n := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "autostart/trofeo-studio.desktop")
	if startupState() != "on" {
		t.Fatal("startup path")
	}
	workPath += "X"
	if startupState() != "mismatch" {
		t.Fatal("wrong directory")
	}
	workPath = savedWork
	if !strings.Contains(contents(n), `Exec="/opt/Test Studio/100%%" --silent --data-dir "/tmp/Desktop Data"`) {
		t.Fatal(contents(n))
	}
	if e := login(false); e != nil || contents(n) != "" {
		t.Fatal(e)
	}
}
func TestLinuxDriverLifecycle(t *testing.T) {
	fixture(t)
	backup, hash, work := driver, driverHash, workPath
	defer func() { driver, driverHash, workPath = backup, hash, work }()
	workPath, _ = os.Getwd()
	driver = filepath.Join(workPath, "trofeo_lcd")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\nexec sleep 30\n"
	if e := os.WriteFile(driver, []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	driverHash = "bad"
	if linuxVerify() == nil {
		t.Fatal("mismatch")
	}
	driverHash = digest(script)
	if e := linuxVerify(); e != nil {
		t.Fatal(e)
	}
	offline = false
	if e := startDriver(); e != nil {
		t.Fatal(e)
	}
	defer linuxStop()
	until := time.Now().Add(2 * time.Second)
	for !strings.Contains(contents("args"), "trofeo.conf") && time.Now().Before(until) {
		time.Sleep(10 * time.Millisecond)
	}
	if !running() || !strings.Contains(contents("args"), "--config") {
		t.Fatal("start")
	}
	if force, err := stopRenderer(false); force || err != nil || running() {
		t.Fatal("stop renderer", force, err)
	}
	if force, err := stopRenderer(false); force || err != nil {
		t.Fatal("repeat stop", err)
	}
	if err := startDriver(); err != nil || !running() {
		t.Fatal("restart", err)
	}
	linuxStop()
	if running() {
		t.Fatal("stop")
	}
}

func TestNvChannels(t *testing.T) {
	d := gpuSample("00000000:01:00.0", []float64{52.3, 42.9, 285, 37, 890, 16376, 0, 1310, 0, 32})
	b, _ := json.Marshal(d)
	v, _, err := extract(b, Profile{})
	if err != nil || val(v, "GPU1") != "0" || v["GPU2"] != 1310 || v["VRAM_USED"] != 890 || v["VRAM_TOTAL"] != 16376 || v["GPU_LOAD"] != 37 || val(v, "VRAM") != "--" {
		t.Fatal(v, err)
	}
	if d.Children[0].SensorId != "/gpu-nvidia/00000000:01:00.0/Temperature" {
		t.Fatal(d)
	}
}
func TestPowerDelta(t *testing.T) {
	var p energySample
	now := time.Now()
	if _, ok := p.watts(now, 98000000, 100000000); ok {
		t.Fatal("first sample")
	}
	if w, ok := p.watts(now.Add(time.Second), 40000000, 100000000); !ok || w != 42 {
		t.Fatal(w, ok)
	}
	if _, ok := p.watts(now.Add(2*time.Second), 1, 0); ok {
		t.Fatal("reset")
	}
}

func TestCoretempRadeon(t *testing.T) {
	root := t.TempDir()
	for path, s := range map[string]string{
		"hwmon0/name": "coretemp", "hwmon0/temp1_input": "61000", "hwmon0/temp1_label": "Package id 0",
		"hwmon0/temp2_label": "Core 1", "hwmon0/temp2_input": "56000",
		"hwmon1/name": "amdgpu", "hwmon1/temp1_input": "60000", "hwmon1/temp1_label": "edge",
		"hwmon1/temp2_input": "80000", "hwmon1/temp2_label": "junction",
		"hwmon1/temp3_input": "68000", "hwmon1/temp3_label": "mem", "hwmon1/power1_average": "132500000",
		"hwmon1/device/gpu_busy_percent": "95", "hwmon1/device/mem_info_vram_used": "1073741824",
		"hwmon1/device/mem_info_vram_total": "8589934592", "hwmon1/fan1_input": "830",
		"hwmon1/device/pp_dpm_sclk": "0: 40Mhz\n1: 2305Mhz *", "hwmon1/freq2_input": "2200000000",
		"policy0/scaling_cur_freq": "4800000",
	} {
		f := filepath.Join(root, path)
		if e := os.MkdirAll(filepath.Dir(f), 0700); e != nil {
			t.Fatal(e)
		}
		if e := write(f, s); e != nil {
			t.Fatal(e)
		}
	}
	raw, _ := json.Marshal(map[string]any{"Children": append(hwmon(root), coreClocks(root))})
	v, _, e := extract(raw, Profile{})
	if e != nil {
		t.Fatal(e)
	}
	for k, w := range (values{"CPU": 61, "CPU_MAX": 56, "CPU_MHZ": 4800, "GPU": 60, "HOT": 80, "VRAM": 68, "GPU_W": 132.5, "GPU_LOAD": 95, "GPU_MHZ": 2305, "GPU_MEM_MHZ": 2200, "VRAM_USED": 1024, "VRAM_TOTAL": 8192, "GPU1": 830}) {
		if v[k] != w {
			t.Errorf("%s: %v", k, v)
		}
	}
}
