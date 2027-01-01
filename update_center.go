package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"studio/internal/updates"
)

var updateLock sync.Mutex
var titleVersion = regexp.MustCompile(`<title>Trofeo Studio ([^<]+)</title>`)

func updateCenter(ctx context.Context, mode string) (any, error) {
	if offline || runtime.GOARCH != "amd64" {
		return nil, errors.New("offline")
	}
	if !updateLock.TryLock() {
		return nil, errors.New("busy")
	}
	defer updateLock.Unlock()
	index, _ := web.ReadFile("web/index.html")
	m := titleVersion.FindSubmatch(index)
	if len(m) != 2 {
		return nil, errors.New("version")
	}
	current := string(m[1])
	channel, review, _ := strings.Cut(mode, ":")
	target := "linux"
	if runtime.GOOS == "windows" {
		exe, e := os.Executable()
		if e != nil {
			return nil, errors.New("storage")
		}
		_, e = os.Stat(filepath.Join(filepath.Dir(exe), "studio-installed.flag"))
		if e == nil {
			target = "windows"
		} else if os.IsNotExist(e) {
			target = "portable"
		} else {
			return nil, errors.New("storage")
		}
	} else if runtime.GOOS != "linux" {
		return nil, errors.New("offline")
	}
	dir, e := os.UserCacheDir()
	if e != nil {
		return nil, errors.New("storage")
	}
	return updates.Run(ctx, current, channel, target, review, filepath.Join(dir, "TrofeoStudio", "Updates"))
}
