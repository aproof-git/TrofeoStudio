// Download bridge for installations predating the Update Center. Installation is opt-in.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"studio/internal/updates"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
var revision = "local"

func run() error {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Printf("pulse-update %s/%s %s\n", runtime.GOOS, runtime.GOARCH, revision)
		return nil
	}
	if len(os.Args) == 3 && os.Args[1] == "restore" {
		return restore(os.Args[2])
	}
	install := len(os.Args) == 4 && os.Args[3] == "--install"
	if !install && len(os.Args) != 3 {
		return fmt.Errorf("pulse-update 1.8.[0-3] windows|portable|linux|linux-portable [--install] | restore BACKUP")
	}
	current, target := os.Args[1], os.Args[2]
	mode := target
	if target == "linux-portable" {
		target = "linux"
	}
	switch current {
	case "1.8.0", "1.8.1", "1.8.2", "1.8.3":
	default:
		return fmt.Errorf("Expected Pulse 1.8.0–1.8.3")
	}
	if runtime.GOARCH != "amd64" || !(runtime.GOOS == "windows" && (target == "windows" || target == "portable") || runtime.GOOS == "linux" && target == "linux") {
		return fmt.Errorf("Check platform / Plattform prüfen")
	}
	dir, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	root := filepath.Join(dir, "TrofeoStudio", "Updates")
	ctx := context.Background()
	r, e := updates.Run(ctx, current, "stable", target, "", root)
	if e != nil {
		return e
	}
	if !r.Available {
		return fmt.Errorf("No update / Kein Update")
	}
	fmt.Printf("%s → %s · %s\n%s\n%s\nDownload / Herunterladen [y/j]? ", current, r.Version, r.File, r.Notes["de"], r.Notes["en"])
	var yes string
	fmt.Scanln(&yes)
	if yes != "y" && yes != "j" {
		return nil
	}
	r, e = updates.Run(ctx, current, "stable", target, r.Review, root)
	if e == nil {
		fmt.Println("Verified / Geprüft:", r.Path)
		if install {
			return installUpdate(mode, r)
		}
	}
	return e
}
