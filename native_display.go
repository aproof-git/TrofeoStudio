package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// Bound to the adjacent helper during the build. Empty in ordinary builds.
var displayHash string
var displaySession *displayProcess // accessed under mu

type displayProcess struct {
	cmd    *exec.Cmd
	cancel chan struct{}
	done   chan struct{}
	rate   atomic.Value
	label  string
	failed string // published by closing done
}

func displayOptions(mode string) ([]string, error) {
	parts := strings.Split(mode, "/")
	if len(parts) == 4 && (parts[1] == "portrait" || parts[1] == "landscape") && (parts[2] == "24" || parts[2] == "30") && (parts[3] == "420" || parts[3] == "422") {
		for _, a := range gallery {
			if a.ID == parts[0] {
				return []string{"studio", "trofeo-9.16", parts[1], a.Name, filepath.Join("BG", "Atlas"), parts[2], parts[3]}, nil
			}
		}
	}
	return nil, fmt.Errorf("Ungültige Displayoption / Invalid display option")
}
func displayStatus() map[string]any {
	result := map[string]any{"Available": displayHash != "" && !offline, "Running": false}
	if installedDisplay() {
		result["Service"] = true
		if pid := servicePID(); pid > 0 {
			stats := readStats(pid)
			result["Running"] = true
			result["Rate"] = stats.Rate
			result["Label"] = stats.Label
		}
	}
	if d := displaySession; d != nil {
		select {
		case <-d.done:
			result["Error"] = d.failed
		default:
			result["Running"] = true
			result["Rate"] = d.rate.Load()
			result["Label"] = d.label
		}
	}
	return result
}
func displayActive() bool { return displayStatus()["Running"].(bool) }
func stopOutput() error {
	if installedDisplay() && servicePID() > 0 {
		return serviceStop()
	}
	return displayStop()
}
func displayStop() error {
	d := displaySession
	if d == nil {
		return nil
	}
	select {
	case <-d.cancel:
	default:
		close(d.cancel)
	}
	select {
	case <-d.done:
	case <-time.After(3 * time.Second):
		_ = d.cmd.Process.Kill()
		select {
		case <-d.done:
		case <-time.After(2 * time.Second):
			return fmt.Errorf("USB noch belegt / USB still busy")
		}
	}
	displaySession = nil
	return nil
}
func displayValues(p Profile, v values) map[string]any {
	out := map[string]any{}
	if p.C["lhm"] != "true" {
		return out
	}
	for k, target := range map[string]string{"CPU": "cpu_temp", "GPU": "gpu_temp", "CPU_LOAD": "cpu", "GPU_LOAD": "gpu", "CPU_MHZ": "cpu_freq", "CPU_W": "cpu_power", "GPU_W": "gpu_power", "HOT": "HOT", "CCD": "CCD", "VRAM": "VRAM", "DIMM1": "DIMM1", "DIMM2": "DIMM2", "SSD1": "SSD1", "SSD2": "SSD2", "RAD": "RAD", "PUMP": "PUMP", "REAR": "REAR", "TOP": "TOP", "GPU1": "GPU1", "GPU2": "GPU2", "DELTA": "DELTA"} {
		if n, ok := v[k]; ok {
			out[target] = n
		} else if p.Bindings[k] != "" || p.pins()[k] != "" {
			out[target] = nil
		}
	}
	return out
}
func displaySample(p Profile) map[string]any {
	if p.C["lhm"] != "true" {
		return map[string]any{}
	}
	data, err := fetchSensors(p)
	if err != nil {
		return displayValues(p, nil)
	}
	v, list, _ := extract(data, p)
	out := displayValues(p, v)
	if !native(p) {
		for _, r := range list {
			switch strings.ToLower(r.Name) {
			case "memory", "physical memory":
				if r.Unit == "%" {
					out["ram"] = r.Value
				}
			case "memory used", "physical memory used":
				if r.Unit == "MiB" {
					out["ram_used"] = r.Value / 1024
				}
			}
		}
	}
	return out
}
func displayStart(p Profile, mode string) error {
	args, err := displayOptions(mode)
	if err != nil {
		return err
	}
	if offline || displayHash == "" || displayActive() || running() {
		return fmt.Errorf("LCD-Treiber stoppen oder Testpaket prüfen / Stop LCD driver or check test package")
	}
	if !installedDisplay() && !mediaOK("BG/Atlas/"+args[3]+"/"+args[2]+".gif") {
		return fmt.Errorf("Atlas-GIF fehlt / Missing Atlas GIF")
	}
	p = db.resolveSensors(p)
	if p.C["lhm"] == "true" {
		if err = validateEndpoint(p); err != nil {
			return err
		}
	}
	if installedDisplay() {
		req, e := serviceRequest(mode, p)
		if e != nil {
			return e
		}
		return serviceStart(req)
	}
	return launchNativeHelper(p, args)
}
func launchNativeHelper(p Profile, args []string) error {
	if displayHash == "" {
		return fmt.Errorf("missing display module")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "trofeo-display")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	binary, err := os.ReadFile(path)
	if err != nil || digest(string(binary)) != displayHash {
		return fmt.Errorf("Display-Modul prüfen / Check display binary")
	}
	return launchDisplay(exec.Command(path, args...), p, args[3]+" · "+args[2]+" · "+args[5]+" FPS · "+args[6])
}
func launchDisplay(cmd *exec.Cmd, p Profile, label string) error {
	hide(cmd)
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return err
	}
	var log bytes.Buffer
	cmd.Stderr = &log
	if err = cmd.Start(); err != nil {
		return err
	}
	d := &displayProcess{cmd: cmd, cancel: make(chan struct{}), done: make(chan struct{}), label: label}
	displaySession = d
	ready := make(chan struct{}, 1)
	go func() {
		defer input.Close()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		enc := json.NewEncoder(input)
		for {
			if enc.Encode(displaySample(p)) != nil {
				return
			}
			select {
			case <-d.done:
				return
			case <-d.cancel:
				return
			case <-ticker.C:
			}
		}
	}()
	go func() {
		defer close(d.done)
		scan := bufio.NewScanner(output)
		for scan.Scan() {
			line := scan.Text()
			if line == "READY" {
				select {
				case ready <- struct{}{}:
				default:
				}
			}
			if strings.HasPrefix(line, "RATE ") {
				d.rate.Store(strings.TrimPrefix(line, "RATE "))
			}
		}
		if err := cmd.Wait(); err != nil {
			d.failed = strings.TrimSpace(log.String())
			if d.failed == "" {
				d.failed = err.Error()
			}
		}
	}()
	select {
	case <-ready:
		return nil
	case <-d.done:
		return fmt.Errorf("Display-Start fehlgeschlagen / Display startup failed · %s", d.failed)
	case <-time.After(12 * time.Second):
		_ = displayStop()
		return fmt.Errorf("Keine USB-Bestätigung / USB response timeout")
	}
}
