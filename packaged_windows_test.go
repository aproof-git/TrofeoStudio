package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/go-webview2/webviewloader"
)

// Exercise the packaged Win32 message loop, WebView2 and real editor without UAC or hardware.
func TestPackagedDesktop(t *testing.T) {
	exe := os.Getenv("STUDIO_TEST_EXE")
	if exe == "" {
		t.Skip("set STUDIO_TEST_EXE to the packaged executable")
	}
	if v, e := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); e != nil || v == "" {
		t.Skip("WebView2 runtime unavailable")
	}
	root := t.TempDir()
	t.Chdir(root)
	old := db
	defer func() { db = old }()
	if err := load(); err != nil {
		t.Fatal(err)
	}
	prefix := "/" + rand.Text() + "/"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler(r.Host, prefix).ServeHTTP(w, r) }))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "--studio-window")
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+root)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { in.Close(); cancel(); cmd.Wait() }()
	fmt.Fprintln(in, server.URL+prefix, "de", false)
	log := filepath.Join(root, "TrofeoStudio", "startup.log")
	for i := 0; i < 230; i++ {
		s := contents(log)
		if strings.Contains(s, "window: UI ready") {
			return
		}
		if strings.Contains(s, "window: failed") || strings.Contains(s, "window: UI timeout") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("editor did not confirm startup", contents(log))
}
