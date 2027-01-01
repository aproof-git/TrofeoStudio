package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/energye/systray"
)

var sessionURL = regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]{1,5}/[A-Z2-7]{26}/$`)
var activate = make(chan struct{}, 1)
var browserOnly bool

// Edge app mode needs a command-line URL. Pass a short-lived single-use
// ticket instead of exposing the session URL in the process list.
type appTicket struct {
	path    string
	expires time.Time
}

var ticket atomic.Pointer[appTicket]

func issueTicket() string {
	t := &appTicket{"/launch/" + rand.Text(), time.Now().Add(25 * time.Second)}
	ticket.Store(t)
	return t.path
}
func redeemTicket(path string) bool {
	t := ticket.Load()
	return t != nil && t.path == path && time.Now().Before(t.expires) && ticket.CompareAndSwap(t, nil)
}
func rescueWindow(u string) {
	if runtime.GOOS == "windows" {
		address, err := url.Parse(u)
		cache, cacheErr := os.UserCacheDir()
		if cacheErr == nil && err == nil && sessionURL.MatchString(u) {
			for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
				if !filepath.IsAbs(base) {
					continue
				}
				edge := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
				if _, err := os.Stat(edge); err != nil {
					continue
				}
				cmd := exec.Command(edge, "--app=http://"+address.Host+issueTicket(), "--no-first-run", "--disable-extensions", "--user-data-dir="+filepath.Join(cache, "TrofeoStudio", "EdgeApp"))
				if cmd.Start() == nil {
					startup("server: Edge app mode")
					go cmd.Wait()
					return
				}
			}
		}
	}
	startup("server: browser fallback")
	show(u)
}

// Stage names only. Never log the private session address or profile contents.
func startup(stage string) {
	if runtime.GOOS != "windows" {
		return
	}
	folder, e := os.UserCacheDir()
	if e != nil {
		return
	}
	dir := filepath.Join(folder, "TrofeoStudio")
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	f, e := os.OpenFile(filepath.Join(dir, "startup.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		defer f.Close()
		fmt.Fprintln(f, time.Now().Format(time.RFC3339), os.Getpid(), stage)
	}
}

func wake(u string) bool {
	if !sessionURL.MatchString(u) {
		return false
	}
	req, _ := http.NewRequest("POST", u+"api/focus", strings.NewReader("{}"))
	req.Header.Set("X-Studio", "1")
	req.Header.Set("Origin", "http://"+req.Host)
	c := http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 200
}
func secondLaunch() {
	if slices.Contains(os.Args, "--silent") {
		return
	}
	for i := 0; i < 60; i++ {
		u := contents(data + "session")
		if sessionURL.MatchString(u) {
			if browserOnly || printOnly() {
				show(u)
				return
			}
			if wake(u) {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	alert("Studio reagiert nicht. / Studio is not responding.")
}

type bounds struct{ X, Y, W, H int32 }

func (b bounds) valid() bool {
	return b.W >= 600 && b.W <= 16384 && b.H >= 360 && b.H <= 16384 && b.X >= -32768 && b.X < 32768 && b.Y >= -32768 && b.Y < 32768
}
func loadBounds() bounds {
	var b bounds
	if json.Unmarshal([]byte(contents(data+"window.json")), &b) != nil || !b.valid() {
		return bounds{60, 50, 1440, 900}
	}
	return b
}
func (b bounds) save() {
	if b.valid() {
		raw, _ := json.Marshal(b)
		_ = write(data+"window.json", string(raw))
	}
}
func language() string {
	mu.Lock()
	defer mu.Unlock()
	if db.StudioLanguage == "en" || db.StudioLanguage == "" && contents(data+"language.txt") == "en" {
		return "en"
	}
	return "de"
}

// Keep the renderer and HTTP session alive if a system webview is unavailable.
// Keep the sensor loop and USB owner alive while the editor is closed.
func runEditorSessions(exe, u string) {
	silent := slices.Contains(os.Args, "--silent")
	for {
		done, finished := make(chan struct{}), make(chan struct{})
		go desktopSession(exe, u, done, finished, silent)
		select {
		case <-stop:
			close(done)
			<-finished
			return
		case <-closeEditor:
			close(done)
			<-finished
		}
	wait:
		for {
			select {
			case <-stop:
				return
			case <-closeEditor:
				continue
			case <-activate:
				silent = false
				break wait
			}
		}
	}
}

func desktopSession(exe, u string, done <-chan struct{}, finished chan<- struct{}, silent bool) {
	defer close(finished)
	if browserOnly || printOnly() || !desktopAvailable() {
		if !silent {
			show(u)
		}
		for {
			select {
			case <-done:
				return
			case <-activate:
				show(u)
			}
		}
	}
	if runtime.GOOS == "windows" && slices.Contains(os.Args, "--app-window") {
		fallbackSession(u, silent, done)
		return
	}
	lang := language()
	startup("server: starting window")
	cmd := exec.Command(exe, "--studio-window")
	if runtime.GOOS == "linux" {
		cmd.Stderr = os.Stderr
	}
	in, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err == nil {
		exited := make(chan error, 1)
		go func() { exited <- cmd.Wait() }()
		defer in.Close()
		fmt.Fprintln(in, u, lang, silent)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-done:
				in.Close()
				select {
				case <-exited:
				case <-time.After(3 * time.Second):
					cmd.Process.Kill()
					<-exited
				}
				return
			case <-activate:
				silent = false
				fmt.Fprintln(in, "focus")
			case <-tick.C:
				if l := language(); l != lang {
					lang = l
					fmt.Fprintln(in, l)
				}
			case err = <-exited:
				goto fallback
			}
		}
	}
fallback:
	startup("server: native window unavailable")
	select {
	case <-done:
		return
	default:
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Desktop unavailable, using browser:", err)
	}
	fallbackSession(u, silent, done)
}
func fallbackSession(u string, silent bool, done <-chan struct{}) {
	if !silent {
		rescueWindow(u)
	}
	for {
		select {
		case <-done:
			return
		case <-activate:
			rescueWindow(u)
		}
	}
}

var commands = make(chan string, 16)
var trayReady atomic.Bool

func sendUI(s string) {
	select {
	case commands <- s:
	default:
	}
}
func tray(lang string, changes <-chan string) {
	runtime.LockOSThread()
	systray.Run(func() {
		icon := "web/studio.png"
		if runtime.GOOS == "windows" {
			icon = "web/studio.ico"
		}
		buf, _ := web.ReadFile(icon)
		systray.SetIcon(buf)
		systray.SetTooltip("Trofeo Studio")
		labels := func(l string) []string {
			if l == "en" {
				return []string{"Show Studio", "Open in browser", "Quit Studio"}
			}
			return []string{"Studio anzeigen", "Im Browser öffnen", "Studio beenden"}
		}
		var items []*systray.MenuItem
		for i, s := range labels(lang) {
			act := []string{"focus", "browser", "quit"}[i]
			item := systray.AddMenuItem(s, s)
			item.Click(func() { sendUI(act) })
			items = append(items, item)
		}
		systray.SetOnClick(func(systray.IMenu) { sendUI("focus") })
		systray.SetOnDClick(func(systray.IMenu) { sendUI("focus") })
		trayReady.Store(true)
		for l := range changes {
			for i, s := range labels(l) {
				items[i].SetTitle(s)
			}
		}
	}, nil)
}

const askQuit = "document.querySelector('#quit')?.click()"

func openLink(s string) {
	link, err := url.Parse(s)
	if err == nil && link.Scheme == "https" && link.Host == "github.com" && link.User == nil && strings.HasPrefix(link.Path, "/aproof-git/TrofeoStudio/") {
		go show(s)
	}
}
func runWindow() {
	runtime.LockOSThread()
	sc := bufio.NewScanner(os.Stdin)
	var u, lang string
	var silent bool
	if !sc.Scan() {
		return
	}
	if n, err := fmt.Sscan(sc.Text(), &u, &lang, &silent); err != nil || n != 3 || !sessionURL.MatchString(u) {
		return
	}
	changes := make(chan string, 1)
	if hasTray() {
		go tray(lang, changes)
	}
	go func() {
		for sc.Scan() {
			s := sc.Text()
			switch s {
			case "focus":
				sendUI(s)
			case "de", "en":
				select {
				case changes <- s:
				default:
				}
			}
		}
		commands <- "stop"
	}()
	if err := nativeWindow(u, silent); err != nil {
		startup("window: failed")
		fmt.Fprintln(os.Stderr, err)
	}
}
func iconPath() string {
	path, _ := filepath.Abs(data + "studio.png")
	img, _ := web.ReadFile("web/studio.png")
	if write(path, string(img)) != nil {
		return ""
	}
	return path
}
