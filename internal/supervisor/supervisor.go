package supervisor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/Vikrez22/phpvm/internal/injector"
	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/Vikrez22/phpvm/internal/state"
)

type ServiceStatus struct {
	Name    string
	Running bool
	PID     int
	Port    int
	URL     string
	Error   string
}

type Supervisor struct {
	Manifest *manifest.Manifest
	Runtime  *resolver.ResolvedRuntime
	State    *state.ProjectState
	LogDir   string
}

func New(m *manifest.Manifest, rt *resolver.ResolvedRuntime, ps *state.ProjectState) *Supervisor {
	logDir := paths.ProjectLogDir(m.ProjectRoot)
	_ = os.MkdirAll(logDir, 0755)
	return &Supervisor{
		Manifest: m,
		Runtime:  rt,
		State:    ps,
		LogDir:   logDir,
	}
}

func (s *Supervisor) Up(startWeb, startDB bool) ([]ServiceStatus, error) {
	statuses := []ServiceStatus{}
	if startWeb && s.webServerEnabled() {
		status, err := s.startWebServer()
		if err != nil {
			status.Error = err.Error()
		}
		statuses = append(statuses, status)
	}

	if startDB && s.Manifest.Database != nil && s.Manifest.Database.Engine != "" && s.Manifest.Database.Engine != "none" {
		statuses = append(statuses, ServiceStatus{
			Name:  s.Manifest.Database.Engine,
			Error: "database services are not implemented until the next Phase 4 slice",
		})
	}

	if err := s.State.Save(); err != nil {
		return statuses, err
	}
	return statuses, nil
}

func (s *Supervisor) Down() ([]ServiceStatus, error) {
	statuses := []ServiceStatus{}
	for name, pid := range s.State.RunningPIDs {
		status := ServiceStatus{Name: name, PID: pid, Port: s.State.AllocatedPorts[name]}
		if !IsProcessRunning(pid) {
			status.Running = false
			delete(s.State.RunningPIDs, name)
			statuses = append(statuses, status)
			continue
		}
		if err := stopProcess(pid); err != nil {
			status.Error = err.Error()
			status.Running = IsProcessRunning(pid)
		} else {
			status.Running = false
			delete(s.State.RunningPIDs, name)
		}
		statuses = append(statuses, status)
	}
	if err := s.State.Save(); err != nil {
		return statuses, err
	}
	return statuses, nil
}

func (s *Supervisor) Status() []ServiceStatus {
	statuses := []ServiceStatus{}
	for name, pid := range s.State.RunningPIDs {
		port := s.State.AllocatedPorts[name]
		statuses = append(statuses, ServiceStatus{
			Name:    name,
			Running: IsProcessRunning(pid),
			PID:     pid,
			Port:    port,
			URL:     serviceURL(name, port),
		})
	}
	return statuses
}

func (s *Supervisor) startWebServer() (ServiceStatus, error) {
	status := ServiceStatus{Name: "web"}
	if existing := s.State.RunningPIDs["web"]; existing != 0 && IsProcessRunning(existing) {
		status.PID = existing
		status.Port = s.State.AllocatedPorts["web"]
		status.URL = serviceURL("web", status.Port)
		status.Running = true
		return status, nil
	}

	preferredPort := 0
	if s.Manifest.Server != nil {
		preferredPort = s.Manifest.Server.Port
	}
	port, err := s.State.AllocatePort("web", preferredPort)
	if err != nil {
		return status, err
	}
	status.Port = port
	status.URL = serviceURL("web", port)

	docRoot := s.documentRoot()
	if err := os.MkdirAll(docRoot, 0755); err != nil {
		return status, fmt.Errorf("cannot create document root %s: %w", docRoot, err)
	}

	logPath := filepath.Join(s.LogDir, "web.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return status, fmt.Errorf("cannot open web log: %w", err)
	}
	defer logFile.Close()

	cmd := exec.Command(s.Runtime.PHPExe, "-S", fmt.Sprintf("127.0.0.1:%d", port), "-t", docRoot, "-c", s.Runtime.PHPIniPath)
	cmd.Dir = s.Manifest.ProjectRoot
	cmd.Env = injector.BuildEnv(injector.Runtime{
		PHPBinDir:  s.Runtime.PHPBinDir,
		PHPIniPath: s.Runtime.PHPIniPath,
		PHPVersion: s.Runtime.PHPVersion,
		ProjectID:  s.State.ProjectHash,
	})
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		return status, fmt.Errorf("cannot start PHP built-in server: %w", err)
	}
	s.State.RunningPIDs["web"] = cmd.Process.Pid
	status.PID = cmd.Process.Pid
	status.Running = true
	_ = cmd.Process.Release()
	return status, nil
}

func (s *Supervisor) webServerEnabled() bool {
	if s.Manifest.Server == nil {
		return true
	}
	return s.Manifest.Server.Engine != "none"
}

func (s *Supervisor) documentRoot() string {
	root := "public"
	if s.Manifest.Server != nil && s.Manifest.Server.Root != "" {
		root = s.Manifest.Server.Root
	}
	if root == "." || root == "" {
		return s.Manifest.ProjectRoot
	}
	return filepath.Join(s.Manifest.ProjectRoot, root)
}

func serviceURL(name string, port int) string {
	if name == "web" && port > 0 {
		return fmt.Sprintf("http://127.0.0.1:%d", port)
	}
	return ""
}

func IsProcessRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").Output()
		if err != nil {
			return false
		}
		return strings.Contains(string(out), strconv.Itoa(pid))
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return proc.Signal(syscall.Signal(0)) == nil
}

func stopProcess(pid int) error {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("cannot stop PID %d: %s", pid, strings.TrimSpace(string(out)))
		}
		return nil
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Kill()
}
