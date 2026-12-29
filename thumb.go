package main

import (
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
)

var thumbQueue = make(chan struct{}, 2)

func thumb(w http.ResponseWriter, r *http.Request, path string) {
	if !mediaOK(path) {
		http.NotFound(w, r)
		return
	}
	select {
	case thumbQueue <- struct{}{}:
		defer func() { <-thumbQueue }()
	case <-r.Context().Done():
		return
	}
	f, e := os.OpenInRoot("BG", path[3:])
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || int64(cfg.Width)*int64(cfg.Height) > 18000000 {
		http.NotFound(w, r)
		return
	}
	f.Seek(0, 0)
	img, _, e := image.Decode(io.LimitReader(f, 64<<20))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	b := img.Bounds()
	if b.Empty() {
		http.NotFound(w, r)
		return
	}
	width, height := 200, 300
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	scale := min(float64(b.Dx())/float64(width), float64(b.Dy())/float64(height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			out.Set(x, y, img.At(b.Min.X+b.Dx()/2+int(float64(x-width/2)*scale), b.Min.Y+b.Dy()/2+int(float64(y-height/2)*scale)))
		}
	}
	w.Header().Set("Content-Type", "image/jpeg")
	jpeg.Encode(w, out, &jpeg.Options{Quality: 83})
}
