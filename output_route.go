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
	if (o != "portrait" && o != "landscape") || (p.C["flip"] != "" && p.C["flip"] != "true" && p.C["flip"] != "false") || (p.ShowSpectrum && !p.MediaOnly) || p.C["layout"] != "custom" {
		return ""
	}
	if !validMediaSettings(p.C) || (p.MediaOnly && p.C["background"] == "") {
		return ""
	}
	choices := gallery
	if edited && (p.C["background"] == "" || (personalFile(p.C["background"]) && mediaOK(p.C["background"]))) {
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
		if a.ID != "classic" {
			switch p.C["background_fit"] {
			case "", "original", "contain", "cover", "stretch": // Atlas art already matches the panel.
			default:
				return ""
			}
			// Bundled artwork always fills the physical panel.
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
	closeMedia, err := prepareMedia(&p, p.C[sourceKey])
	if err != nil {
		return err
	}
	defer closeMedia()
	if installedDisplay() {
		wire, err := wireMedia(req, p.C)
		if err != nil {
			return err
		}
		return serviceStart(wire)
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
	if strings.HasPrefix(mode, "current/") {
		if !displayActive() {
			return fmt.Errorf("Ausgabe nicht mehr aktiv / Output is no longer active")
		}
		var err error
		p, mode, err = refreshDisplayOptions(resumeRequest(), mode)
		if err != nil {
			return err
		}
	} else {
		// An explicit template selection intentionally uses its stock layout.
		p.MediaOnly = false
		p.Layout = ""
		p = db.resolveSensors(p)
	}
	req, previous, e := switchNative(p, mode)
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

// Reuse the exact applied layout and resolved sensors, even when the editor
// has since opened another profile. Only transport settings may change.
func refreshDisplayOptions(request, mode string) (Profile, string, error) {
	p, args, err := parseServiceRequest(request)
	parts := strings.Split(mode, "/")
	if err != nil || len(parts) != 4 || parts[0] != "current" || parts[1] != "keep" {
		return Profile{}, "", fmt.Errorf("LCD-Profil erneut anwenden / Reapply the LCD profile")
	}
	id := ""
	if args[3] == "Classic" {
		id = "classic"
	} else {
		for _, design := range gallery {
			if design.Name == args[3] {
				id = design.ID
				break
			}
		}
	}
	next := strings.Join([]string{id, args[2], parts[2], parts[3]}, "/")
	if _, err := displayOptions(next); err != nil {
		return Profile{}, "", err
	}
	return p, next, nil
}
