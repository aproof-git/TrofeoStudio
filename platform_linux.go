package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

var noBrowser bool
var studioPath, workPath string
var cleanupSignals context.CancelFunc
var driverMu sync.Mutex
var child *exec.Cmd
var childDone chan struct{}
var stopped string

func init() {
	preparePlatform = linuxPrepare
	startPlatform = linuxStart
	stopPlatform = linuxStop
	rendererCheck = linuxVerify
	checkOutput = usbCheck
	nativeSensors = linuxRead
	platformInfo = linuxInfo
}
func linuxPrepare(exe string) error {
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	root := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(root) {
		root = filepath.Join(home, ".local/share")
	}
	root = filepath.Join(root, "trofeo-studio")
	flag.StringVar(&root, "data-dir", root, "Directory for profiles, media and configuration")
	flag.BoolVar(&browserOnly, "browser", false, "Open Studio in the default browser")
	flag.BoolVar(&noBrowser, "no-browser", false, "Print the local URL only")
	flag.BoolVar(&offline, "offline", false, "Save LCD configuration without starting a USB driver")
	flag.Bool("silent", false, "Start in the background without opening a browser")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("Unbekannte Argumente. Siehe --help")
	}
	studioPath = exe
	driver = filepath.Join(filepath.Dir(exe), "trofeo_lcd")
	workPath, e = filepath.Abs(root)
	if e != nil {
		return e
	}
	syscall.Umask(0077)
	if e = os.MkdirAll(workPath, 0700); e != nil {
		return e
	}
	info, e := os.Stat(workPath)
	if e != nil {
		return e
	}
	if info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("Datenordner muss dir gehören und darf nur für dich beschreibbar sein: %s", workPath)
	}
	nativeDefaults = true
	// Standard private logind directory. Never interpolate arbitrary paths in a Steam command.
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir == fmt.Sprintf("/run/user/%d", os.Getuid()) && os.Getenv("TROFEO_FPS_FILE") == "" {
		folder := filepath.Join(dir, "trofeo-fps")
		if os.MkdirAll(folder, 0700) == nil {
			fpsLaunch = "MANGOHUD_CONFIG=fps_only,autostart_log=1,log_interval=500,output_folder=" + folder + " mangohud %command%"
		}
	}
	return os.Chdir(workPath)
}
func once() (func(), bool) {
	f, e := os.OpenFile(".studio.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		alert(e.Error())
		return func() {}, false
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return func() {}, false
	}
	return func() { f.Close() }, true
}
func alert(s string)    { fmt.Fprintln(os.Stderr, s) }
func admin(string) bool { return true }
func show(u string) {
	fmt.Println(u)
	if noBrowser || os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	cmd := exec.Command("xdg-open", u)
	if e := cmd.Start(); e != nil {
		alert("Adresse im Browser öffnen: " + e.Error())
		return
	}
	go cmd.Wait()
}
func hide(*exec.Cmd) {}
func linuxVerify() error {
	f, e := os.Open(driver)
	if e != nil {
		return fmt.Errorf("Linux-Renderer fehlt: %w", e)
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return fmt.Errorf("trofeo_lcd ist nicht ausführbar")
	}
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return e
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != driverHash {
		return fmt.Errorf("Renderer stimmt nicht mit dem Studio-Build überein. Beide Programme aus demselben Paket verwenden")
	}
	return nil
}
func usbCheck() error {
	paths, _ := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	for _, file := range paths {
		dir := filepath.Dir(file)
		read := func(name string) string { return strings.TrimSpace(contents(filepath.Join(dir, name))) }
		if read("idVendor") != "0416" {
			continue
		}
		switch read("idProduct") {
		case "5408", "5409", "5302":
		default:
			continue
		}
		var bus, num int
		fmt.Sscan(read("busnum"), &bus)
		fmt.Sscan(read("devnum"), &num)
		dev := fmt.Sprintf("/dev/bus/usb/%03d/%03d", bus, num)
		if e := syscall.Access(dev, 6); e != nil {
			return fmt.Errorf("USB-Zugriff fehlt (%s). udev-Regel installieren und Gerät neu verbinden", dev)
		}
		return nil
	}
	return fmt.Errorf("Kein Trofeo-USB-Gerät erkannt. Vorschau und Speichern bleiben verfügbar")
}
func linuxStart(host string) error {
	bridgeURL = "http://" + host + "/" + rand.Text() + "/data.json"
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	cleanupSignals = cancel
	go func() {
		<-ctx.Done()
		select {
		case stop <- true:
		default:
		}
	}()
	if offline || displayActive() || db.Active == nil {
		return nil
	}
	if e := usbCheck(); e != nil {
		issue = e.Error()
		return nil
	}
	if e := linuxVerify(); e != nil {
		issue = e.Error()
		return nil
	}
	if native(*db.Active) && current() {
		conf := db.Active.conf()
		old := contents("trofeo.conf")
		if e := write("trofeo.conf", conf); e != nil {
			return e
		}
		d := db
		d.Hash = digest(conf)
		if e := save(d); e != nil {
			write("trofeo.conf", old)
			return e
		}
	}
	if e := startDriver(); e != nil {
		issue = e.Error()
	}
	return nil
}
func running() bool { driverMu.Lock(); defer driverMu.Unlock(); return child != nil }
func linuxInfo() string {
	driverMu.Lock()
	defer driverMu.Unlock()
	state := stopped
	if offline {
		state = "Offline · USB-Ausgabe deaktiviert"
	} else if state == "" && child == nil {
		if e := usbCheck(); e != nil {
			state = e.Error()
		}
	}
	return "Linux · " + workPath + " · " + state
}
func startDriver() error {
	if offline {
		return nil
	}
	driverMu.Lock()
	defer driverMu.Unlock()
	if child != nil {
		return nil
	}
	file, e := os.OpenFile(data+"renderer.log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer file.Close()
	cmd := exec.Command(driver, "--config", filepath.Join(workPath, "trofeo.conf"))
	cmd.Env = append(os.Environ(), "TROFEO_LAYOUTS_DIR="+filepath.Join(workPath, "layouts"))
	cmd.Stdout = file
	cmd.Stderr = file
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if e = cmd.Start(); e != nil {
		return e
	}
	stopped = ""
	child = cmd
	done := make(chan struct{})
	childDone = done
	go func() {
		e := cmd.Wait()
		driverMu.Lock()
		defer driverMu.Unlock()
		if child == cmd {
			child = nil
			stopped = "Renderer beendet · StudioData/renderer.log prüfen"
			if e != nil {
				stopped += " (" + e.Error() + ")"
			}
		}
		close(done)
	}()
	return nil
}
func linuxStop() {
	if cleanupSignals != nil {
		cleanupSignals()
	}
	if force, err := stopRenderer(false); force || err != nil {
		_, _ = stopRenderer(true)
	}
}

// Stopping the display must not cancel the Studio signal handler.
func stopRenderer(force bool) (bool, error) {
	driverMu.Lock()
	cmd, done := child, childDone
	driverMu.Unlock()
	if cmd == nil {
		return false, nil
	}
	var err error
	if force {
		err = cmd.Process.Kill()
	} else {
		err = cmd.Process.Signal(syscall.SIGTERM)
	}
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return false, err
	}
	select {
	case <-done:
		driverMu.Lock()
		if childDone == done {
			stopped = ""
		}
		driverMu.Unlock()
		return false, nil
	case <-time.After(5 * time.Second):
		if force {
			return false, fmt.Errorf("Renderer timeout")
		}
		return true, nil
	}
}
func desktopArg(s string) (string, error) {
	if strings.ContainsAny(s, "\r\n\t") {
		return "", fmt.Errorf("Ungültiger Pfad")
	}
	return "\"" + strings.NewReplacer("\\", "\\\\\\\\", "\"", "\\\\\"", "`", "\\\\`", "$", "\\\\$", "%", "%%").Replace(s) + "\"", nil
}
func login(enable bool) error {
	root, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	file := filepath.Join(root, "autostart/trofeo-studio.desktop")
	if !enable {
		e = os.Remove(file)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if offline {
		return fmt.Errorf("Autostart nur im normalen Betrieb")
	}
	if e = os.MkdirAll(filepath.Dir(file), 0700); e != nil {
		return e
	}
	exe, e := desktopArg(studioPath)
	if e != nil {
		return e
	}
	dir, e := desktopArg(workPath)
	if e != nil {
		return e
	}
	return write(file, "[Desktop Entry]\nType=Application\nName=Trofeo Studio\nExec="+exe+" --silent --data-dir "+dir+"\nTerminal=false\n")
}

func startupState() string {
	root, e := os.UserConfigDir()
	if e != nil {
		return "unknown"
	}
	b, e := os.ReadFile(filepath.Join(root, "autostart/trofeo-studio.desktop"))
	if os.IsNotExist(e) {
		return "off"
	}
	if e != nil {
		return "unknown"
	}
	exe, e := desktopArg(studioPath)
	if e != nil {
		return "unknown"
	}
	dir, e := desktopArg(workPath)
	if e != nil {
		return "unknown"
	}
	expected := "[Desktop Entry]\nType=Application\nName=Trofeo Studio\nExec=" + exe + " --silent --data-dir " + dir + "\nTerminal=false\n"
	if string(b) == expected {
		return "on"
	}
	return "mismatch"
}
func displayState() string {
	if offline {
		return "unknown"
	}
	if e := usbCheck(); e != nil {
		if strings.Contains(e.Error(), "udev") {
			return "permission"
		}
		return "missing"
	}
	return "connected"
}
