package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const serviceMarker = ".studio-install"
const unit = "trofeo-display.service"

func statsFile(_ bool) string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "trofeo-display-stats.json")
}
func serviceCommand(bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if e != nil {
		return "", fmt.Errorf("%s: %w %s", bin, e, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
func servicePID() int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result, err := exec.CommandContext(ctx, "systemctl", "--user", "show", "--property=MainPID", "--value", unit).Output()
	if err != nil {
		return 0
	}
	out := strings.TrimSpace(string(result))
	n, _ := strconv.Atoi(out)
	return n
}
func serviceStart(payload string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	if statsFile(false) == "" {
		return fmt.Errorf("systemd user session required")
	}
	_, e = serviceCommand("systemd-run", "--user", "--collect", "--quiet", "--unit="+unit, "--service-type=exec", "--property=TimeoutStartSec=18s", "--property=TimeoutStopSec=7s", "--property=KillMode=mixed", "--", exe, "--display-service", payload)
	if e != nil {
		return e
	}
	pid := servicePID()
	if pid <= 0 {
		return fmt.Errorf("Displaydienst nicht gestartet / Display service did not start")
	}
	for i := 0; i < 150; i++ {
		if readStats(pid).PID == pid {
			return nil
		}
		if i%10 == 9 && servicePID() != pid {
			return fmt.Errorf("USB-Start fehlgeschlagen / USB startup failed · journalctl --user -u trofeo-display")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if servicePID() == pid {
		_ = serviceStop()
	}
	return fmt.Errorf("Displaydienst Zeitüberschreitung / Display service timeout")
}
func serviceStop() error {
	_, e := serviceCommand("systemctl", "--user", "stop", unit)
	return e
}
func serviceEntry() bool {
	if len(os.Args) < 2 || os.Args[1] != "--display-service" {
		return false
	}
	addr := os.Getenv("INVOCATION_ID")
	if len(os.Args) != 3 || addr == "" {
		os.Exit(2)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if err := startWorker(os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	writeStats()
	if err := serveDisplay(ctx.Done()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}
