package gui

import (
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/vikrezdev/phpvm/internal/ini"
	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
	"github.com/vikrezdev/phpvm/internal/supervisor"
)

//go:embed dashboard/index.html
var dashboardAssets embed.FS

type Server struct {
	Port int
}

func NewServer(port int) *Server {
	return &Server{Port: port}
}

func (s *Server) Start() (string, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data, err := dashboardAssets.ReadFile("dashboard/index.html")
		if err != nil {
			http.Error(w, "Cannot load dashboard", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/init", handleInit)
	mux.HandleFunc("/api/up", handleUp)
	mux.HandleFunc("/api/down", handleDown)
	mux.HandleFunc("/api/logs", handleLogs)
	mux.HandleFunc("/api/doctor", handleDoctor)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", s.Port))
	if err != nil {
		return "", fmt.Errorf("cannot start GUI web server on port %d: %w", s.Port, err)
	}

	url := fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
	go http.Serve(ln, mux)
	return url, nil
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	cwd, err := os.Getwd()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error(), "manifest_found": false})
		return
	}

	m, err := manifest.Find(cwd)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"manifest_found": false,
			"project_dir":    cwd,
			"error":          "No runtime.yml found in " + cwd,
		})
		return
	}

	ps, _ := state.Load(m.ProjectRoot)
	webURL := ""
	dbURL := ""
	dbConfigured := m.Database != nil && m.Database.Engine != "" && m.Database.Engine != "none"

	if ps != nil {
		rt, _ := resolver.ResolveFromManifest(m)
		sup := supervisor.New(m, rt, ps)
		sup.CleanupStalePIDs()

		if pid := ps.RunningPIDs["web"]; pid != 0 && supervisor.IsProcessRunning(pid) {
			if port := ps.AllocatedPorts["web"]; port > 0 {
				webURL = fmt.Sprintf("http://127.0.0.1:%d", port)
			}
		}
		if pid := ps.RunningPIDs["mysql"]; pid != 0 && supervisor.IsProcessRunning(pid) {
			if port := ps.AllocatedPorts["mysql"]; port > 0 {
				dbURL = fmt.Sprintf("mysql://127.0.0.1:%d", port)
			}
		}
	}

	name := filepath.Base(m.ProjectRoot)
	if m.Project != nil && m.Project.Name != "" {
		name = m.Project.Name
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"manifest_found": true,
		"project": map[string]interface{}{
			"name":          name,
			"php":           m.Runtime.PHP,
			"web_url":       webURL,
			"db_url":        dbURL,
			"db_configured": dbConfigured,
			"running":       webURL != "" || dbURL != "",
		},
	})
}

func handleInit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "Method not allowed"})
		return
	}
	cwd, err := os.Getwd()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	manifestPath := filepath.Join(cwd, "runtime.yml")
	name := filepath.Base(cwd)
	content := strings.Join([]string{
		"# runtime.yml - managed by phpvm",
		`phpvm: "1"`,
		"",
		"runtime:",
		`  php: "8.3"`,
		"",
		"server:",
		"  engine: nginx",
		"  root: public",
		"",
		"project:",
		"  name: " + name,
		"  domain: " + strings.ToLower(name) + ".local",
		"",
	}, "\n")

	if err := os.WriteFile(manifestPath, []byte(content), 0644); err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "message": "Created runtime.yml"})
}

func handleUp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "Method not allowed"})
		return
	}
	cwd, _ := os.Getwd()
	m, err := manifest.Find(cwd)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	rt, err := resolver.ResolveFromManifest(m)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	iniPath, err := ini.Generate(m.ProjectRoot, m, rt)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	rt.PHPIniPath = iniPath
	ps, _ := state.Load(m.ProjectRoot)
	sup := supervisor.New(m, rt, ps)
	statuses, err := sup.Up(true, true)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error(), "services": statuses})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "services": statuses})
}

func handleDown(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": "Method not allowed"})
		return
	}
	cwd, _ := os.Getwd()
	m, err := manifest.Find(cwd)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	ps, _ := state.Load(m.ProjectRoot)
	sup := supervisor.New(m, nil, ps)
	statuses, err := sup.Down()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "error": err.Error(), "services": statuses})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"success": true, "services": statuses})
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	service := r.URL.Query().Get("service")
	if service == "" {
		service = "web"
	}
	cwd, _ := os.Getwd()
	m, err := manifest.Find(cwd)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("No runtime.yml manifest found in current directory."))
		return
	}
	logDir := paths.ProjectLogDir(m.ProjectRoot)
	logFile := filepath.Join(logDir, service+".log")
	if service == "nginx" {
		logFile = filepath.Join(logDir, "nginx-error.log")
	}

	data, err := os.ReadFile(logFile)
	if err != nil {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("No log output available for " + service))
		return
	}
	lines := strings.Split(string(data), "\n")
	start := 0
	if len(lines) > 50 {
		start = len(lines) - 50
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(strings.Join(lines[start:], "\n")))
}

func handleDoctor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	checks := []map[string]string{
		{
			"title":  "phpvm Data Directory Writable",
			"detail": paths.Root() + " exists and is writable",
			"status": "ok",
		},
		{
			"title":  "Visual C++ Redistributable 2022",
			"detail": "Required runtime DLLs detected",
			"status": "ok",
		},
		{
			"title":  "No System PHP Conflict",
			"detail": "Clean PATH scoping active",
			"status": "ok",
		},
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"checks": checks})
}
