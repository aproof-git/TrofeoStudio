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
					case "package id 0":
						name = "CPU Package"
					case "tctl", "cpu_thermal":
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
				if chip == "amdgpu" && m[2] == "2" {
					name = "GPU Memory"
				}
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
		if chip == "amdgpu" {
			radeonMetrics(dir, "/hwmon/amdgpu/"+digest(bus)[:16]+"/", &d)
		}
		if len(d.Children) > 0 {
			devices = append(devices, d)
		}
	}
	return devices
}

var nvRead func() []device

func gpuSample(bus string, data []float64) device {
	bus = strings.ToUpper(bus)
	d := device{Text: "NVIDIA · " + bus, ImageURL: "gpu"}
	for i, a := range [][4]string{
		{"GPU Core", "Temperature", "°C", "Temperature"}, {"GPU package", "Power", "W", "Power"},
		{"GPU Core", "Clock", "MHz", "Clock"}, {"GPU Core", "Load", "%", "Load"},
		{"GPU Memory Used", "Data", "MiB", "Used"}, {"GPU Memory Total", "Data", "MiB", "Total"},
		{"GPU Fan 1", "Fan", "RPM", "Fan1"}, {"GPU Fan 2", "Fan", "RPM", "Fan2"},
		{"GPU Fan 1 Duty", "Control", "%", "Duty1"}, {"GPU Fan 2 Duty", "Control", "%", "Duty2"},
	} {
		if i < len(data) && data[i] >= 0 && data[i] < 1e9 {
			d.Children = append(d.Children, node{Text: a[0], Type: a[1], Value: fmt.Sprintf("%.2f %s", data[i], a[2]), SensorId: "/gpu-nvidia/" + bus + "/" + a[3]})
		}
	}
	return d
}
func nvidia(out string) []device {
	var ds []device
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Split(line, ",")
		if len(f) != 5 && len(f) != 7 {
			continue
		}
		var vals []float64
		for _, field := range f[1:] {
			v, e := strconv.ParseFloat(strings.TrimSpace(field), 64)
			if e != nil {
				v = -1
			}
			vals = append(vals, v)
		}
		d := gpuSample(strings.TrimSpace(f[0]), vals)
		if len(d.Children) > 0 {
			ds = append(ds, d)
		}
	}
	return ds
}

type energySample struct {
	last uint64
	at   time.Time
}

func (s *energySample) watts(now time.Time, cur, limit uint64) (float64, bool) {
	prev, dt := s.last, now.Sub(s.at).Seconds()
	first := s.at.IsZero()
	s.last, s.at = cur, now
	if first || dt <= 0 || dt > 60 {
		return 0, false
	}
	delta := cur - prev
	if cur < prev {
		if limit <= prev {
			return 0, false
		}
		delta = limit - prev + cur
	}
	w := float64(delta) / 1e6 / dt
	return w, w <= 3000
}

var powerSample energySample
var lastTotal, lastIdle uint64

func cpuRead() (device, string) {
	d := device{Text: "CPU · Linux", ImageURL: "cpu"}
	f := strings.Fields(strings.SplitN(contents("/proc/stat"), "\n", 2)[0])
	if len(f) >= 9 && f[0] == "cpu" {
		var total, idle uint64
		for i, v := range f[1:9] {
			n, _ := strconv.ParseUint(v, 10, 64)
			total += n
			if i == 3 || i == 4 {
				idle += n
			}
		}
		if total > lastTotal && lastTotal > 0 && idle >= lastIdle && idle-lastIdle <= total-lastTotal {
			load := 100 * (1 - float64(idle-lastIdle)/float64(total-lastTotal))
			d.Children = append(d.Children, node{Text: "CPU Total", Type: "Load", Value: fmt.Sprintf("%.1f %%", load), SensorId: "/cpu/total"})
		}
		lastTotal, lastIdle = total, idle
	}
	const root = "/sys/class/powercap/intel-rapl:0/"
	if strings.TrimSpace(contents(root+"name")) != "package-0" {
		return d, "RAPL · kein package-0"
	}
	raw, err := os.ReadFile(root + "energy_uj")
	if os.IsPermission(err) {
		const file = "/run/trofeo-power/watts"
		if st, e := os.Stat(file); e == nil && time.Since(st.ModTime()) < 4*time.Second {
			if w, e := strconv.ParseFloat(strings.TrimSpace(contents(file)), 64); e == nil && w >= 0 && w <= 3000 {
				d.Children = append(d.Children, node{Text: "CPU Package", Type: "Power", Value: fmt.Sprintf("%.2f W", w), SensorId: "/cpu/rapl/package-0"})
				return d, "RAPL · Dienst aktiv"
			}
		}
		return d, "RAPL · Zugriff fehlt (siehe Linux.md)"
	}
	cur, e := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil || e != nil {
		return d, "RAPL · Messwert fehlt"
	}
	limit, _ := strconv.ParseUint(strings.TrimSpace(contents(root+"max_energy_range_uj")), 10, 64)
	if w, ok := powerSample.watts(time.Now(), cur, limit); ok {
		d.Children = append(d.Children, node{Text: "CPU Package", Type: "Power", Value: fmt.Sprintf("%.2f W", w), SensorId: "/cpu/rapl/package-0"})
		return d, "RAPL · aktiv"
	}
	return d, "RAPL · warte auf zweite Messung"
}
func linuxRead() ([]byte, error) {
	hwCache.Lock()
	defer hwCache.Unlock()
	if time.Since(hwCache.when) < time.Second {
		return hwCache.b, nil
	}
	devs := hwmon("/sys/class/hwmon")
	clocks := coreClocks("/sys/devices/system/cpu/cpufreq")
	if len(clocks.Children) > 0 {
		devs = append(devs, clocks)
	}
	cpu, info := cpuRead()
	if len(cpu.Children) > 0 {
		devs = append(devs, cpu)
	}
	var gpu []device
	if nvRead != nil {
		gpu = nvRead()
	}
	if len(gpu) > 0 {
		devs = append(devs, gpu...)
		info += " · NVML"
	} else if _, e := os.Stat("/proc/driver/nvidia/version"); e == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		out, e := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=pci.bus_id,temperature.gpu,power.draw,clocks.current.graphics,utilization.gpu,memory.used,memory.total", "--format=csv,noheader,nounits").Output()
		if e == nil {
			info += " · nvidia-smi"
			devs = append(devs, nvidia(string(out))...)
		}
	}
	b, e := json.Marshal(map[string]any{"Text": "Linux", "Children": devs, "Info": info})
	if e == nil {
		hwCache.b = b
		hwCache.when = time.Now()
	}
	return b, e
}
