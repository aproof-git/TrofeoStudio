package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"time"
)

func printOnly() bool        { return false }
func desktopAvailable() bool { return true }
func hasTray() bool          { return true }

// Use only the two WebView2 events we handle. The generated pkg/webview2
// package registers unrelated callbacks with Go strings at init, which
// Windows syscall.NewCallback rejects before main can run.
type navigationSink interface{ starting(*eventArgs) }
type popupSink interface{ popup(*eventArgs) }
type policy struct{ local string }
type eventArgs struct{ table *[9]edge.ComProc }

func init() {
	combridge.RegisterVTable[combridge.IUnknown, navigationSink]("{9ADBE429-F36D-432B-9DDC-F8881FBD76E3}",
		func(this, _ uintptr, a *eventArgs) uintptr {
			combridge.Resolve[navigationSink](this).starting(a)
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, popupSink]("{D4C185FE-C81C-4989-97AF-2D3FA7AB5651}",
		func(this, _ uintptr, a *eventArgs) uintptr {
			combridge.Resolve[popupSink](this).popup(a)
			return 0
		})
}

func (a *eventArgs) uri() string {
	var p *uint16
	hr, _, _ := a.table[3].Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(&p)))
	if hr != 0 || p == nil {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(p))
	return windows.UTF16PtrToString(p)
}
func (a *eventArgs) initiated(slot int) bool {
	var user int32
	hr, _, _ := a.table[slot].Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(&user)))
	return hr == 0 && user != 0
}
func (p *policy) starting(a *eventArgs) {
	dest := a.uri()
	if dest == p.local || strings.HasPrefix(dest, p.local+"#") {
		return
	}
	startup("window: blocked navigation")
	a.table[8].Call(uintptr(unsafe.Pointer(a)), 1) // put_Cancel
	if a.initiated(4) {
		openLink(dest)
	}
}
func (p *policy) popup(a *eventArgs) {
	a.table[6].Call(uintptr(unsafe.Pointer(a)), 1) // put_Handled
	if a.initiated(8) {
		openLink(a.uri())
	}
}

// Slot order follows ICoreWebView2 and ICoreWebView2Controller, including IUnknown.
type webViewMethods struct {
	first                 [7]edge.ComProc
	addNavigationStarting edge.ComProc
	middle                [36]edge.ComProc
	addNewWindowRequested edge.ComProc
}

func installPolicy(core *edge.ICoreWebView2, u string) error {
	methods := *(**webViewMethods)(unsafe.Pointer(core))
	rules := &policy{u}
	nav := combridge.New[navigationSink](rules)
	defer nav.Close()
	popup := combridge.New[popupSink](rules)
	defer popup.Close()
	var token int64
	for _, sub := range []struct {
		add     edge.ComProc
		handler uintptr
	}{
		{methods.addNavigationStarting, nav.Ref()}, {methods.addNewWindowRequested, popup.Ref()},
	} {
		hr, _, _ := sub.add.Call(uintptr(unsafe.Pointer(core)), sub.handler, uintptr(unsafe.Pointer(&token)))
		if hr != 0 {
			return syscall.Errno(hr)
		}
	}
	return nil
}
func closeWebView(c *edge.ICoreWebView2Controller) {
	methods := *(**[25]edge.ComProc)(unsafe.Pointer(c))
	methods[24].Call(uintptr(unsafe.Pointer(c)))
}

type windowClass struct {
	Size, Style                   uint32
	Proc                          uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
	Small                         uintptr
}
type message struct {
	Hwnd    uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

var user32 = windows.NewLazySystemDLL("user32.dll")

//go:uintptrescapes
func ui(name string, args ...uintptr) uintptr {
	r, _, _ := user32.NewProc(name).Call(args...)
	return r
}

var setWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// Use the native caption, leaving accent, text and high-contrast colors to DWM.
func syncCaption(h uintptr) {
	const immersiveDarkMode = 20
	if setWindowAttribute.Find() != nil {
		return
	}
	var dark int32
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		if light, _, e := k.GetIntegerValue("AppsUseLightTheme"); e == nil && light == 0 {
			dark = 1
		}
	}
	// Unsupported systems simply retain the standard window frame.
	setWindowAttribute.Call(h, immersiveDarkMode, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))
}

func nativeWindow(u string, silent bool) error {
	startup("window: checking WebView2")
	version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil || version == "" {
		startup("window: missing WebView2")
		return fmt.Errorf("WebView2 unavailable")
	}
	startup("window: creating Win32 window")
	cache, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	view := edge.NewChromium()
	view.DataPath = filepath.Join(cache, "TrofeoStudio", "WebView2-HF2")
	view.AdditionalBrowserArgs = []string{"--disable-gpu"}
	view.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	ui("SetProcessDpiAwarenessContext", ^uintptr(3))
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	b := loadBounds()
	var work struct{ L, T, R, B int32 }
	if ui("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&work)), 0) != 0 {
		b.W = min(b.W, work.R-work.L)
		b.H = min(b.H, work.B-work.T)
		rect := [4]int32{b.X, b.Y, b.X + b.W, b.Y + 48}
		if ui("MonitorFromRect", uintptr(unsafe.Pointer(&rect)), 0) == 0 {
			b.X = work.L + (work.R-work.L-b.W)/2
			b.Y = work.T + (work.B-work.T-b.H)/2
		}
	}
	ready := false
	remember := func(h uintptr) {
		if !ready || ui("IsIconic", h) != 0 || ui("IsZoomed", h) != 0 || ui("IsWindowVisible", h) == 0 {
			return
		}
		var r [4]int32
		if ui("GetWindowRect", h, uintptr(unsafe.Pointer(&r[0]))) != 0 {
			b = bounds{r[0], r[1], r[2] - r[0], r[3] - r[1]}
			b.save()
		}
	}
	restore := func(h uintptr) {
		if ui("IsIconic", h) != 0 {
			ui("ShowWindow", h, 9)
		} else {
			ui("ShowWindow", h, 5)
		}
		ui("SetForegroundWindow", h)
		view.Resize()
		_ = view.Show()
		view.Focus()
	}
	proc := syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		if ready {
			switch m {
			case 0x001a, 0x031a: // WM_SETTINGCHANGE, WM_THEMECHANGED
				syncCaption(h)
			case 5: // WM_SIZE
				if w == 1 && trayReady.Load() {
					ui("ShowWindow", h, 0)
				} else if w != 1 {
					view.Resize()
				}
				return 0
			case 7:
				view.Focus()
				return 0
			case 0x232:
				remember(h)
			case 0x10: // Keep unsaved edits alive. Explicit quit goes through the Studio dialog.
				remember(h)
				if trayReady.Load() {
					ui("ShowWindow", h, 0)
				} else {
					ui("ShowWindow", h, 6)
				}
				return 0
			case 0x8001:
				restore(h)
				return 0
			case 0x8002:
				restore(h)
				view.Eval(askQuit)
				return 0
			case 0x8003:
				remember(h)
				ui("PostQuitMessage", 0)
				return 0
			}
		}
		return ui("DefWindowProcW", h, m, w, l)
	})
	img, _ := web.ReadFile("web/studio.png")
	icon := ui("CreateIconFromResourceEx", uintptr(unsafe.Pointer(&img[0])), uintptr(len(img)), 1, 0x30000, 48, 48, 0)
	cls := windowClass{Proc: proc, Instance: instance, Cursor: ui("LoadCursorW", 0, 32512), Name: ptr("TrofeoStudioDesktop"), Icon: icon, Small: icon}
	cls.Size = uint32(unsafe.Sizeof(cls))
	if ui("RegisterClassExW", uintptr(unsafe.Pointer(&cls))) == 0 {
		return fmt.Errorf("RegisterClassExW")
	}
	h := ui("CreateWindowExW", 0, uintptr(unsafe.Pointer(cls.Name)), uintptr(unsafe.Pointer(ptr("Trofeo Studio"))), 0x02cf0000, uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H), 0, 0, instance, 0)
	runtime.KeepAlive(cls)
	if h == 0 {
		return fmt.Errorf("CreateWindowExW")
	}
	defer ui("DestroyWindow", h)
	syncCaption(h)
	startup("window: WebView2 initialization")
	// The packaged desktop test always starts with an empty browser profile.
	limit := 20 * time.Second
	if os.Getenv("STUDIO_TEST_COLD_WEBVIEW") == "1" {
		limit = 60 * time.Second
	}
	timeout := time.AfterFunc(limit, func() { startup("window: UI timeout"); os.Exit(2) })
	defer timeout.Stop()
	view.SetErrorCallback(func(error) { startup("window: WebView2 error") })
	if !view.Embed(h) || view.GetController() == nil {
		return fmt.Errorf("WebView2 initialization")
	}
	defer view.ShuttingDown()
	startup("window: WebView2 embedded")
	ctl := view.GetController()
	defer closeWebView(ctl)
	raw, e := ctl.GetCoreWebView2()
	if e != nil {
		return e
	}
	defer raw.Release()
	if err := installPolicy(raw, u); err != nil {
		startup("window: navigation policy failed")
		return err
	}
	startup("window: navigation policy installed")
	settings, e := view.GetSettings()
	if e != nil {
		return e
	}
	settings.PutAreDevToolsEnabled(false)
	settings.PutAreHostObjectsAllowed(false)
	settings.PutAreDefaultContextMenusEnabled(false)
	settings.PutIsStatusBarEnabled(false)
	settings.Release()
	view.AllowExternalDrag(false)
	// Do not treat a successful Embed as proof the editor loaded.
	view.MessageCallback = func(msg string, _ *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		if msg != "studio.ui.ready" {
			return
		}
		src, err := args.GetSource()
		if err != nil || src != u || !timeout.Stop() {
			return
		}
		startup("window: UI ready")
		if !silent {
			ui("PostMessageW", h, 0x8001, 0, 0)
		}
	}
	view.NavigationCompletedCallback = func(_ *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) {
		startup("window: navigation completed")
	}
	ready = true
	view.Resize()
	if err := view.Show(); err != nil {
		return err
	}
	startup("window: navigating")
	if err := raw.Navigate(u); err != nil {
		return err
	}
	go func() {
		for cmd := range commands {
			switch cmd {
			case "focus":
				ui("PostMessageW", h, 0x8001, 0, 0)
			case "browser":
				go show(u)
			case "quit":
				ui("PostMessageW", h, 0x8002, 0, 0)
			case "stop":
				ui("PostMessageW", h, 0x8003, 0, 0)
				return
			}
		}
	}()
	var msg message
	for {

		if int32(ui("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) <= 0 {
			break
		}
		ui("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		ui("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	ready = false
	return nil
}
