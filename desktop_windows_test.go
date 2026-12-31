package main

import (
	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"testing"
	"unsafe"
)

// Exercise registration on a Windows runner without WebView2, USB or UAC.
func TestWindowEventRegistration(t *testing.T) {
	var methods webViewMethods
	if unsafe.Offsetof(methods.addNavigationStarting) != 7*unsafe.Sizeof(uintptr(0)) || unsafe.Offsetof(methods.addNewWindowRequested) != 44*unsafe.Sizeof(uintptr(0)) {
		t.Fatal("WebView2 slots")
	}
	rules := &policy{local: "http://127.0.0.1:8080/"}
	n := combridge.New[navigationSink](rules)
	defer n.Close()
	p := combridge.New[popupSink](rules)
	defer p.Close()
	if n.Ref() == 0 || p.Ref() == 0 || combridge.Resolve[navigationSink](n.Ref()) != rules || combridge.Resolve[popupSink](p.Ref()) != rules {
		t.Fatal("event registration")
	}
	var slots [9]edge.ComProc
	var canceled, handled uintptr
	slots[3] = edge.NewComProc(func(_ uintptr, _ uintptr) uintptr { return 1 })
	slots[4] = edge.NewComProc(func(_ uintptr, _ uintptr) uintptr { return 1 })
	slots[8] = edge.NewComProc(func(_ uintptr, v uintptr) uintptr { canceled = v; return 0 })
	slots[6] = edge.NewComProc(func(_ uintptr, v uintptr) uintptr { handled = v; return 0 })
	a := &eventArgs{table: &slots}
	rules.starting(a)
	slots[8] = slots[4]
	rules.popup(a)
	if canceled != 1 || handled != 1 {
		t.Fatal("unknown navigation should be blocked")
	}
}
