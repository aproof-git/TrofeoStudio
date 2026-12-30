package main

import "strings"

func gpuKey(id string) string {
	parts := strings.Split(strings.TrimPrefix(id, "/"), "/")
	if len(parts) >= 3 && strings.HasPrefix(parts[0], "gpu-") {
		return "/" + strings.Join(parts[:2], "/") + "/"
	}
	if len(parts) >= 4 && parts[0] == "hwmon" {
		switch parts[1] {
		case "amdgpu", "nvidia", "nouveau", "xe", "i915":
			return "/" + strings.Join(parts[:3], "/") + "/"
		}
	}
	return ""
}
func gpuField(k string) bool {
	return strings.HasPrefix(k, "GPU") || strings.HasPrefix(k, "VRAM") || k == "HOT"
}

// For hybrid Intel CPUs preserve distinct P/E core labels in the chooser.
// Only actual core measurements take part in the maximum.
func coreExtrema(list []reading, v values, p Profile) {
	for _, k := range []string{"CPU_MAX", "CPU_MHZ"} {
		if p.Bindings[k] != "" {
			continue
		}
		best := -1
		for i, r := range list {
			if r.Unit != unitFor(k) {
				continue
			}
			name := strings.ToLower(r.Name)
			isCore := strings.HasPrefix(r.ID, "/cpu/cpufreq/") ||
				strings.HasPrefix(r.ID, "/hwmon/coretemp/") && strings.HasPrefix(name, "core ") ||
				strings.HasPrefix(r.ID, "/intelcpu/") && (name == "core max" || strings.HasPrefix(name, "cpu core #") || strings.HasPrefix(name, "core #") || strings.HasPrefix(name, "p-core #") || strings.HasPrefix(name, "e-core #"))
			if !isCore || strings.Contains(name, "tjmax") || strings.Contains(name, "distance") || strings.Contains(name, "average") {
				continue
			}
			if best < 0 || r.Value > list[best].Value {
				best = i
			}
		}
		if best >= 0 {
			v[k] = list[best].Value
			list[best].Matched = append(list[best].Matched, k)
		}
	}
}

// Explicit overrides may refer to different cards. A delta needs one device.
func sameGPU(list []reading) bool {
	var core, hot string
	for _, r := range list {
		for _, role := range r.Matched {
			switch role {
			case "GPU":
				core = gpuKey(r.ID)
			case "HOT":
				hot = gpuKey(r.ID)
			}
		}
	}
	return core == hot
}
