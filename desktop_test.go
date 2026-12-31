package main

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDesktopFocus(t *testing.T) {
	for _, s := range []string{"http://127.0.0.1:80/", "http://localhost:3000/" + rand.Text() + "/", "file:///tmp/x", "http://127.0.0.1:3000/" + rand.Text() + "/api/quit"} {
		if wake(s) {
			t.Fatal("unexpected session")
		}
	}
	prefix := "/" + rand.Text() + "/"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler(r.Host, prefix).ServeHTTP(w, r) }))
	defer server.Close()
	if !wake(server.URL + prefix) {
		t.Fatal("second launch failed")
	}
	select {
	case <-activate:
	default:
		t.Fatal("no focus request")
	}
	res, e := http.Post(server.URL+prefix+"api/focus", "application/json", strings.NewReader("{}"))
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("untrusted request: %d", res.StatusCode)
	}
}
func TestDesktopBounds(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(data, 0700); err != nil {
		t.Fatal(err)
	}
	want := bounds{-800, 0, 800, 540}
	want.save()
	if loadBounds() != want {
		t.Fatal("position not restored")
	}
	bounds{0, 0, 0, 540}.save()
	if loadBounds() != want {
		t.Fatal("invalid bounds saved")
	}
}

func TestOneTimeWindowLaunch(t *testing.T) {
	path := issueTicket()
	if redeemTicket(path+"/") || !redeemTicket(path) || redeemTicket(path) {
		t.Fatal("one-time launch ticket")
	}
}
