package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPersonalLibrary(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("BG/Studio", 0700); err != nil {
		t.Fatal(err)
	}
	pic := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for i := range 4 {
		for j := range 3 {
			pic.Set(i, j, color.RGBA{R: 246, A: 255})
		}
	}
	for _, ext := range []string{"png", "gif", "jpg"} {
		name := "BG/Studio/Grüße." + ext
		var b bytes.Buffer
		var err error
		switch ext {
		case "png":
			err = png.Encode(&b, pic)
		case "jpg":
			err = jpeg.Encode(&b, pic, nil)
		case "gif":
			err = gif.Encode(&b, pic, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(name, b.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		for _, o := range []string{"portrait", "landscape"} {
			p := Profile{Layout: "rect x=0 y=0 w=1 h=1 color=#000000 opacity=0", C: Config{"background": name, "orientation": o, "layout": "custom", "background_fit": "cover", "background_offset_x": "-2", "background_position": "top-right", "background_dim": "10"}}
			mode := nativeMode(p)
			if !strings.HasPrefix(mode, "classic/"+o+"/") || stockMode(p) != "" {
				t.Fatal("route", mode)
			}
			req, err := serviceRequest(mode, p)
			if err != nil {
				t.Fatal(err)
			}
			q, next, err := refreshDisplayOptions(req, "current/keep/30/422")
			if err != nil || next != "classic/"+o+"/30/422" || q.C["background"] != name {
				t.Fatal(err, q, next)
			}
			req, err = serviceRequest(next, q)
			if err != nil {
				t.Fatal(err)
			}
			q, _, err = parseServiceRequest(req)
			if err != nil {
				t.Fatal(err)
			}
			stop, err := prepareMedia(&q, q.C[sourceKey])
			if err != nil {
				t.Fatal(err)
			}
			wire, err := wireMedia(req, q.C)
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := base64.RawURLEncoding.DecodeString(wire)
			if bytes.Contains(raw, []byte("BG/")) {
				t.Fatal("path crossed service boundary")
			}
			worker, _, err := parseServiceRequest(wire)
			if err != nil {
				t.Fatal(err)
			}
			port, key, ok := strings.Cut(worker.C[ticketKey], ":")
			if !ok {
				t.Fatal("ticket")
			}
			conn, err := net.DialTimeout("tcp4", "127.0.0.1:"+port, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			if _, err = io.WriteString(conn, key); err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(conn)
			conn.Close()
			stop()
			if err != nil || len(data) < 25 || int(binary.BigEndian.Uint32(data)) != len(data)-4 || data[4] != 1 || data[5] != 2 || data[6] != 0 || int32(binary.BigEndian.Uint32(data[8:])) != -2 {
				t.Fatal("wire format", err)
			}
			if (data[7] == 1) != (ext == "gif") {
				t.Fatal("wrong type")
			}
			if exe := os.Getenv("PULSE_MEDIA_TEST_BIN"); exe != "" {
				stop, err = prepareMedia(&p, name)
				if err != nil {
					t.Fatal(err)
				}
				dest := filepath.Join(t.TempDir(), "out.jpg")
				cmd := exec.Command(exe, "studio-preview", o, "Classic", "BG/Atlas", dest)
				setDisplayRotation(cmd, p)
				cmd.Stdin = strings.NewReader(p.Layout)
				output, err := cmd.CombinedOutput()
				stop()
				if err != nil {
					t.Fatalf("%s: %v %s", name, err, output)
				}
				encoded, err := os.ReadFile(dest)
				if err != nil {
					t.Fatal(err)
				}
				img, err := jpeg.Decode(bytes.NewReader(encoded))
				if err != nil {
					t.Fatal(err)
				}
				width, height := 462, 1920
				if o == "landscape" {
					width, height = height, width
				}
				r, g, _, _ := img.At(width/2, height/2).RGBA()
				if img.Bounds().Dx() != width || img.Bounds().Dy() != height || r < 47000 || g > 10000 {
					t.Fatal(name, o, img.Bounds(), r, g)
				}
			}
		}
	}
	for _, bad := range []string{"BG/../test.gif", "BG/Studio/missing.png", "BG/Atlas/not.png", "BG/x.mp4"} {
		if _, err := mediaBytes(bad, Config{}); err == nil {
			t.Fatal(bad)
		}
	}
}
