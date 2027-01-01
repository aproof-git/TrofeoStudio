package main

import (
	"context"

	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

var noBrowser bool
var studioPath, workPath string
var cleanupSignals context.CancelFunc

func init() {
	preparePlatform = linuxPrepare
	startPlatform = linuxStart
	stopPlatform = linuxStop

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
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	cleanupSignals = cancel
	go func() {
		<-ctx.Done()
		select {
		case stop <- true:
		default:
		}
	}()
	resumeNative()
	return nil
}
func linuxInfo() string { return "Linux · " + workPath }
func linuxStop() {
	if cleanupSignals != nil {
		cleanupSignals()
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
