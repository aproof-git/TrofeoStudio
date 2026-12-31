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
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "--studio-window")
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+root, "STUDIO_TEST_COLD_WEBVIEW=1")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// EOF tells runWindow to post its normal stop message. Give the
	// controller time to close before canceling a stuck process.
	defer func() {
		in.Close()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("desktop process: %v", err)
			}
		case <-time.After(8 * time.Second):
			cancel()
			<-done
			t.Error("desktop did not stop after stdin EOF")
		}
		// BrowserMetrics may outlive the controller. Only touch this test's
		// isolated profile, never a user's WebView2 processes or data.
		profile := filepath.Join(root, "TrofeoStudio", "WebView2-HF2")
		deadline := time.Now().Add(12 * time.Second)
		for {
			err := os.RemoveAll(profile)
			if err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Errorf("WebView2 cleanup: %v", err)
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
	fmt.Fprintln(in, server.URL+prefix, "de", false)
	log := filepath.Join(root, "TrofeoStudio", "startup.log")
	for deadline := time.Now().Add(65 * time.Second); time.Now().Before(deadline); {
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
