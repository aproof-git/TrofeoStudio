package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type device struct {
	Text, ImageURL string
	Children       []node
}

var hwCache struct {
	sync.Mutex
	when time.Time
	b    []byte
}
var sysFile = regexp.MustCompile("^(temp|fan|power|freq)([0-9]+)_input$")

func hwmon(root string) []device {
	dirs, _ := filepath.Glob(filepath.Join(root, "hwmon*"))
	var devices []device
	for _, dir := range dirs {
		chip := strings.TrimSpace(contents(filepath.Join(dir, "name")))
		if chip == "" {
			continue
		}
		bus, e := filepath.EvalSymlinks(filepath.Join(dir, "device"))
		if e != nil {
			bus, _ = filepath.EvalSymlinks(dir)
			bus = filepath.Dir(filepath.Dir(bus))
			if bus == "." {
				bus = dir
			}
		}
		kind := "mainboard"
		switch chip {
		case "k10temp", "coretemp", "zenpower", "cpu_thermal":
			kind = "cpu"
		case "nvme", "drivetemp":
			kind = "hdd"
		case "amdgpu", "nouveau", "i915", "xe", "nvidia":
			kind = "gpu"
		case "jc42", "spd5118":
			kind = "memory"
		}
		label := chip + " · " + filepath.Base(bus)
		if m := strings.TrimSpace(contents(filepath.Join(dir, "device/model"))); m != "" {
			label += " · " + m
		}
		d := device{Text: label, ImageURL: kind}
		files, _ := filepath.Glob(filepath.Join(dir, "*_input"))
		for _, file := range files {
			key := filepath.Base(file)
			m := sysFile.FindStringSubmatch(key)
			if m == nil {
				continue
			}
			raw, e := strconv.ParseInt(strings.TrimSpace(contents(file)), 10, 64)
			if e != nil {
				continue
			}
			name := strings.TrimSpace(contents(strings.TrimSuffix(file, "_input") + "_label"))
			if name == "" {
				name = m[1] + m[2]
			}
			value := float64(raw)
			unit, typ := "°C", "Temperature"
			switch m[1] {
			case "temp":
				value /= 1000
				if value < -50 || value > 180 {
					continue
				}
				if kind == "cpu" {
					switch strings.ToLower(name) {
					case "tctl", "package id 0", "cpu_thermal":
						name = "Core (Tctl/Tdie)"
					case "tccd1":
						name = "CCD1 (Tdie)"
					}
				}
				if kind == "gpu" {
					switch strings.ToLower(name) {
					case "edge", "gpu core", "gpu":
						name = "GPU Core"
					case "junction", "hotspot":
						name = "GPU Hot Spot"
					case "mem", "memory":
						name = "GPU Memory Junction"
					}
				}
			case "power":
				value /= 1e6
				unit, typ = "W", "Power"
				if kind == "gpu" && m[2] == "1" {
					name = "GPU package"
				}
			case "freq":
				value /= 1e6
				unit, typ = "MHz", "Clock"
				if kind == "gpu" && m[2] == "1" {
					name = "GPU Core"
				}
			case "fan":
				unit, typ = "RPM", "Fan"
				if kind == "gpu" {
					name = "GPU Fan " + m[2]
				}
			}
			id := "/hwmon/" + chip + "/" + digest(bus)[:16] + "/" + key
			d.Children = append(d.Children, node{Text: name, Type: typ, Value: strconv.FormatFloat(value, 'f', 2, 64) + " " + unit, SensorId: id})
		}
		if len(d.Children) > 0 {
			devices = append(devices, d)
		}
	}
	return devices
}
func nvidia(out string) []device {
	var devs []device
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Split(line, ",")
		if len(f) != 5 {
			continue
		}
		bus := strings.TrimSpace(f[0])
		d := device{Text: "NVIDIA · " + bus, ImageURL: "gpu"}
		for i, name := range []string{"GPU Core", "GPU package", "GPU Core", "GPU Core"} {
			v, e := strconv.ParseFloat(strings.TrimSpace(f[i+1]), 64)
			if e != nil {
				continue
			}
			typ := []string{"Temperature", "Power", "Clock", "Load"}[i]
			unit := []string{"°C", "W", "MHz", "%"}[i]
			d.Children = append(d.Children, node{Text: name, SensorId: "/gpu-nvidia/" + bus + "/" + typ, Type: typ, Value: fmt.Sprintf("%.2f %s", v, unit)})
		}
		if len(d.Children) > 0 {
			devs = append(devs, d)
		}
	}
	return devs
}
func linuxRead() ([]byte, error) {
	hwCache.Lock()
	defer hwCache.Unlock()
	if time.Since(hwCache.when) < time.Second {
		return hwCache.b, nil
	}
	devs := hwmon("/sys/class/hwmon")
	if _, e := os.Stat("/proc/driver/nvidia/version"); e == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		out, e := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=pci.bus_id,temperature.gpu,power.draw,clocks.current.graphics,utilization.gpu", "--format=csv,noheader,nounits").Output()
		if e == nil {
			devs = append(devs, nvidia(string(out))...)
		}
	}
	b, e := json.Marshal(map[string]any{"Text": "Linux", "Children": devs})
	if e == nil {
		hwCache.b = b
		hwCache.when = time.Now()
	}
	return b, e
}
