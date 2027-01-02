package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Only pass display settings and sensor mappings. No user paths or executable names.
type displayRequest struct {
	Mode     string
	C        Config
	Top      string
	Bindings map[string]string
	Layout   string `json:",omitempty"`
}

func serviceRequest(mode string, p Profile) (string, error) {
	r := displayRequest{mode, Config{}, p.Top, p.Bindings, p.Layout}
	for _, k := range []string{"lhm", "lhm_url", "lhm_cpu_fan", "lhm_case_fan", "lhm_pump", "lhm_interval", "flip"} {
		r.C[k] = p.C[k]
	}
	if !validMediaSettings(p.C) {
		return "", fmt.Errorf("Hintergrund prüfen / Check background")
	}
	if p.MediaOnly {
		r.Layout = p.outputLayout()
	}
	for _, k := range []string{"background_dim", "background_color"} {
		if p.C[k] != "" {
			r.C[k] = p.C[k]
		}
	}
	rememberMedia(&r, p)
	b, e := json.Marshal(r)
	if e != nil || len(b) > 12000 {
		return "", fmt.Errorf("Sensorzuordnung zu groß / Sensor mapping too large")
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func parseServiceRequest(arg string) (Profile, []string, error) {
	var r displayRequest
	b, e := base64.RawURLEncoding.DecodeString(arg)
	if e != nil || len(b) > 12000 || json.Unmarshal(b, &r) != nil || !validMediaSettings(r.C) {
		return Profile{}, nil, fmt.Errorf("invalid display request")
	}
	p := Profile{C: r.C, Top: r.Top, Bindings: r.Bindings, Layout: r.Layout}
	if p.C["lhm"] == "true" {
		if err := validateEndpoint(p); err != nil {
			return Profile{}, nil, err
		}
	}
	if name := p.C[sourceKey]; name != "" {
		if !personalFile(name) || !strings.HasPrefix(r.Mode, "classic/") {
			return Profile{}, nil, fmt.Errorf("invalid media reference")
		}
		p.C["background"] = name
	}
	args, err := displayOptions(r.Mode)
	return p, args, err
}

func installedDisplay() bool {
	if offline || displayHash == "" {
		return false
	}
	exe, e := os.Executable()
	if e != nil {
		return false
	}
	st, e := os.Lstat(filepath.Join(filepath.Dir(exe), serviceMarker))
	return e == nil && st.Mode().IsRegular()
}

func startWorker(arg string) error {
	p, args, e := parseServiceRequest(arg)
	if e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if e = os.Chdir(filepath.Dir(exe)); e != nil {
		return e
	}
	if args[3] != "Classic" && !mediaOK("BG/Atlas/"+args[3]+"/"+args[2]+".gif") {
		return fmt.Errorf("missing bundled GIF")
	}
	return launchNativeHelper(p, args)
}

// The service manager is authoritative. The file is for display statistics only.
type displayStats struct {
	PID         int
	Label, Rate string
}

func readStats(pid int) displayStats {
	var s displayStats
	b, e := os.ReadFile(statsFile(false))
	if e != nil || json.Unmarshal(b, &s) != nil || pid <= 0 || s.PID != pid {
		return displayStats{Label: "Trofeo Display"}
	}
	return s
}
func writeStats() {
	f := statsFile(true)
	if f == "" || displaySession == nil {
		return
	}
	rate, _ := displaySession.rate.Load().(string)
	b, _ := json.Marshal(displayStats{os.Getpid(), displaySession.label, rate})
	if os.WriteFile(f+".tmp", b, 0600) == nil {
		_ = os.Rename(f+".tmp", f)
	}
}
func serveDisplay(stopCh <-chan struct{}) error {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	defer os.Remove(statsFile(true))
	defer displayStop()
	for {
		select {
		case <-stopCh:
			return nil
		case <-displaySession.done:
			return fmt.Errorf("display ended: %s", displaySession.failed)
		case <-t.C:
			writeStats()
		}
	}
}
