package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceMarker = "studio-installed.flag"
const serviceName = "TrofeoStudioDisplay"
const serviceAccount = `NT AUTHORITY\LocalService`

func statsFile(worker bool) string {
	dir, e := windows.GetSystemWindowsDirectory()
	if e != nil {
		return ""
	}
	return filepath.Join(dir, "ServiceProfiles", "LocalService", "AppData", "Local", "TrofeoStudioDisplay.json")
}

type usbService struct{}

func (usbService) Execute(args []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending, WaitHint: 20000}
	if len(args) < 2 {
		return true, 1
	}
	payload, ok := joinDisplayArgs(args[1:])
	if !ok || startWorker(payload) != nil {
		return true, 1
	}
	writeStats()
	done := make(chan error, 1)
	stopCh := make(chan struct{})
	go func() { done <- serveDisplay(stopCh) }()
	current := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	status <- current
	for {
		select {
		case req := <-requests:
			switch req.Cmd {
			case svc.Interrogate:
				status <- current
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending, WaitHint: 8000}
				close(stopCh)
				<-done
				return false, 0
			}
		case <-done:
			return true, 2
		}
	}
}
func withService(op string, fn func(*mgr.Service) error) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	m, e := mgr.Connect()
	if e != nil {
		return e
	}
	defer m.Disconnect()
	s, e := m.OpenService(serviceName)
	if errors.Is(e, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		if op == "remove" {
			return nil
		}
		if op == "install" {
			root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
			if err != nil || !strings.EqualFold(exe, filepath.Join(root, "Trofeo Studio", "TrofeoStudio.exe")) || !installedDisplay() {
				return fmt.Errorf("invalid install path")
			}
			s, e = m.CreateService(serviceName, exe, mgr.Config{DisplayName: "Trofeo Studio Display", StartType: mgr.StartManual, ServiceStartName: serviceAccount, Description: "Trofeo Vision 9.16 USB display output"}, "--display-service")
		}
	}
	if e != nil {
		return e
	}
	defer s.Close()
	cfg, e := s.Config()
	if e != nil {
		return e
	}
	if !strings.EqualFold(cfg.BinaryPathName, syscall.EscapeArg(exe)+" --display-service") || !strings.EqualFold(cfg.ServiceStartName, serviceAccount) {
		return fmt.Errorf("unexpected display service configuration")
	}
	return fn(s)
}
func servicePID() int {
	pid := 0
	_ = withService("", func(s *mgr.Service) error {
		st, e := s.Query()
		if e == nil && st.State != svc.Stopped {
			pid = int(st.ProcessId)
		}
		return e
	})
	return pid
}
func waitService(s *mgr.Service, want svc.State) error {
	for i := 0; i < 190; i++ {
		st, e := s.Query()
		if e != nil {
			return e
		}
		if st.State == want {
			return nil
		}
		if st.State == svc.Stopped {
			return fmt.Errorf("USB-Start fehlgeschlagen / USB startup failed (%d)", st.ServiceSpecificExitCode)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("service timeout")
}
func serviceStart(payload string) error {
	return withService("", func(s *mgr.Service) error {
		parts := splitDisplayArgs(payload)
		if len(parts) == 0 {
			return fmt.Errorf("Ungültige Displaydaten / Invalid display request")
		}
		if e := s.Start(parts...); e != nil {
			return fmt.Errorf("Displaydienst starten / Start display service (%d): %w", len(parts), e)
		}
		return waitService(s, svc.Running)
	})
}
func stopManaged(s *mgr.Service) error {
	st, e := s.Query()
	if e != nil || st.State == svc.Stopped {
		return e
	}
	if st.State != svc.StopPending {
		if _, e = s.Control(svc.Stop); e != nil {
			return e
		}
	}
	return waitService(s, svc.Stopped)
}
func serviceStop() error { return withService("", stopManaged) }
func serviceEntry() bool {
	if len(os.Args) != 2 {
		return false
	}
	var e error
	switch os.Args[1] {
	case "--probe-legacy":
		os.Exit(32 + legacyStatus())
	case "--display-service":
		e = svc.Run(serviceName, usbService{})
	case "--install-display-service":
		e = withService("install", func(*mgr.Service) error { return nil })
	case "--remove-display-service":
		e = withService("remove", func(s *mgr.Service) error {
			if err := stopManaged(s); err != nil {
				return err
			}
			return s.Delete()
		})
	default:
		return false
	}
	if e != nil {
		os.Exit(1)
	}
	return true
}
