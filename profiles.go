package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Config map[string]string
type Profile struct {
	ID, Name, Layout, Top string
	C                     Config
	Bindings              map[string]string
	Log                   bool
	Warn                  values
	Other                 *Variant
	ShowSpectrum          bool `json:",omitempty"`
	LocalActivation       bool `json:",omitempty"`
	MediaOnly             bool `json:",omitempty"`
}
type DB struct {
	NativeResume   string                    `json:",omitempty"`
	Archived       map[string]bool           `json:",omitempty"`
	Setup          string                    `json:",omitempty"`
	StudioLanguage string                    `json:",omitempty"`
	Defaults       map[string]SensorDefaults `json:",omitempty"`
	Profiles       []Profile
	Active         *Profile
	Hash           string
	Version        int
}

func (p Profile) pins() map[string]string {
	return map[string]string{"RAD": strings.Trim(p.C["lhm_cpu_fan"], `"`), "REAR": strings.Trim(p.C["lhm_case_fan"], `"`), "PUMP": strings.Trim(p.C["lhm_pump"], `"`), "TOP": p.Top}
}
func parseConf(t string) Config {
	c := Config{}
	for _, line := range strings.Split(strings.TrimPrefix(t, "\ufeff"), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && !strings.HasPrefix(k, "#") {
			c[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return c
}
func contents(name string) string {
	b, _ := os.ReadFile(name)
	return strings.TrimPrefix(string(b), "\ufeff")
}
func templateText(name string) string { b, _ := web.ReadFile("templates/" + name); return string(b) }
func factory() []Profile {
	var opt options
	json.Unmarshal([]byte(templateText("Horizon.json")), &opt)
	var list []Profile
	for i, id := range strings.Fields("duel apex prism focus original mood-game mood-focus thermal horizon neon") {
		c := parseConf(`panel=trofeo-9.16
orientation=portrait
flip=false
language=de
weather_unit=c
weather_bar=off
bar_animation=false
layout=custom
background_fit=original
background_position=center
background_dim=0
background_effect=none
background_offset_x=0
background_offset_y=0
layout_spectrum=false
music_screen=false
gaming_screen=false
pixel_game=false
fps_monitor=true
performance_max_fps=15
performance_spectrum_fps=15
performance_sensor_interval_ms=1000
lhm=false
lhm_interval=2
lhm_url=http://127.0.0.1:8085
background_color=#07101E
perf_log=false`)
		l := templateText(id + ".layout")
		if i == 5 || i == 6 {
			c["background_fit"] = "contain"
		}
		if i == 7 {
			for k, v := range parseConf(templateText("Benchmark.conf")) {
				c[k] = v
			}
			c["layout"] = "tiles"
		}
		if nativeDefaults {
			c["lhm"] = "true"
			c["lhm_url"] = "hwmon"
		}
		list = append(list, Profile{id, []string{"Duel", "Apex", "Prism", "Focus", "Original", "Mood Gaming", "Mood Focus", "Thermal", "Horizon Pro", "Neon"}[i], l, "", c, map[string]string{}, false, opt.WarnC, wide(id), false, false, false})
	}
	return list
}

var schema struct {
	Fields map[string]struct {
		T string
		C []string
		N []any
	}
	Layouts, Metrics, Placeholders, Tiles []string
	Props                                 map[string][]string
	Ranges                                map[string][]float64
}
var idRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,36}$`)
var keyRE = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
var addrRE = regexp.MustCompile(`^http://(127\.0\.0\.1|localhost):([1-9]\d{0,4})/?$`)
var wordRE = regexp.MustCompile(`(?:[^\s"]|"[^"]*")+`)
var tokenRE = regexp.MustCompile(`@[A-Za-z0-9_]+@|\{[^{}]*\}`)
var hexRE = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func inRange(x string, a, b any) bool {
	n, e := strconv.ParseFloat(x, 64)
	min, _ := strconv.ParseFloat(fmt.Sprint(a), 64)
	max, _ := strconv.ParseFloat(fmt.Sprint(b), 64)
	return e == nil && !math.IsNaN(n) && n >= min && n <= max
}
func validate(p Profile) error {
	c := p.C
	if !idRE.MatchString(p.ID) || strings.TrimSpace(p.Name) == "" || len(p.Name) > 120 || p.Warn == nil {
		return fmt.Errorf("Profilname oder ID ungültig")
	}
	if c["background"] != "" && !mediaOK(c["background"]) {
		return fmt.Errorf("Medium fehlt in BG · %s", c["background"])
	}
	a := addrRE.FindStringSubmatch(c["lhm_url"])
	if !native(p) && (len(a) < 3 || !inRange(a[2], 1, 65535)) {
		return fmt.Errorf("LHM lokal · http://127.0.0.1:8085")
	}
	if !inRange(c["lhm_interval"], 1, 60) {
		return fmt.Errorf("lhm_interval 1–60 s")
	}
	for k, v := range c {
		if !keyRE.MatchString(k) || strings.ContainsAny(v, "\x00\r\n") {
			return fmt.Errorf("Konfigurationszeile ungültig · %s", k)
		}
		f := schema.Fields[k]
		if v == "" {
			continue
		}
		if k != "theme" && (f.T == "Choice" || f.T == "Bool") && !slices.Contains(f.C, v) {
			return fmt.Errorf("%s · %v", k, f.C)
		}
		if f.T == "int" || f.T == "Float" {
			_, err := strconv.Atoi(v)
			if f.T == "int" && err != nil || len(f.N) == 2 && !inRange(v, f.N[0], f.N[1]) {
				return fmt.Errorf("%s · Bereich %v", k, f.N)
			}
		}
	}
	if p.Log && c["lhm"] != "true" {
		return fmt.Errorf("Für CSV bitte LHM einschalten")
	}
	if c["layout"] == "tiles" {
		tiles := strings.Split(strings.ReplaceAll(c["tiles"], "|", ","), ",")
		if len(tiles) > 16 {
			return fmt.Errorf("Maximal 16 Kacheln")
		}
		for index, t := range tiles {
			parts := strings.Split(strings.TrimSpace(t), ":")
			k := parts[0]
			for _, style := range parts[1:] {
				if style != "ring" && style != "bar" && !(style == "tall" && index == 0) {
					return fmt.Errorf("Kachelstil ungültig · %s", style)
				}
			}
			if !slices.Contains(schema.Tiles, k) {
				return fmt.Errorf("Kachel ungültig · %s", k)
			}
		}
	}
	if c["layout"] != "custom" {
		for _, item := range strings.Split(c["layout"], ",") {
			name, secs, timed := strings.Cut(strings.TrimSpace(item), ":")
			_, e := strconv.ParseUint(secs, 10, 32)
			if !slices.Contains(schema.Layouts, name) || timed && e != nil {
				return fmt.Errorf("Layout unbekannt · %s", item)
			}
		}
		return nil
	}
	count := 0
	for i, x := range strings.Split(draw(p.Layout, nil, nil, nil, "OK"), "\n") {
		x = strings.TrimSpace(x)
		if x == "" || strings.HasPrefix(x, "#") {
			continue
		}
		count++
		err := func(s string) error { return fmt.Errorf("Zeile %d · %s", i+1, s) }
		w := wordRE.FindAllString(x, -1)
		if len(w) == 0 || strings.Count(x, `"`)%2 != 0 || !slices.Contains(strings.Fields("text rect bar ring spectrum image calendar weather forecast cozy procs"), w[0]) {
			return err("Element oder Anführungszeichen prüfen")
		}
		for _, t := range tokenRE.FindAllString(x, -1) {
			if t[0] == '@' || !slices.Contains(schema.Placeholders, t[1:len(t)-1]) {
				return err(t)
			}
		}
		min, max := 0.0, math.Inf(1)
		for _, a := range w[1:] {
			k, v, ok := strings.Cut(a, "=")
			v = strings.Trim(v, `"`)
			if k == "min" {
				min, _ = strconv.ParseFloat(v, 64)
			}
			if k == "max" {
				max, _ = strconv.ParseFloat(v, 64)
			}
			if k == "file" && !mediaOK(v) {
				return err("Medium in BG fehlt · " + v)
			}
			choices, known := schema.Props[k]
			r := schema.Ranges[k]
			if !ok || !known || len(choices) > 0 && !slices.Contains(choices, v) || len(r) == 2 && !inRange(v, r[0], r[1]) || ((strings.HasPrefix(k, "color") || k == "back" || k == "hot_color") && !hexRE.MatchString(v)) {
				return err(a)
			}
		}
		if max <= min {
			return err("max muss größer als min sein")
		}
		if w[0] == "image" && !strings.Contains(x, "file=") {
			return err("Bilddatei fehlt")
		}
	}
	if count < 1 || count > 200 {
		return fmt.Errorf("1 bis 200 Elemente erlaubt")
	}
	return nil
}

// The draft retains hidden layers. Freeze only the active copy so live
// updates and recovery replay exactly what the user applied.
func (p Profile) outputLayout() string {
	if p.MediaOnly && p.C["layout"] == "custom" {
		// A non-empty transparent layer prevents the player's stock layout fallback.
		return "rect x=0 y=0 w=1 h=1 color=#000000 opacity=0"
	}
	if p.ShowSpectrum || p.C["layout"] != "custom" {
		return p.Layout
	}
	lines := strings.Split(p.Layout, "\n")
	for i, line := range lines {
		words := strings.Fields(line)
		if len(words) > 0 && words[0] == "spectrum" {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}
func (p Profile) conf() string {
	keys := []string{}
	for k := range p.C {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	s := "# Trofeo Studio · " + p.ID + "\r\n"
	for _, k := range keys {
		v := p.C[k]
		if k == "layout" && v == "custom" {
			v = "xs-" + p.ID
		}
		if k == "background" && v != "" {
			v, _ = filepath.Abs(v)
		}
		if strings.HasPrefix(k, "lhm_") && strings.Contains(v, "#") {
			v = `"` + strings.Trim(v, `"`) + `"`
		}
		s += k + " = " + v + "\r\n"
	}
	return s
}
func (p Profile) layoutFile() string { return "layouts/xs-" + p.ID + ".layout" }
