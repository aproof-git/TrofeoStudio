package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func init() { preparePlatform = windowsPrepare }

// Only Setup installs this marker. Portable copies keep their existing data location.
func windowsPrepare(exe string) error {
	dir := filepath.Dir(exe)
	marker := filepath.Join(dir, "studio-installed.flag")
	if _, err := os.Stat(marker); os.IsNotExist(err) {
		return os.Chdir(dir)
	} else if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	root := filepath.Join(cache, "TrofeoStudio", "Data")
	if !filepath.IsAbs(root) {
		return fmt.Errorf("invalid LocalAppData path")
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	return os.Chdir(root)
}
