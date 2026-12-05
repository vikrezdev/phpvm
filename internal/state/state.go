package state

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/vikrezdev/phpvm/internal/paths"
)

type ProjectState struct {
	ProjectRoot    string         `json:"project_root"`
	ProjectHash    string         `json:"project_hash"`
	ActivePHP      string         `json:"active_php,omitempty"`
	AllocatedPorts map[string]int `json:"allocated_ports,omitempty"`
	RunningPIDs    map[string]int `json:"running_pids,omitempty"`
	LastActivated  time.Time      `json:"last_activated,omitempty"`
}

func Load(projectRoot string) (*ProjectState, error) {
	path := paths.ProjectStateFile(projectRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return New(projectRoot), nil
		}
		return nil, fmt.Errorf("cannot read project state: %w", err)
	}

	var s ProjectState
	if err := json.Unmarshal(data, &s); err != nil {
		return New(projectRoot), nil
	}
	s.ProjectRoot = projectRoot
	if s.ProjectHash == "" {
		s.ProjectHash = HashProject(projectRoot)
	}
	if s.AllocatedPorts == nil {
		s.AllocatedPorts = map[string]int{}
	}
	if s.RunningPIDs == nil {
		s.RunningPIDs = map[string]int{}
	}
	return &s, nil
}

func New(projectRoot string) *ProjectState {
	return &ProjectState{
		ProjectRoot:    projectRoot,
		ProjectHash:    HashProject(projectRoot),
		AllocatedPorts: map[string]int{},
		RunningPIDs:    map[string]int{},
	}
}

func (s *ProjectState) Save() error {
	dir := filepath.Dir(paths.ProjectStateFile(s.ProjectRoot))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(paths.ProjectStateFile(s.ProjectRoot), data, 0644)
}

func HashProject(projectRoot string) string {
	abs, err := filepath.Abs(projectRoot)
	if err != nil {
		abs = projectRoot
	}
	h := md5.Sum([]byte(filepath.ToSlash(abs)))
	return fmt.Sprintf("%x", h[:6])
}

func (s *ProjectState) MarkActivePHP(version string) {
	s.ActivePHP = version
	s.LastActivated = time.Now().UTC()
}

func (s *ProjectState) AllocatePort(service string, preferred int) (int, error) {
	if preferred > 0 && isPortFree(preferred) {
		s.AllocatedPorts[service] = preferred
		return preferred, nil
	}
	if existing, ok := s.AllocatedPorts[service]; ok && isPortFree(existing) {
		return existing, nil
	}
	reserved := map[int]bool{}
	for _, port := range s.AllocatedPorts {
		reserved[port] = true
	}
	port, err := findFreePort(preferred, reserved)
	if err != nil {
		return 0, err
	}
	s.AllocatedPorts[service] = port
	return port, nil
}

func findFreePort(preferred int, reserved map[int]bool) (int, error) {
	if preferred > 0 && !reserved[preferred] {
		if isPortFree(preferred) {
			return preferred, nil
		}
	}
	for port := 8000; port < 9000; port++ {
		if reserved[port] {
			continue
		}
		if isPortFree(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free ports available in range 8000-8999")
}

func isPortFree(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
	if err == nil {
		conn.Close()
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}
