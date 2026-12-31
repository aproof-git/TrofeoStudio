package main

import (
	"fmt"
	"strings"
)

// Match stock content even after duplication or renaming. Never discard edits silently.
func stockMode(p Profile) string {
	o := p.C["orientation"]
	if (o != "portrait" && o != "landscape") || p.ShowSpectrum || p.C["layout"] != "custom" {
		return ""
	}
	for _, a := range gallery {
		if p.C["background"] != "BG/Atlas/"+a.Name+"/"+o+".gif" {
			continue
		}
		suffix := ".layout"
		if o == "landscape" {
			suffix = ".wide.layout"
		}
		for k, v := range map[string]string{"flip": "false", "background_dim": "0", "background_fit": "contain", "background_offset_x": "0", "background_offset_y": "0", "background_position": "center", "background_effect": "none", "music_screen": "false", "gaming_screen": "false", "pixel_game": "false"} {
			if p.C[k] != "" && p.C[k] != v {
				return ""
			}
		}
		norm := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
		expected := Profile{Layout: templateText("atlas/" + a.ID + suffix), C: p.C}
		if norm(p.outputLayout()) != norm(expected.outputLayout()) {
			return ""
		}
		opts := "24/420"
		if _, args, e := parseServiceRequest(db.NativeResume); e == nil {
			opts = args[5] + "/" + args[6]
		}
		return a.ID + "/" + o + "/" + opts
	}
	return ""
}
func resumeRequest() string {
	if db.NativeResume != "" {
		return db.NativeResume
	}
	if db.Active != nil {
		if mode := stockMode(*db.Active); mode != "" {
			req, _ := serviceRequest(mode, *db.Active)
			return req
		}
	}
	return ""
}
func runRequest(req string) error {
	p, args, e := parseServiceRequest(req)
	if e != nil {
		return e
	}
	if installedDisplay() {
		return serviceStart(req)
	}
	return launchNativeHelper(p, args)
}
func resumeNative() {
	if offline || displayHash == "" || displayActive() {
		return
	}
	req := resumeRequest()
	if req == "" || req == "off" {
		return
	}
	if running() {
		issue = "trofeo_lcd läuft bereits / already running"
		return
	}
	if e := runRequest(req); e != nil {
		issue = e.Error()
	}
}
func stopAndRemember() error {
	if err := stopOutput(); err != nil {
		return err
	}
	d := db
	d.NativeResume = "off"
	return storeDB(d)
}
func restoreOutput(previous string, err error) error {
	if previous != "" && previous != "off" && !displayActive() {
		if e := runRequest(previous); e != nil {
			return fmt.Errorf("%w · LCD rollback: %v", err, e)
		}
	}
	return err
}
func switchNative(p Profile, mode string) (string, string, error) {
	args, e := displayOptions(mode)
	if e != nil {
		return "", "", e
	}
	if offline || displayHash == "" {
		return "", "", fmt.Errorf("USB offline")
	}
	if p.C["lhm"] == "true" {
		if e = validateEndpoint(p); e != nil {
			return "", "", e
		}
	}
	if !installedDisplay() && !mediaOK("BG/Atlas/"+args[3]+"/"+args[2]+".gif") {
		return "", "", fmt.Errorf("Atlas-GIF fehlt / Missing Atlas GIF")
	}
	req, e := serviceRequest(mode, p)
	if e != nil {
		return "", "", e
	}
	if running() {
		force, err := stopRenderer(false)
		if err != nil {
			return "", "", err
		}
		if force || running() {
			return "", "", fmt.Errorf("trofeo_lcd reagiert nicht · LCD-Treiber stoppen / Stop unresponsive LCD driver")
		}
	}
	previous := ""
	if displayActive() {
		previous = resumeRequest()
		if e = stopOutput(); e != nil {
			return "", "", e
		}
	}
	if e = runRequest(req); e != nil {
		return "", "", restoreOutput(previous, e)
	}
	return req, previous, nil
}
func displayStart(p Profile, mode string) error {
	req, previous, e := switchNative(db.resolveSensors(p), mode)
	if e != nil {
		return e
	}
	d := db
	d.NativeResume = req
	if e = storeDB(d); e != nil {
		_ = stopOutput()
		return restoreOutput(previous, e)
	}
	return nil
}
