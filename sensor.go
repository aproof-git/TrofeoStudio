package main

import (
	"encoding/json"
	"fmt"
	"io"

	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type node struct {
	Text, Type, SensorId string
	Value                any
	Children             []node
}
type values map[string]float64

var columns = strings.Fields("CPU CCD GPU HOT VRAM DELTA DIMM1 DIMM2 SSD1 SSD2 RAD REAR TOP PUMP GPU1 GPU2 CPU_W GPU_W GPU_MHZ CPU_LOAD GPU_LOAD VRAM_USED VRAM_TOTAL BOARD CHIPSET CPU_MAX CPU_MHZ GPU_MEM_MHZ GPU_PPT_W")
var number = regexp.MustCompile("^[+-]?[0-9]+([.,][0-9]+)?")

type reading struct {
	ID, Label, Unit, Name string
	Matched               []string
	Value                 float64
}

func unitFor(k string) string {
	switch k {
	case "RAD", "REAR", "TOP", "PUMP", "GPU1", "GPU2":
		return "RPM"
	case "VRAM_USED", "VRAM_TOTAL":
		return "MiB"
	case "GPU_MHZ", "CPU_MHZ", "GPU_MEM_MHZ":
		return "MHz"
	case "CPU_LOAD", "GPU_LOAD":
		return "%"
	case "CPU_W", "GPU_W", "GPU_PPT_W":
		return "W"
	default:
		return "°C"
	}
}
func extract(data []byte, p Profile) (values, []reading, error) {
	var root node
	v := values{}
	list := []reading{}
	if e := json.Unmarshal(data, &root); e != nil {
		return v, list, e
	}
	counts := map[string]int{}
	pins := p.pins()
	selected := gpuKey(p.Bindings["GPU"])
	sources := map[string]bool{}
	if selected == "" {
		var collect func(node)
		collect = func(n node) {
			if key := gpuKey(n.SensorId); key != "" {
				sources[key] = true
			}
			for _, c := range n.Children {
				collect(c)
			}
		}
		collect(root)
	}
	var walk func(node, string)
	walk = func(n node, path string) {
		name := strings.TrimSpace(n.Text)
		if len(n.Children) > 0 {
			for _, child := range n.Children {
				walk(child, strings.TrimLeft(path+" / "+name, " /"))
			}
			return
		}
		raw := strings.TrimSpace(fmt.Sprint(n.Value))
		val, e := strconv.ParseFloat(strings.ReplaceAll(number.FindString(raw), ",", "."), 64)
		if e != nil {
			return
		}
		typ := strings.ToLower(n.Type + " " + n.SensorId)
		if strings.HasPrefix(n.SensorId, "/hwmon/") {
			typ = strings.ToLower(n.Type)
		}
		unit := ""
		switch {
		case strings.HasSuffix(raw, " B"):
			unit = "MiB"
			val /= 1048576
		case strings.HasSuffix(raw, " KiB"), strings.HasSuffix(raw, " KB"):
			unit = "MiB"
			val /= 1024
		case strings.HasSuffix(raw, " MiB"), strings.HasSuffix(raw, " MB"):
			unit = "MiB"
		case strings.HasSuffix(raw, " GiB"), strings.HasSuffix(raw, " GB"):
			unit = "MiB"
			val *= 1024
		case strings.HasSuffix(raw, "%") || strings.Contains(typ, "load"):
			unit = "%"
		case strings.HasSuffix(strings.ToUpper(raw), "RPM") || strings.Contains(typ, "fan"):
			unit = "RPM"
		case strings.Contains(raw, "°") || strings.Contains(typ, "temperature"):
			unit = "°C"
			if strings.Contains(raw, "°F") {
				val = (val - 32) / 1.8
			}
		case strings.HasSuffix(raw, " W") || strings.Contains(typ, "power"):
			unit = "W"
		case strings.HasSuffix(raw, " GHz"):
			unit = "MHz"
			val *= 1000
		case strings.Contains(raw, "MHz") || strings.Contains(typ, "clock"):
			unit = "MHz"
		default:
			return
		}
		label := strings.TrimLeft(path+" / "+name, " /")
		id := n.SensorId
		if id == "" {
			id = "path-" + digest(label + "|" + unit)[:24]
		}
		list = append(list, reading{ID: id, Label: label, Unit: unit, Name: name, Value: val})
		for _, k := range columns {
			if k == "DELTA" || unitFor(k) != unit {
				continue
			}
			bind := p.Bindings[k]
			match := false
			if bind != "" {
				match = bind != "off" && bind == id
			} else if gpuField(k) && ((selected != "" && gpuKey(id) != selected) || (selected == "" && len(sources) > 1)) {
				continue
			} else if pin := pins[k]; pin != "" {
				match = strings.EqualFold(name, pin)
			} else {
				switch strings.ToLower(name) {
				case "core (tctl/tdie)", "cpu package":
					match = k == "CPU" || k == "CPU_W"
				case "package":
					match = k == "CPU_W" && (strings.HasPrefix(id, "/amdcpu/") || strings.HasPrefix(id, "/intelcpu/"))
				case "ccd1 (tdie)":
					match = k == "CCD"
				case "gpu core":
					match = k == "GPU" || k == "GPU_LOAD" || k == "GPU_MHZ"
				case "gpu hot spot", "gpu hotspot":
					match = k == "HOT"
				case "gpu memory":
					match = k == "VRAM" || k == "GPU_MEM_MHZ"
				case "gpu ppt":
					match = k == "GPU_PPT_W"
				case "gpu memory junction":
					match = k == "VRAM"
				case "gpu fan 1", "gpu fan":
					match = k == "GPU1"
				case "gpu fan 2":
					match = k == "GPU2"
				case "cpu total":
					match = k == "CPU_LOAD"
				case "gpu memory used":
					match = k == "VRAM_USED"
				case "gpu memory total":
					match = k == "VRAM_TOTAL"
				case "motherboard", "mainboard":
					match = k == "BOARD"
				case "chipset", "pch":
					match = k == "CHIPSET"
				case "gpu package":
					match = k == "GPU_W"
				}
			}
			if match {
				list[len(list)-1].Matched = append(list[len(list)-1].Matched, k)
				counts[k]++
				v[k] = val
			}
		}
	}
	walk(root, "")
	coreExtrema(list, v, p)
	assignDevices(list, p.Bindings, counts, v)
	for i, r := range list {
		for _, k := range r.Matched {
			if counts[k] != 1 {
				list[i].Matched = nil
				break
			}
		}
	}
	for k, count := range counts {
		if count > 1 {
			delete(v, k)
		}
	}
	if hot, ok := v["HOT"]; ok {
		if gpu, yes := v["GPU"]; yes && sameGPU(list) {
			v["DELTA"] = hot - gpu
		}
	}
	return v, list, nil
}
func read(p Profile) (values, error) {
	b, e := fetchSensors(p)
	if e != nil {
		return values{}, e
	}
	v, _, e := extract(b, p)
	return v, e
}

var client = http.Client{Timeout: 1800 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func native(p Profile) bool { return nativeSensors != nil && p.C["lhm_url"] == "hwmon" }
func fetchSensors(p Profile) ([]byte, error) {
	if native(p) {
		return nativeSensors()
	}
	r, e := client.Get(strings.TrimRight(p.C["lhm_url"], "/") + "/data.json")
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if e != nil {
		return nil, e
	}
	return b, nil
}

type options struct {
	Logging  bool
	WarnC    values
	Interval int
}

func peak(v, m values) {
	for k, a := range v {
		if old, ok := m[k]; !ok || old < a {
			m[k] = a
		}
	}
}
func val(v values, key string) string {
	a, ok := v[key]
	if !ok {
		return "--"
	}
	if key == "DELTA" {
		// Keep tenths on the LCD without changing samples, thresholds or CSV.
		rounded := math.Round(a * 10)
		if rounded == 0 {
			return "0"
		}
		return strconv.FormatFloat(rounded/10, 'f', -1, 64)
	}
	return strconv.Itoa(int(math.Round(a)))
}
func draw(t string, v, m values, limit values, status string) string {
	t = strings.ReplaceAll(t, "@STATUS@", status)
	for _, k := range columns {
		c := "#F1F7FF"
		if z, ok := limit[k]; ok && z > 0 && v[k] >= z {
			c = "#FF632D"
		}
		t = strings.ReplaceAll(t, "@"+k+"@", val(v, k))
		t = strings.ReplaceAll(t, "@MAX"+k+"@", val(m, k))
		t = strings.ReplaceAll(t, "@COLOR"+k+"@", c)
	}
	return t
}
func write(file, text string) error {
	f, e := os.CreateTemp(filepath.Dir(file), "studio-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(text)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), file)
}

func row(f *os.File, v values, now time.Time, status string) error {
	s := now.Format(time.RFC3339) + ";" + status
	for _, k := range columns {
		s += ";"
		if n, ok := v[k]; ok {
			s += strings.ReplaceAll(fmt.Sprintf("%.1f", n), ".", ",")
		}
	}
	_, err := io.WriteString(f, s+"\r\n")
	return err
}

var dimmSlot = regexp.MustCompile(`(?i)^DIMM #([0-9]+)$`)

// Order by hardware identity, never by the temperature or discovery order.
// Reserve manually bound IDs before filling either automatic role.
func assignDevices(list []reading, bindings map[string]string, counts map[string]int, v values) {
	type device struct {
		index int
		key   string
	}
	groups := map[string][]device{}
	seen := map[string]int{}
	for i, r := range list {
		if r.Unit != "°C" {
			continue
		}
		seen[r.ID]++
		key := r.ID
		group := ""
		if strings.HasPrefix(r.ID, "/hwmon/") {
			if !strings.HasSuffix(r.ID, "/temp1_input") {
				continue
			}
			switch {
			case strings.HasPrefix(r.ID, "/hwmon/spd5118/"):
				group = "DIMM"
			case strings.HasPrefix(r.ID, "/hwmon/nvme/"):
				group = "SSD"
			}
			key = r.Label + "|" + r.ID
		} else if m := dimmSlot.FindStringSubmatch(r.Name); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				continue
			}
			group, key = "DIMM", fmt.Sprintf("%010d/%s", n, r.ID)
		} else if strings.EqualFold(r.Name, "Composite Temperature") {
			group = "SSD"
		}
		if group != "" {
			groups[group] = append(groups[group], device{i, key})
		}
	}
	for group, devices := range groups {
		sort.Slice(devices, func(i, j int) bool { return devices[i].key < devices[j].key })
		used := map[string]bool{bindings[group+"1"]: true}
		used[bindings[group+"2"]] = true
		for _, k := range []string{group + "1", group + "2"} {
			if bindings[k] != "" || counts[k] != 0 {
				continue
			}
			for _, d := range devices {
				r := &list[d.index]
				if used[r.ID] || seen[r.ID] != 1 {
					continue
				}
				r.Matched = append(r.Matched, k)
				v[k], counts[k], used[r.ID] = r.Value, 1, true
				break
			}
		}
	}
}
