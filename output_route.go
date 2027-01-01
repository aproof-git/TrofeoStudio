package main

import (
	"fmt"
	"strings"
)

// Match stock content even after duplication or renaming. Never discard edits silently.
func stockMode(p Profile) string  { return routeMode(p, false) }
func nativeMode(p Profile) string { return routeMode(p, true) }
func routeMode(p Profile, edited bool) string {
	if p.C["panel"] != "" && p.C["panel"] != "trofeo-9.16" {
		return ""
	}
	o := p.C["orientation"]
	if (o != "portrait" && o != "landscape") || (p.C["flip"] != "" && p.C["flip"] != "true" && p.C["flip"] != "false") || p.ShowSpectrum || p.C["layout"] != "custom" {
		return ""
	}
	choices := gallery
	if edited && p.C["background"] == "" {
		choices = []atlasEntry{{ID: "classic", Name: "Classic"}}
	}
	for _, a := range choices {
		if a.ID != "classic" && p.C["background"] != "BG/Atlas/"+a.Name+"/"+o+".gif" {
			continue
		}
		suffix := ".layout"
		if o == "landscape" {
			suffix = ".wide.layout"
		}
		for k, v := range map[string]string{"background_dim": "0", "background_fit": "contain", "background_offset_x": "0", "background_offset_y": "0", "background_position": "center", "background_effect": "none", "music_screen": "false", "gaming_screen": "false", "pixel_game": "false"} {
			if p.C[k] != "" && p.C[k] != v {
				return ""
			}
		}
		norm := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
		expected := Profile{Layout: templateText("atlas/" + a.ID + suffix), C: p.C}
		if a.ID == "classic" || norm(p.outputLayout()) != norm(expected.outputLayout()) {
			if !edited || len(p.outputLayout()) > 9000 || norm(p.outputLayout()) == "" {
				return ""
			}
			for _, line := range strings.Split(p.outputLayout(), "\n") {
				f := strings.Fields(line)
				if len(f) == 0 {
					continue
				}
				switch f[0] {
				case "rect", "ring", "bar", "text":
				default:
					return ""
				}
			}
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
		if mode := nativeMode(*db.Active); mode != "" {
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
	if running, _ := legacyRunning(); running {
		issue = "trofeo_lcd.exe läuft. Bitte zuerst beenden. / Close trofeo_lcd.exe before applying"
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
	if args[3] != "Classic" && !installedDisplay() && !mediaOK("BG/Atlas/"+args[3]+"/"+args[2]+".gif") {
		return "", "", fmt.Errorf("Atlas-GIF fehlt / Missing Atlas GIF")
	}
	req, e := serviceRequest(mode, p)
	if e != nil {
		return "", "", e
	}
	if running, _ := legacyRunning(); running {
		return "", "", fmt.Errorf("trofeo_lcd.exe läuft. Bitte zuerst beenden. / Close trofeo_lcd.exe before applying")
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
	p.Layout = ""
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
