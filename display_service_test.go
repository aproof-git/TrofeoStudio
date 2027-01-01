package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestServiceRequest(t *testing.T) {
	p := Profile{C: Config{"lhm": "true", "lhm_url": "http://127.0.0.1:8085", "background": "ignored"}, Top: "fan4", Bindings: map[string]string{"RAD": "id1"}}
	encode := func(mode string) string {
		arg, e := serviceRequest(mode, p)
		if e != nil {
			t.Fatal(e)
		}
		return arg
	}
	mode := "duel/portrait/24/420"
	q, args, e := parseServiceRequest(encode(mode))
	if e != nil || q.C["background"] != "" || q.Top != p.Top || q.Bindings["RAD"] != "id1" || args[3] != "Duel" {
		t.Fatal(e, q, args)
	}
	for _, arg := range []string{"!", encode("../../outside")} {
		if _, _, e := parseServiceRequest(arg); e == nil {
			t.Fatal("invalid request accepted")
		}
	}
	p.C["lhm_url"] = "https://example.org"
	if _, _, e := parseServiceRequest(encode(mode)); e == nil {
		t.Fatal("non-local source accepted")
	}
}
func TestServiceWorkerStop(t *testing.T) {
	if serviceMarker != ".studio-install" {
		t.Skip("Linux status fixture")
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	cmd := exec.Command(os.Args[0], "-test.run=^TestServiceUSBMock$")
	cmd.Env = append(os.Environ(), "TROFEO_SERVICE_MOCK=1")
	if err := launchDisplay(cmd, Profile{}, "Duell"); err != nil {
		t.Fatal(err)
	}
	defer displayStop()
	writeStats()
	if readStats(os.Getpid()).Label != "Duell" || readStats(0).Label == "Duell" {
		t.Fatal("incorrect service identity")
	}
	stopCh := make(chan struct{})
	result := make(chan error, 1)
	go func() { result <- serveDisplay(stopCh) }()
	close(stopCh)
	select {
	case e := <-result:
		if e != nil || displaySession != nil {
			t.Fatal(e)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("service stop timeout")
	}
	if _, e := os.Stat(statsFile(false)); !os.IsNotExist(e) {
		t.Fatal("stale status")
	}
}
func TestServiceUSBMock(t *testing.T) {
	if os.Getenv("TROFEO_SERVICE_MOCK") != "1" {
		return
	}
	os.Stdout.WriteString("READY\nRATE 24.00\n")
	buf := make([]byte, 128)
	for {
		if _, e := os.Stdin.Read(buf); e != nil {
			return
		}
	}
}
