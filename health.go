package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

type healthReport struct {
	Time                                                                        time.Time
	USB, Panel, Orientation, Config, Media, Provider, Performance, Setup, Issue string
	Driver, Verified, External                                                  bool
	Missing, Duplicate, Invalid                                                 []string
	Readings                                                                    int
	Latency                                                                     int64
	Updated                                                                     time.Time
	Values                                                                      values
}

var metricsPattern = regexp.MustCompile(`([0-9.]+) frames/s .*?processor ([0-9.]+)% .*?memory ([0-9]+) MB.*?draw avg ([0-9.]+) ms`)

func perfSummary() string {
	f, e := os.Open("trofeo-perf.txt")
	if e != nil {
		return ""
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) > 2*time.Minute {
		return ""
	}
	buf, e := io.ReadAll(io.NewSectionReader(f, max(0, info.Size()-8192), 8192))
	if e != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(buf)), "\n")
	m := metricsPattern.FindStringSubmatch(lines[len(lines)-1])
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%s FPS · CPU %s%% · RAM %s MB · %s ms", m[1], m[2], m[3], m[4])
}
func health(p Profile, usb string) healthReport {
	h := healthReport{Driver: running(), Verified: rendererCheck() == nil, Setup: db.Setup, Issue: issue, USB: usb, Time: time.Now()}
	active := db.Active
	if active != nil {
		h.Panel = active.C["panel"]
		h.Orientation = active.C["orientation"]
		h.External = !current()
		if h.Driver && active.C["perf_log"] == "true" {
			h.Performance = perfSummary()
		}
	}
	if e := validateLibrary(db); e != nil {
		h.Config = e.Error()
	}
	if e := validate(p); e != nil {
		h.Config = e.Error()
	}
	for _, x := range append(slices.Clone(db.Profiles), p) {
		paths := []string{x.C["background"]}
		layouts := []string{x.Layout}
		if x.Other != nil {
			layouts = append(layouts, x.Other.Layout)
		}
		for _, l := range layouts {
			for _, line := range strings.Split(l, "\n") {
				for _, part := range wordRE.FindAllString(line, -1) {
					if name, ok := strings.CutPrefix(part, "file="); ok {
						paths = append(paths, strings.Trim(name, "\""))
					}
				}
			}
		}
		for _, file := range paths {
			if file != "" && !mediaOK(file) {
				h.Media = x.Name + " · " + file
				break
			}
		}
	}
	h.Provider = "off"
	if p.C["lhm"] != "true" {
		return h
	}
	h.Provider = "error"
	if validateEndpoint(p) != nil {
		return h
	}
	start := time.Now()
	raw, e := fetchSensors(p)
	h.Latency = time.Since(start).Milliseconds()
	if e != nil {
		return h
	}
	v, list, e := extract(raw, p)
	if e != nil || len(list) == 0 {
		return h
	}
	h.Provider = "on"
	h.Updated = time.Now()
	h.Readings = len(list)
	h.Values = v
	ids := map[string]string{}
	for _, r := range list {
		for _, k := range r.Matched {
			if other := ids[r.ID]; other != "" && other != k {
				h.Duplicate = append(h.Duplicate, other+" / "+k)
			}
			ids[r.ID] = k
		}
	}
	for i, k := range columns {
		if p.Bindings[k] == "off" || k == "DELTA" {
			continue
		}
		if _, ok := v[k]; !ok {
			if p.Bindings[k] != "" || p.pins()[k] != "" {
				h.Invalid = append(h.Invalid, k)
			} else if i < 16 {
				h.Missing = append(h.Missing, k)
			}
		}
	}
	return h
}
