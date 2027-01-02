package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	imagedraw "image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"maps"
	"net"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// A saved request keeps only a relative library reference. The installed
// worker gets a short-lived loopback ticket instead, never a user file path.
const ticketKey = "_pulse_ticket"
const sourceKey = "_pulse_source"

var mediaKeys = []string{"background_fit", "background_position", "background_offset_x", "background_offset_y"}

func personalFile(name string) bool {
	if !strings.HasPrefix(name, "BG/") || strings.HasPrefix(name, "BG/Atlas/") {
		return false
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".gif", ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}
func rememberMedia(r *displayRequest, p Profile) {
	if strings.HasPrefix(r.Mode, "classic/") && personalFile(p.C["background"]) {
		r.C[sourceKey] = p.C["background"]
		for _, k := range mediaKeys {
			r.C[k] = p.C[k]
		}
	}
}
func wireMedia(req string, c Config) (string, error) {
	if c[ticketKey] == "" {
		return req, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(req)
	if err != nil {
		return "", err
	}
	var r displayRequest
	if err = json.Unmarshal(b, &r); err != nil {
		return "", err
	}
	delete(r.C, sourceKey)
	for _, k := range mediaKeys {
		delete(r.C, k)
	}
	r.C[ticketKey] = c[ticketKey]
	b, err = json.Marshal(r)
	if err != nil || len(b) > 12000 {
		return "", fmt.Errorf("LCD request too large")
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func mediaBytes(name string, c Config) ([]byte, error) {
	if !personalFile(name) || !mediaOK(name) {
		return nil, fmt.Errorf("Medium fehlt / Missing image")
	}
	f, err := os.OpenInRoot("BG", name[3:])
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 64<<20 {
		return nil, fmt.Errorf("Max. 64 MiB")
	}
	cfg, kind, err := image.DecodeConfig(io.LimitReader(f, 64<<20))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 16777216 {
		return nil, fmt.Errorf("Ungültiges Bild oder zu groß / Invalid image or too large (16 MP)")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, err
	}
	header := make([]byte, 20)
	fit := slices.Index([]string{"contain", "cover", "stretch", "original"}, c["background_fit"])
	if fit < 0 {
		fit = 0
	}
	header[0] = byte(fit)
	pos := c["background_position"]
	for i, axis := range []string{"x", "y"} {
		header[1+i] = 1
		if strings.Contains(pos, []string{"left", "top"}[i]) {
			header[1+i] = 0
		}
		if strings.Contains(pos, []string{"right", "bottom"}[i]) {
			header[1+i] = 2
		}
		n, _ := strconv.Atoi(c["background_offset_"+axis])
		if n < -2000 || n > 2000 {
			return nil, fmt.Errorf("Versatz / Offset")
		}
		binary.BigEndian.PutUint32(header[4+4*i:], uint32(n))
	}
	binary.BigEndian.PutUint32(header[12:], uint32(cfg.Width))
	binary.BigEndian.PutUint32(header[16:], uint32(cfg.Height))
	if kind == "gif" {
		if cfg.Width*cfg.Height > 4194304 {
			return nil, fmt.Errorf("GIF max. 4 MP")
		}
		header[3] = 1
		data, err := io.ReadAll(io.LimitReader(f, (64<<20)+1))
		if err != nil || len(data) > 64<<20 {
			return nil, fmt.Errorf("GIF max. 64 MiB")
		}
		return append(header, data...), nil
	}
	img, _, err := image.Decode(io.LimitReader(f, 64<<20))
	if err != nil {
		return nil, err
	}
	if img.Bounds().Dx() != cfg.Width || img.Bounds().Dy() != cfg.Height {
		return nil, fmt.Errorf("Image size changed")
	}
	rgba := image.NewRGBA(img.Bounds())
	col := uint64(0x07101e)
	if hexRE.MatchString(c["background_color"]) {
		col, _ = strconv.ParseUint(c["background_color"][1:], 16, 24)
	}
	imagedraw.Draw(rgba, rgba.Bounds(), image.NewUniform(color.RGBA{R: byte(col >> 16), G: byte(col >> 8), B: byte(col), A: 255}), image.Point{}, imagedraw.Src)
	imagedraw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, imagedraw.Over)
	data := make([]byte, 20+cfg.Width*cfg.Height*3)
	copy(data, header)
	for i, j := 0, 20; i < len(rgba.Pix); i, j = i+4, j+3 {
		copy(data[j:j+3], rgba.Pix[i:i+3])
	}
	return data, nil
}

// Studio hands one bounded asset to its own renderer. No server is
// required once the renderer starts, including after Studio is closed.
func prepareMedia(p *Profile, name string) (func(), error) {
	p.C = maps.Clone(p.C)
	delete(p.C, ticketKey)
	if !personalFile(name) {
		return func() {}, nil
	}
	data, err := mediaBytes(name, p.C)
	if err != nil {
		return nil, err
	}
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(15 * time.Second)
	ln.SetDeadline(deadline)
	key := rand.Text()
	p.C[ticketKey] = fmt.Sprintf("%d:%s", ln.Addr().(*net.TCPAddr).Port, key)
	go func() {
		defer ln.Close()
		for i := 0; i < 8; i++ {
			conn, e := ln.AcceptTCP()
			if e != nil {
				return
			}
			conn.SetDeadline(time.Now().Add(time.Second))
			buf := make([]byte, len(key))
			if _, e = io.ReadFull(conn, buf); e != nil || subtle.ConstantTimeCompare(buf, []byte(key)) != 1 {
				conn.Close()
				continue
			}
			conn.SetDeadline(deadline)
			if binary.Write(conn, binary.BigEndian, uint32(len(data))) == nil {
				_, _ = conn.Write(data)
			}
			conn.Close()
			return
		}
	}()
	return func() { ln.Close() }, nil
}
