package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// AMD hwmon and DRM expose different parts of a single GPU's telemetry.
// Keep the PCI device in the ID so readings from another GPU cannot fill gaps.
func radeonMetrics(dir, prefix string, d *device) {
	has := func(id string) bool {
		for _, n := range d.Children {
			if n.SensorId == prefix+id {
				return true
			}
		}
		return false
	}
	add := func(file, key, name, kind, unit string, scale float64) {
		raw, e := strconv.ParseUint(strings.TrimSpace(contents(filepath.Join(dir, file))), 10, 64)
		if e != nil || raw > 1<<60 || unit == "%" && raw > 100 {
			return
		}
		d.Children = append(d.Children, node{Text: name, Type: kind, Value: fmt.Sprintf("%.2f %s", float64(raw)/scale, unit), SensorId: prefix + key})
	}
	if !has("power1_input") {
		add("power1_average", "power1_input", "GPU package", "Power", "W", 1e6)
	}
	add("device/gpu_busy_percent", "busy", "GPU Core", "Load", "%", 1)
	add("device/mem_info_vram_used", "vram_used", "GPU Memory Used", "Data", "MiB", 1<<20)
	add("device/mem_info_vram_total", "vram_total", "GPU Memory Total", "Data", "MiB", 1<<20)
	for _, clock := range [][3]string{{"freq1_input", "pp_dpm_sclk", "GPU Core"}, {"freq2_input", "pp_dpm_mclk", "GPU Memory"}} {
		if has(clock[0]) {
			continue
		}
		for _, line := range strings.Split(contents(filepath.Join(dir, "device", clock[1])), "\n") {
			f := strings.Fields(strings.ToLower(line))
			if len(f) < 3 || f[len(f)-1] != "*" || !strings.HasSuffix(f[1], "mhz") {
				continue
			}
			mhz, e := strconv.ParseUint(strings.TrimSuffix(f[1], "mhz"), 10, 32)
			if e == nil {
				d.Children = append(d.Children, node{Text: clock[2], Type: "Clock", Value: fmt.Sprintf("%d MHz", mhz), SensorId: prefix + clock[0]})
				break
			}
		}
	}
}

func coreClocks(root string) device {
	d := device{Text: "CPU · cpufreq", ImageURL: "cpu"}
	paths, _ := filepath.Glob(filepath.Join(root, "policy*", "scaling_cur_freq"))
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		khz, e := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 32)
		if e != nil || khz == 0 {
			continue
		}
		policy := filepath.Base(filepath.Dir(p))
		d.Children = append(d.Children, node{Text: "CPU " + policy, Type: "Clock", SensorId: "/cpu/cpufreq/" + policy, Value: fmt.Sprintf("%.1f MHz", float64(khz)/1000)})
	}
	return d
}
