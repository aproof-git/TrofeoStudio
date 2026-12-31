package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDisplayOptions(t *testing.T) {
	for _, a := range gallery {
		for _, o := range []string{"portrait", "landscape"} {
			args, err := displayOptions(a.ID + "/" + o + "/24/420")
			if err != nil || args[3] != a.Name || args[2] != o {
				t.Fatal(args, err)
			}
		}
	}
	for _, s := range []string{"../portrait/24/420", "duel/portrait/60/420", "duel/portrait/24/444", "duel/portrait/24/420/../", "duel/vertical/24/420"} {
		if _, e := displayOptions(s); e == nil {
			t.Fatal(s)
		}
	}
	p := Profile{C: Config{"lhm": "true"}, Bindings: map[string]string{"RAD": "off"}}
	m := displayValues(p, values{"CPU": 53.2, "GPU1": 0})
	if m["cpu_temp"] != 53.2 || m["GPU1"] != 0.0 || m["RAD"] != nil {
		t.Fatal(m)
	}
	if _, ok := m["RAD"]; !ok {
		t.Fatal("missing explicit disable")
	}
}
func TestDisplayChild(t *testing.T) {
	if os.Getenv("STUDIO_TEST_PIPE") != "1" {
		return
	}
	s := bufio.NewScanner(os.Stdin)
	if !s.Scan() || s.Text() != "{}" {
		os.Exit(2)
	}
	fmt.Println("READY")
	for s.Scan() {
	}
	os.Exit(0)
}
func TestDisplayLifecycle(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestDisplayChild$")
	cmd.Env = append(os.Environ(), "STUDIO_TEST_PIPE=1")
	defer displayStop()
	if err := launchDisplay(cmd, Profile{}, "test"); err != nil {
		t.Fatal(err)
	}
	if !displayActive() {
		t.Fatal("missing status")
	}
	for _, op := range []string{"apply", "restore"} {
		if _, e := action(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}")), op); e == nil || !strings.Contains(e.Error(), "native output") {
			t.Fatal(e)
		}
	}
	if _, err := action(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}")), "quit"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-closeEditor:
		if !displayActive() {
			t.Fatal("quit stopped display")
		}
	default:
		t.Fatal("editor not closed")
	}
	if err := displayStop(); err != nil || displayActive() {
		t.Fatal(err)
	}
}
