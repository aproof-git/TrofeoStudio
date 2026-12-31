package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ebitengine/purego"
	"github.com/godbus/dbus/v5"
)

func desktopAvailable() bool { return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" }
func printOnly() bool        { return noBrowser }
func hasTray() bool {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		return false
	}
	c, e := dbus.ConnectSessionBus()
	if e != nil {
		return false
	}
	defer c.Close()
	var ok bool
	return c.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&ok) == nil && ok
}

// Resolve the system ABI only in the window process. Headless builds and
// browser sessions don't depend on GTK development packages or a display.
func nativeWindow(u string, silent bool) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("WebKitGTK: %v", p)
		}
	}()
	lib, e := purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if e != nil {
		return e
	}
	bind := func(f any, name string) { purego.RegisterLibFunc(f, lib, name) }
	var initGTK func(uintptr, uintptr) int32
	var windowNew func(int32) uintptr
	var viewNew func() uintptr
	var setTitle, load func(uintptr, string)
	var add func(uintptr, uintptr)
	var connect func(uintptr, string, uintptr, uintptr, uintptr, int32) uint64
	var size, move func(uintptr, int32, int32)
	var getSize, getPos func(uintptr, *int32, *int32)
	var width, height func() int32
	var showAll, hideWindow, present, deiconify, iconify, focus, ignore func(uintptr)
	var icon func(uintptr, string, uintptr) int32
	var events func(int32) int32
	var eval func(uintptr, string, uintptr, uintptr, uintptr)
	var request func(uintptr) uintptr
	var uri func(uintptr) string
	var gesture func(uintptr) int32
	var navAction func(uintptr) uintptr
	var state func(uintptr) uint32
	var gdkWindow func(uintptr) uintptr
	bind(&initGTK, "gtk_init_check")
	bind(&windowNew, "gtk_window_new")
	bind(&viewNew, "webkit_web_view_new")
	bind(&setTitle, "gtk_window_set_title")
	bind(&load, "webkit_web_view_load_uri")
	bind(&add, "gtk_container_add")
	bind(&connect, "g_signal_connect_data")
	bind(&size, "gtk_window_set_default_size")
	bind(&move, "gtk_window_move")
	bind(&getSize, "gtk_window_get_size")
	bind(&getPos, "gtk_window_get_position")
	bind(&width, "gdk_screen_width")
	bind(&height, "gdk_screen_height")
	bind(&showAll, "gtk_widget_show_all")
	bind(&hideWindow, "gtk_widget_hide")
	bind(&present, "gtk_window_present")
	bind(&deiconify, "gtk_window_deiconify")
	bind(&iconify, "gtk_window_iconify")
	bind(&focus, "gtk_widget_grab_focus")
	bind(&icon, "gtk_window_set_icon_from_file")
	bind(&events, "gtk_main_iteration_do")
	bind(&eval, "webkit_web_view_run_javascript")
	bind(&request, "webkit_navigation_action_get_request")
	bind(&uri, "webkit_uri_request_get_uri")
	bind(&gesture, "webkit_navigation_action_is_user_gesture")
	bind(&navAction, "webkit_navigation_policy_decision_get_navigation_action")
	bind(&ignore, "webkit_policy_decision_ignore")
	bind(&state, "gdk_window_get_state")
	bind(&gdkWindow, "gtk_widget_get_window")
	if initGTK(0, 0) == 0 {
		return fmt.Errorf("GTK display unavailable")
	}
	win, view := windowNew(0), viewNew()
	if win == 0 || view == 0 {
		return fmt.Errorf("GTK window unavailable")
	}
	setTitle(win, "Trofeo Studio")
	if file := iconPath(); file != "" {
		icon(win, file, 0)
	}
	b := loadBounds()
	w, h := width(), height()
	b.W = min(b.W, max(600, w-32))
	b.H = min(b.H, max(360, h-80))
	size(win, b.W, b.H)
	move(win, max(0, min(b.X, w-b.W)), max(0, min(b.Y, h-b.H-40)))
	add(win, view)
	visible := false
	restore := func() { visible = true; showAll(win); deiconify(win); present(win); focus(view) }
	remember := func() {
		if !visible {
			return
		}
		if g := gdkWindow(win); g != 0 && state(g)&(2|4|16) == 0 {
			var r bounds
			getSize(win, &r.W, &r.H)
			getPos(win, &r.X, &r.Y)
			if r != b && r.valid() {
				b = r
				b.save()
			}
		}
	}
	defer remember()
	minimize := func() {
		remember()
		if trayReady.Load() {
			visible = false
			hideWindow(win)
		} else {
			iconify(win)
		}
	}
	connect(win, "delete-event", purego.NewCallback(func(_, _, _ uintptr) uintptr { minimize(); return 1 }), 0, 0, 0)
	connect(view, "decide-policy", purego.NewCallback(func(_ uintptr, d uintptr, kind int32, _ uintptr) uintptr {
		if kind != 0 && kind != 1 {
			return 0
		}
		a := navAction(d)
		dest := uri(request(a))
		if kind == 0 && (dest == u || strings.HasPrefix(dest, u+"#")) {
			return 0
		}
		ignore(d)
		if gesture(a) != 0 {
			openLink(dest)
		}
		return 1
	}), 0, 0, 0)
	crashed := false
	connect(view, "web-process-terminated", purego.NewCallback(func(_ uintptr, _ int32, _ uintptr) uintptr { crashed = true; return 0 }), 0, 0, 0)
	load(view, u)
	if !silent {
		restore()
	}
	next := time.Now().Add(time.Second)
	for !crashed {
		for i := 0; i < 32; i++ {
			if events(0) == 0 {
				break
			}
		}
		select {
		case cmd := <-commands:
			switch cmd {
			case "focus":
				restore()
			case "browser":
				go show(u)
			case "quit":
				restore()
				eval(view, askQuit, 0, 0, 0)
			case "stop":
				return nil
			}
		case <-time.After(12 * time.Millisecond):
		}
		if time.Now().After(next) {
			if g := gdkWindow(win); visible && g != 0 && state(g)&2 != 0 && trayReady.Load() {
				minimize()
			}
			remember()
			next = time.Now().Add(time.Second)
		}
	}
	return fmt.Errorf("WebKit process terminated")
}
