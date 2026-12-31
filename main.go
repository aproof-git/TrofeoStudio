package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	pngfmt "image/png"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/* templates
var web embed.FS

const data = "StudioData/"
const dbfile = data + "profiles.json"

var driver = "trofeo_lcd.exe"
var driverHash = "8b9a3e93bd74926b9ff2e3f2ecb22e51be4930b39a295f4ff35414b8125cdf35"
var offline, nativeDefaults bool
var bridgeURL string
var nativeSensors func() ([]byte, error)
var preparePlatform = func(exe string) error { return os.Chdir(filepath.Dir(exe)) }
var startPlatform = func(host string) error { return nil }
var stopPlatform = func() {}
var checkOutput = func() error { return nil }
var fpsLaunch string
var platformInfo = func() string { return "" }
var rendererCheck = verifyDriver

var db DB
var mu sync.Mutex
var live, high = values{}, values{}
var status, issue, logfile = "START", "", ""
var next time.Time
var closeEditor = make(chan struct{}, 1)
var stop = make(chan bool, 1)

func init() {
	b, _ := web.ReadFile("web/schema.json")
	if err := json.Unmarshal(b, &schema); err != nil {
		panic(err)
	}
}
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func save(d DB) error {
	d.Version++
	return storeDB(d)
}
func storeDB(d DB) error {
	b, e := json.MarshalIndent(d, "", "  ")
	if e != nil {
		return e
	}
	if e = write(dbfile, string(b)); e == nil {
		db = d
	}
	return e
}
func load() error {
	for _, x := range []string{"BG/Mood", "BG/Studio", "layouts", data + "Backup", data + "Logs"} {
		if e := os.MkdirAll(x, 0755); e != nil {
			return e
		}
	}
	if e := rollbackRestore(); e != nil {
		return e
	}
	if _, e := os.Stat("trofeo.conf"); os.IsNotExist(e) {
		if e := write("trofeo.conf", "panel = trofeo-9.16\r\norientation = portrait\r\nlayout = default\r\nperf_log = false\r\n"); e != nil {
			return e
		}
	}
	b, e := os.ReadFile(dbfile)
	if os.IsNotExist(e) {
		defaults := atlasDefaults()
		return save(DB{Profiles: defaults, Setup: "pending"})
	}
	if e != nil {
		return e
	}
	var loaded DB
	if json.Unmarshal(b, &loaded) != nil || !loaded.archiveValid() {
		return fmt.Errorf("StudioData/profiles.json beschädigt. Bitte Sicherung wiederherstellen.")
	}
	db = loaded
	changed := upgrade(&db)
	suffix := "-pre-1.6.json"
	if refreshAtlasLayouts(db.Profiles) {
		changed = true
		suffix = "-pre-1.7.json"
	}
	if d, migrated := migrateLibrary(db); migrated {
		// Preserve the original before replacing any old defaults.
		if err := saveManaged(d); err != nil {
			return fmt.Errorf("Classic migration / Profilübernahme: %w", err)
		}
		return checkActive()
	}
	if changed {
		if e := write(data+"Backup/"+time.Now().Format("20060102-150405.000000000")+suffix, string(b)); e != nil {
			return e
		}
		if e := save(db); e != nil {
			return e
		}
	}
	return checkActive()
}
func checkActive() error {
	if db.Active != nil && (!current() || validate(*db.Active) != nil) {
		db.Active = nil
		issue = "Extern geänderte Konfiguration oder fehlendes Medium. Profil erneut anwenden."
	}
	return nil
}
func current() bool { return digest(contents("trofeo.conf")) == db.Hash }

var mediaRE = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|bmp|webp|mp4)$`)

func mediaOK(n string) bool {
	if !strings.HasPrefix(n, "BG/") || !fs.ValidPath(n) || strings.ContainsAny(n, "\\:\r\n\x00") || !mediaRE.MatchString(n) {
		return false
	}
	f, e := os.OpenInRoot("BG", n[3:])
	if e != nil {
		return false
	}
	defer f.Close()
	i, e := f.Stat()
	return e == nil && i.Mode().IsRegular()
}

var builtinLayouts map[string]string

func init() {
	if err := json.Unmarshal([]byte(templateText("builtin.json")), &builtinLayouts); err != nil {
		panic(err)
	}
}
func builtins() map[string]string { return builtinLayouts }
func library() []string {
	files := []string{}
	filepath.WalkDir("BG", func(path string, d fs.DirEntry, e error) error {
		n := filepath.ToSlash(path)
		if e == nil && !d.IsDir() && mediaOK(n) {
			files = append(files, n)
		}
		return nil
	})
	return files
}
func upload(w http.ResponseWriter, r *http.Request) (string, error) {
	if e := os.MkdirAll("BG/Studio", 0755); e != nil {
		return "", e
	}
	file := r.URL.Query().Get("name")
	if !mediaRE.MatchString(file) {
		return "", fmt.Errorf("Format ungültig")
	}
	name := "BG/Studio/" + rand.Text()[:7] + "-" + regexp.MustCompile(`[^\p{L}0-9._ -]`).ReplaceAllString(filepath.Base(file), "_")
	f, e := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	n, e := io.Copy(f, http.MaxBytesReader(w, r.Body, 256<<20))
	f.Close()
	if e != nil || n < 12 {
		os.Remove(name)
		return "", fmt.Errorf("Datei leer oder größer als 256 MiB")
	}
	f, e = os.Open(name)
	if e != nil {
		return "", e
	}
	defer f.Close()
	b := make([]byte, 512)
	f.Read(b)
	if !strings.HasPrefix(http.DetectContentType(b), "image/") && string(b[4:8]) != "ftyp" {
		f.Close()
		os.Remove(name)
		return "", fmt.Errorf("Keine Bild- oder Videodatei")
	}
	return name, nil
}
func reset() {
	live = values{}
	high = values{}
	next = time.Time{}
	logfile = ""
	issue = ""
	status = "START"
}
func dynamic(p Profile) bool { return p.C["layout"] == "custom" && strings.Contains(p.Layout, "@") }
func measure(p Profile) (values, string) {
	if p.C["lhm"] != "true" {
		return values{}, "AUS"
	}
	v, e := read(p)
	if e != nil {
		if native(p) {
			return v, "HWMON OFF"
		}
		return v, "LHM OFF"
	}
	return v, sensorStatus(p, v)
}
func sensorStatus(p Profile, v values) string {
	if p.C["lhm"] != "true" {
		return "AUS"
	}
	for _, k := range columns[:16] {
		if p.Bindings[k] == "off" || (k == "DELTA" && (p.Bindings["HOT"] == "off" || p.Bindings["GPU"] == "off")) {
			continue
		}
		if _, ok := v[k]; !ok {
			return "TEILWEISE"
		}
	}
	return "OK"
}
func update() error {
	if db.Active == nil {
		return nil
	}
	p := *db.Active
	if !current() {
		db.Active = nil
		return fmt.Errorf("trofeo.conf extern geändert · Studio pausiert")
	}
	if !dynamic(p) && !p.Log {
		return nil
	}
	live, status = measure(p)
	peak(live, high)
	if dynamic(p) {
		s := draw(p.Layout, live, high, p.Warn, status)
		if s != contents(p.activeFile()) {
			if e := write(p.activeFile(), s); e != nil {
				return e
			}
		}
	}
	if p.Log {
		if logfile == "" {
			logfile = data + "Logs/" + p.ID + "-" + time.Now().Format("20060102-150405.000000000") + ".csv"
		}
		f, e := os.OpenFile(logfile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		defer f.Close()
		i, e := f.Stat()
		if e != nil {
			return e
		}
		if i.Size() == 0 {
			if _, e = fmt.Fprint(f, "Zeit;Status;"+strings.Join(columns, ";")+"\r\n"); e != nil {
				return e
			}
		}
		return row(f, live, time.Now(), status)
	}
	return nil
}
func tick() {
	for range time.Tick(500 * time.Millisecond) {
		mu.Lock()
		if db.Active != nil && time.Now().After(next) {
			n, _ := strconv.Atoi(db.Active.C["lhm_interval"])
			next = time.Now().Add(time.Duration(n) * time.Second)
			if e := update(); e != nil {
				issue = e.Error()
			}
		}
		mu.Unlock()
	}
}
func verifyDriver() error {
	if digest(contents(driver)) != driverHash {
		return fmt.Errorf("trofeo_lcd.exe fehlt oder andere Version (3.20.0 aus dem ZIP erforderlich)")
	}
	return nil
}
func preview(p Profile, mode string) ([]byte, error) {
	if e := rendererCheck(); e != nil {
		return nil, e
	}
	if e := p.checkOutputLayers(); e != nil {
		return nil, e
	}
	d, e := os.MkdirTemp("", "Trofeo-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(d)
	if e = os.Mkdir(filepath.Join(d, "layouts"), 0700); e != nil {
		return nil, e
	}
	conf, png := filepath.Join(d, "draft.conf"), filepath.Join(d, "image.png")
	if e = write(conf, p.conf()); e != nil {
		return nil, e
	}
	layout := draw(p.outputLayout(), live, high, p.Warn, status)
	root, _ := os.Getwd()
	layout = strings.ReplaceAll(layout, `file="BG/`, `file="`+filepath.ToSlash(root)+"/BG/")
	if e = write(filepath.Join(d, p.layoutFile()), layout); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	exe, _ := filepath.Abs(driver)
	if !slices.Contains([]string{"idle", "playing", "gaming", "music"}, mode) {
		mode = "idle"
	}
	cmd := exec.CommandContext(ctx, exe, "--config", conf, "--preview-png", png, "--preview-state", mode)
	cmd.Env = append(os.Environ(), "TROFEO_LAYOUTS_DIR="+filepath.Join(d, "layouts"))
	hide(cmd)
	out, e := cmd.CombinedOutput()
	if e != nil {
		return nil, fmt.Errorf("Renderer · %v · %.800s", e, out)
	}
	b, e := os.ReadFile(png)
	if e != nil || !bytes.HasPrefix(b, []byte("\x89PNG")) {
		return nil, fmt.Errorf("PNG fehlt · %.800s", out)
	}
	if e := checkPNG(p.C, b); e != nil {
		return nil, e
	}
	return b, nil
}
func checkPNG(c Config, b []byte) error {
	info, e := pngfmt.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return fmt.Errorf("PNG ungültig · %w", e)
	}
	if c["panel"] == "trofeo-9.16" {
		w, h := 1920, 462
		if c["orientation"] == "portrait" {
			w, h = h, w
		}
		if info.Width != w || info.Height != h {
			return fmt.Errorf("PNG mit %d × %d Pixeln, erwartet %d × %d", info.Width, info.Height, w, h)
		}
	}
	return nil
}
func (p Profile) checkOutputLayers() error {
	if p.C["layout"] != "custom" || p.ShowSpectrum {
		return nil
	}
	for _, line := range strings.Split(p.outputLayout(), "\n") {
		s := strings.TrimSpace(line)
		if s != "" && !strings.HasPrefix(s, "#") {
			return nil
		}
	}
	return fmt.Errorf("Spektrum einschalten oder eine sichtbare Ebene hinzufügen.")
}
func persist(p Profile, op string) error {
	d := db
	d.Profiles = slices.Clone(db.Profiles)
	i := slices.IndexFunc(d.Profiles, func(x Profile) bool { return x.ID == p.ID })
	if op == "delete" {
		if i < 0 || !strings.HasPrefix(p.ID, "user-") || db.Active != nil && db.Active.ID == p.ID {
			return fmt.Errorf("Standardprofil oder gerade aktiv")
		}
		d.Profiles = slices.Delete(d.Profiles, i, i+1)
		d.Archived = maps.Clone(db.Archived)
		delete(d.Archived, p.ID)
		return saveManaged(d)
	}
	if (i < 0 && !strings.HasPrefix(p.ID, "user-")) || d.Archived[p.ID] {
		return fmt.Errorf("profile.protected")
	}
	if p.C == nil {
		return fmt.Errorf("Profilkonfiguration fehlt")
	}
	if op == "global" || op == "clearGlobal" {
		if op == "global" {
			p = d.promote(p)
		} else {
			d.Defaults = maps.Clone(d.Defaults)
			delete(d.Defaults, p.C["lhm_url"])
		}
		op = "save"
	}
	effective := d.resolveSensors(p)
	if e := validate(effective); e != nil {
		return e
	}
	// A logger must keep its source enabled after the shared default is removed.
	if p.Log && effective.C["lhm"] == "true" {
		p.C = maps.Clone(p.C)
		p.C["lhm"] = "true"
	}
	if i < 0 {
		d.Profiles = append(d.Profiles, p)
	} else {
		d.Profiles[i] = p
	}
	if op == "save" {
		return save(d)
	}
	p = effective
	if e := p.checkOutputLayers(); e != nil {
		return e
	}
	mode := ""
	if !offline && displayHash != "" {
		mode = stockMode(p)
	}
	p.Layout = p.outputLayout()
	if !offline && mode == "" {
		if e := checkOutput(); e != nil {
			return e
		}
		if _, e := preview(p, "idle"); e != nil {
			return e
		}
	}
	old, e := os.ReadFile("trofeo.conf")
	if e != nil {
		return e
	}
	if e = checkpoint("apply"); e != nil {
		return e
	}
	if e = trimPoints(); e != nil {
		return e
	}
	file := p.layoutFile()
	before, ex := os.ReadFile(file)
	rollback := func() {
		if ex == nil {
			write(file, string(before))
		} else if os.IsNotExist(ex) {
			os.Remove(file)
		}
		write("trofeo.conf", string(old))
	}
	if p.C["layout"] == "custom" {
		if e = write(file, draw(p.Layout, nil, nil, p.Warn, "START")); e != nil {
			return e
		}
	}
	if e = write("trofeo.conf", p.conf()); e != nil {
		rollback()
		return e
	}
	d.Active = &p
	d.Hash = digest(p.conf())
	previous := ""
	if mode != "" {
		d.NativeResume, previous, e = switchNative(p, mode)
		if e != nil {
			rollback()
			return e
		}
	} else if !offline {
		d.NativeResume = "off"
		if displayActive() {
			previous = resumeRequest()
			if e = stopOutput(); e != nil {
				rollback()
				return e
			}
		}
	}
	if e = save(d); e != nil {
		rollback()
		if mode != "" {
			_ = stopOutput()
		}
		return restoreOutput(previous, e)
	}
	reset()
	if mode != "" {
		return nil
	}
	return startDriver()
}

type Request struct {
	P       Profile
	Version int
	Mode    string
}

func action(w http.ResponseWriter, r *http.Request, op string) (any, error) {
	if op == "upload" {
		return upload(w, r)
	}
	var q Request
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 5<<20)).Decode(&q); e != nil {
		return nil, e
	}
	if op == "focus" {
		select {
		case activate <- struct{}{}:
		default:
		}
		return nil, nil
	}
	if op == "loginStatus" {
		return startupState(), nil
	}
	var usb string
	if op == "health" {
		usb = displayState()
	}
	mu.Lock()
	defer mu.Unlock()
	p := q.P
	if op == "restore" && displayActive() {
		return nil, fmt.Errorf("Native Ausgabe zuerst stoppen / Stop native output first")
	}
	switch op {
	case "validate", "preview", "inspect", "scan", "live":
		p = db.resolveSensors(p)
	}
	switch op {
	case "health":
		return health(db.resolveSensors(p), usb), nil
	case "backups":
		return backupList()
	case "checkpoint", "restore", "retention":
		if q.Version != db.Version {
			return nil, fmt.Errorf("In anderem Fenster geändert · neu laden")
		}
		switch op {
		case "checkpoint":
			if err := checkpoint("manual"); err != nil {
				return nil, err
			}
		case "retention":
			n, err := strconv.Atoi(q.Mode)
			if err != nil || n < 3 || n > 50 {
				return nil, fmt.Errorf("3–50")
			}
			if err = write(retentionFile, strconv.Itoa(n)); err != nil {
				return nil, err
			}
		case "restore":
			return nil, restorePoint(q.Mode)
		}
		if err := trimPoints(); err != nil {
			return nil, err
		}
		return backupList()

	case "outputPlan":
		return map[string]bool{"Compatibility": !offline && displayHash != "" && stockMode(p) == ""}, nil
	case "displayStatus":
		return displayStatus(), nil
	case "displayStart":
		if q.Version != db.Version {
			return nil, fmt.Errorf("Neu laden / Reload")
		}
		err := displayStart(p, q.Mode)
		return displayStatus(), err
	case "displayStop":
		err := stopAndRemember()
		return displayStatus(), err
	case "stopDriver":
		if displayActive() {
			err := stopAndRemember()
			return map[string]any{"Driver": false, "PlatformInfo": platformInfo()}, err
		}
		if q.Mode != "stop" && q.Mode != "force" {
			return nil, fmt.Errorf("Invalid stop mode")
		}
		force, err := stopRenderer(q.Mode == "force")
		if err != nil {
			return nil, err
		}
		return map[string]any{"ForceRequired": force, "Driver": running(), "PlatformInfo": platformInfo()}, nil
	case "language":
		if q.Mode != "de" && q.Mode != "en" {
			return nil, fmt.Errorf("Invalid language")
		}
		if db.StudioLanguage != "" {
			d := db
			d.StudioLanguage = q.Mode
			return nil, storeDB(d)
		}
		return nil, write(data+"language.txt", q.Mode)
	case "setup", "skipSetup":
		if q.Version != db.Version {
			return nil, fmt.Errorf("In anderem Fenster geändert · neu laden")
		}
		d := db
		if op == "skipSetup" {
			if d.Setup != "pending" {
				return nil, nil
			}
			d.Setup = "skipped"
		} else {
			if (q.Mode != "de" && q.Mode != "en") || !strings.HasPrefix(p.ID, "user-") || slices.ContainsFunc(d.Profiles, func(x Profile) bool { return x.ID == p.ID }) {
				return nil, fmt.Errorf("Profilname oder ID ungültig")
			}
			if err := validate(d.resolveSensors(p)); err != nil {
				return nil, err
			}
			if err := checkpoint("setup"); err != nil {
				return nil, err
			}
			if err := trimPoints(); err != nil {
				return nil, err
			}
			d.Profiles = append(slices.Clone(d.Profiles), p)
			d.Setup = "completed"
			d.StudioLanguage = q.Mode
		}
		return nil, save(d)
	case "state":
		lang := "de"
		if contents(data+"language.txt") == "en" {
			lang = "en"
		}
		if db.StudioLanguage == "de" || db.StudioLanguage == "en" {
			lang = db.StudioLanguage
		}
		root, _ := os.Getwd()
		return map[string]any{"DataDir": root, "UILanguage": lang, "FPSLaunch": fpsLaunch, "Platform": runtime.GOOS, "Offline": offline, "PlatformInfo": platformInfo(), "Builtins": builtins(), "DB": db, "Media": library(), "Columns": columns, "Issue": issue, "NativeDisplay": displayStatus(), "Driver": running(), "Atlas": atlas(), "Classic": classicTemplates(), "Factory": atlasDefaults(), "Log": logfile}, nil
	case "save", "apply", "delete", "global", "clearGlobal", "manage":
		if q.Version != db.Version {
			return nil, fmt.Errorf("In anderem Fenster geändert · neu laden")
		}
		if op == "manage" {
			return nil, manageProfile(q.Mode, p)
		}
		if op == "apply" && !offline && displayHash != "" && stockMode(p) == "" && q.Mode != "compatibility" {
			return nil, fmt.Errorf("Kompatibilitätsmodus bestätigen / Confirm compatibility mode")
		}
		return nil, persist(p, op)
	case "validate":
		return nil, validate(p)
	case "preview":
		if e := validate(p); e != nil {
			return nil, e
		}
		return preview(p, q.Mode)
	case "reset":
		high = values{}
		next = time.Time{}
		logfile = ""
		return nil, nil
	case "scan", "inspect":
		if e := validateEndpoint(p); e != nil {
			return nil, e
		}
		raw, e := fetchSensors(p)
		if e != nil {
			return nil, e
		}
		v, list, err := extract(raw, p)
		if op == "inspect" {
			var meta struct{ Info string }
			if native(p) {
				_ = json.Unmarshal(raw, &meta)
			}
			return map[string]any{"List": list, "Info": meta.Info, "V": v, "Status": sensorStatus(p, v), "Max": high, "Issue": issue, "Log": logfile}, err
		}
		return list, err
	case "live":
		if e := validateEndpoint(p); e != nil {
			return nil, e
		}
		v, s := live, status
		if db.Active == nil || (!db.Active.Log && !dynamic(*db.Active)) || db.Active.C["lhm"] != p.C["lhm"] || db.Active.C["lhm_url"] != p.C["lhm_url"] || !maps.Equal(db.Active.Bindings, p.Bindings) || !maps.Equal(db.Active.pins(), p.pins()) {
			v, s = measure(p)
		}
		return map[string]any{"V": v, "Status": s, "Max": high, "Issue": issue, "Log": logfile}, nil
	case "quit":
		if (displaySession != nil && displayActive()) || running() {
			select {
			case closeEditor <- struct{}{}:
			default:
			}
			return map[string]bool{"Background": true}, nil
		}
		select {
		case stop <- true:
		default:
		}
		return nil, nil
	case "login":
		if offline || (q.Mode != "on" && q.Mode != "off") {
			return nil, fmt.Errorf("startup.invalid")
		}
		want := q.Mode
		before := startupState()
		if before == want {
			return want, nil
		}
		if before == "unknown" || before == "multiple" {
			return nil, fmt.Errorf("startup.unknown")
		}
		if err := login(want == "on"); err != nil {
			return nil, err
		}
		after := startupState()
		if after != want {
			return nil, fmt.Errorf("startup.verify")
		}
		return after, nil
	}
	return nil, fmt.Errorf("Unbekannte Aktion")
}
func validateEndpoint(p Profile) error {
	if !native(p) && !addrRE.MatchString(p.C["lhm_url"]) {
		return fmt.Errorf("Nur lokaler LHM-Port")
	}
	return nil
}
func handler(host, prefix string) http.Handler {
	sub, _ := fs.Sub(web, "web")
	static := http.StripPrefix(prefix, http.FileServerFS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if bridgeURL != "" && r.Method == "GET" && "http://"+r.Host+r.URL.Path == bridgeURL && r.Host == host && nativeSensors != nil {
			b, e := nativeSensors()
			if e != nil {
				http.Error(w, "hwmon", 503)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
			return
		}
		if r.Host == host && r.Method == "GET" && redeemTicket(r.URL.Path) {
			http.Redirect(w, r, prefix, http.StatusSeeOther)
			return
		}
		if r.Host != host || !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if strings.HasPrefix(path, "api/") {
			if r.Method != "POST" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-Studio") != "1" {
				http.Error(w, "Lokal", 403)
				return
			}
			v, e := action(w, r, path[4:])
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			if b, ok := v.([]byte); ok {
				w.Header().Set("Content-Type", "image/png")
				w.Write(b)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(v)
			return
		}
		if strings.HasPrefix(path, "thumb/") {
			thumb(w, r, path[6:])
			return
		}
		if strings.HasPrefix(path, "BG/") {
			if !mediaOK(path) {
				http.NotFound(w, r)
				return
			}
			f, e := os.OpenInRoot("BG", path[3:])
			if e != nil {
				http.NotFound(w, r)
				return
			}
			defer f.Close()
			http.ServeContent(w, r, path, time.Time{}, f)
			return
		}
		if strings.HasSuffix(path, ".js") {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		static.ServeHTTP(w, r)
	})
}
func main() {
	if serviceEntry() {
		return
	}
	if runtime.GOOS == "windows" && len(os.Args) == 2 && os.Args[1] == "--startup-check" {
		return
	}
	startup("main: entered")
	if len(os.Args) == 2 && os.Args[1] == "--studio-window" {
		runWindow()
		return
	}
	browserOnly = slices.Contains(os.Args, "--browser")
	exe, _ := os.Executable()
	if e := preparePlatform(exe); e != nil {
		alert(e.Error())
		return
	}
	if !admin(exe) {
		startup("main: requesting elevation")
		return
	}
	lock, ok := once()
	if !ok {
		startup("main: existing instance")
		secondLaunch()
		return
	}
	defer lock()
	if runtime.GOOS == "windows" && verifyDriver() != nil {
		alert("TrofeoStudio.exe direkt neben trofeo_lcd.exe in deinen entpackten Trofeo-Ordner legen.\n" + verifyDriver().Error())
		return
	}
	if err := os.MkdirAll("BG", 0755); err != nil {
		alert(err.Error())
		return
	}
	installAtlas(filepath.Dir(exe))
	if e := load(); e != nil {
		alert(e.Error())
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		alert(e.Error())
		return
	}
	host := l.Addr().String()
	prefix := "/" + rand.Text() + "/"
	u := "http://" + host + prefix
	if err := write(data+"session", u); err != nil {
		alert(err.Error())
		return
	}
	defer os.Remove(data + "session")
	if e := startPlatform(host); e != nil {
		alert(e.Error())
		return
	}
	defer stopPlatform()
	defer func() { mu.Lock(); defer mu.Unlock(); _ = displayStop() }()
	server := http.Server{Handler: handler(host, prefix), ReadHeaderTimeout: 5 * time.Second}
	go server.Serve(l)
	go tick()
	runEditorSessions(exe, u)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	server.Shutdown(ctx)
	mu.Lock()
	defer mu.Unlock()
	if db.Active != nil && current() && dynamic(*db.Active) {
		p := db.Active
		write(p.activeFile(), draw(p.Layout, nil, nil, p.Warn, "STUDIO AUS"))
	}
}
