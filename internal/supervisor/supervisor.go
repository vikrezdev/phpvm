package supervisor

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"text/template"
	"time"

	"github.com/vikrezdev/phpvm/internal/injector"
	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
	"github.com/vikrezdev/phpvm/registry"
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
	_ = paths.EnsureGitignore(m.ProjectRoot)
	return &Supervisor{
		Manifest: m,
		Runtime:  rt,
		State:    ps,
		LogDir:   logDir,
	}
}

func (s *Supervisor) Up(startWeb, startDB bool) ([]ServiceStatus, error) {
	statuses := []ServiceStatus{}
	started := []string{}
	if startWeb && s.webServerEnabled() {
		status, err := s.startWebServer()
		if err != nil {
			status.Error = err.Error()
			s.rollbackStarted(started)
		}
		statuses = append(statuses, status)
		if err != nil {
			_ = s.State.Save()
			return statuses, nil
		}
		if status.Running {
			started = append(started, status.Name)
		}
	}

	if startDB && s.Manifest.Database != nil && s.Manifest.Database.Engine != "" && s.Manifest.Database.Engine != "none" {
		status, err := s.startDatabase()
		if err != nil {
			status.Error = err.Error()
			s.rollbackStarted(started)
		}
		statuses = append(statuses, status)
		if err != nil {
			_ = s.State.Save()
			return statuses, nil
		}
		if status.Running {
			started = append(started, status.Name)
		}
	}

	if err := s.State.Save(); err != nil {
		return statuses, err
	}
	return statuses, nil
}

func (s *Supervisor) CleanupStalePIDs() []ServiceStatus {
	cleaned := []ServiceStatus{}
	for name, pid := range s.State.RunningPIDs {
		if IsProcessRunning(pid) {
			continue
		}
		cleaned = append(cleaned, ServiceStatus{
			Name:    name,
			Running: false,
			PID:     pid,
			Port:    s.State.AllocatedPorts[name],
			URL:     serviceURL(name, s.State.AllocatedPorts[name]),
		})
		delete(s.State.RunningPIDs, name)
	}
	return cleaned
}

func (s *Supervisor) rollbackStarted(names []string) {
	for i := len(names) - 1; i >= 0; i-- {
		name := names[i]
		pid := s.State.RunningPIDs[name]
		if pid != 0 && IsProcessRunning(pid) {
			_ = stopProcess(pid)
		}
		delete(s.State.RunningPIDs, name)
	}
	// Nginx depends on php-cgi; roll it back too if web failed after CGI start.
	if pid := s.State.RunningPIDs["php-cgi"]; pid != 0 && IsProcessRunning(pid) {
		_ = stopProcess(pid)
	}
	delete(s.State.RunningPIDs, "php-cgi")
}

func (s *Supervisor) startDatabase() (ServiceStatus, error) {
	if s.Manifest.Database == nil || s.Manifest.Database.Engine == "" || s.Manifest.Database.Engine == "none" {
		return ServiceStatus{Name: "mysql"}, nil
	}
	switch s.Manifest.Database.Engine {
	case "mysql":
		return s.startMySQL()
	default:
		return ServiceStatus{Name: s.Manifest.Database.Engine}, fmt.Errorf("%s database services are not implemented yet", s.Manifest.Database.Engine)
	}
}

func (s *Supervisor) startMySQL() (ServiceStatus, error) {
	status := ServiceStatus{Name: "mysql"}
	if existing := s.State.RunningPIDs["mysql"]; existing != 0 && IsProcessRunning(existing) {
		status.PID = existing
		status.Port = s.State.AllocatedPorts["mysql"]
		status.Running = true
		return status, nil
	}

	reg, err := registry.Load()
	if err != nil {
		return status, err
	}
	exact, _, err := reg.ResolveMySQL(s.Manifest.Database.Version)
	if err != nil {
		return status, err
	}
	mysqld := paths.MySQLdExe(exact)
	if _, err := os.Stat(mysqld); err != nil {
		return status, fmt.Errorf("MySQL %s is not installed\nRun: phpvm install mysql@%s", s.Manifest.Database.Version, s.Manifest.Database.Version)
	}

	preferredPort := 3306
	if s.Manifest.Database != nil && s.Manifest.Database.Port > 0 {
		preferredPort = s.Manifest.Database.Port
	}
	port, err := s.State.AllocatePort("mysql", preferredPort)
	if err != nil {
		return status, err
	}
	status.Port = port
	status.URL = fmt.Sprintf("mysql://127.0.0.1:%d", port)

	dataDir := paths.ProjectMySQLDataDir(s.Manifest.ProjectRoot)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return status, err
	}
	if !mysqlDataDirInitialized(dataDir) {
		if err := s.initializeMySQL(mysqld, exact, dataDir); err != nil {
			return status, err
		}
	}

	configPath, err := s.writeMySQLConfig(exact, dataDir, port)
	if err != nil {
		return status, err
	}

	logFile, err := os.OpenFile(filepath.Join(s.LogDir, "mysql.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return status, err
	}
	defer logFile.Close()

	cmd := exec.Command(mysqld, "--defaults-file="+configPath, "--console")
	cmd.Dir = paths.ServiceDir("mysql", exact)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return status, fmt.Errorf("cannot start MySQL: %w\nCheck that Microsoft Visual C++ Redistributable 2022 is installed", err)
	}
	s.State.RunningPIDs["mysql"] = cmd.Process.Pid
	status.PID = cmd.Process.Pid
	status.Running = true
	_ = cmd.Process.Release()
	if err := waitForPortBound(port); err != nil {
		_ = stopProcess(status.PID)
		delete(s.State.RunningPIDs, "mysql")
		return status, err
	}
	return status, nil
}

func (s *Supervisor) initializeMySQL(mysqld, version, dataDir string) error {
	logPath := filepath.Join(s.LogDir, "mysql-init.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.Command(mysqld,
		"--no-defaults",
		"--initialize-insecure",
		"--basedir="+paths.ServiceDir("mysql", version),
		"--datadir="+dataDir,
		"--console",
	)
	cmd.Dir = paths.ServiceDir("mysql", version)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cannot initialize MySQL data directory: %w\nSee: %s\nCheck that Microsoft Visual C++ Redistributable 2022 is installed", err, logPath)
	}
	return nil
}

func (s *Supervisor) writeMySQLConfig(version, dataDir string, port int) (string, error) {
	mysqlDir := paths.ProjectMySQLDir(s.Manifest.ProjectRoot)
	if err := os.MkdirAll(mysqlDir, 0755); err != nil {
		return "", err
	}
	configPath := filepath.Join(mysqlDir, "my.ini")
	content := strings.Join([]string{
		"[mysqld]",
		"basedir=" + filepath.ToSlash(paths.ServiceDir("mysql", version)),
		"datadir=" + filepath.ToSlash(dataDir),
		"port=" + strconv.Itoa(port),
		"bind-address=127.0.0.1",
		"skip-networking=0",
		"mysqlx=0",
		"console=1",
		"",
	}, "\n")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		return "", err
	}
	return configPath, nil
}

func mysqlDataDirInitialized(dataDir string) bool {
	for _, name := range []string{"mysql", "performance_schema", "auto.cnf"} {
		if _, err := os.Stat(filepath.Join(dataDir, name)); err == nil {
			return true
		}
	}
	return false
}

func (s *Supervisor) Down() ([]ServiceStatus, error) {
	statuses := []ServiceStatus{}
	statuses = append(statuses, s.CleanupStalePIDs()...)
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
	statuses = append(statuses, s.CleanupStalePIDs()...)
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
	_ = s.State.Save()
	return statuses
}

func (s *Supervisor) startWebServer() (ServiceStatus, error) {
	engine := "nginx"
	if s.Manifest.Server != nil && s.Manifest.Server.Engine != "" {
		engine = s.Manifest.Server.Engine
	}
	switch engine {
	case "nginx":
		return s.startNginx()
	case "apache":
		return s.startBuiltinServer("apache")
	case "builtin":
		return s.startBuiltinServer("builtin")
	default:
		return ServiceStatus{Name: "web"}, fmt.Errorf("unknown web server engine: %s", engine)
	}
}

func (s *Supervisor) startBuiltinServer(engine string) (ServiceStatus, error) {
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
	if err := waitForPortBound(port); err != nil {
		_ = stopProcess(status.PID)
		delete(s.State.RunningPIDs, "web")
		return status, err
	}
	return status, nil
}

const defaultNginxVersion = "1.30.3"

const nginxConfigTemplate = `
worker_processes 1;
error_log "{{.LogDir}}/nginx-error.log";
pid "{{.PidFile}}";

events {
    worker_connections 64;
}

http {
    include "{{.MimeTypes}}";
    default_type application/octet-stream;
    access_log "{{.LogDir}}/nginx-access.log";
    sendfile on;
    keepalive_timeout 65;

    client_body_temp_path "{{.TempDir}}/client_body_temp";
    proxy_temp_path "{{.TempDir}}/proxy_temp";
    fastcgi_temp_path "{{.TempDir}}/fastcgi_temp";

    server {
        listen 127.0.0.1:{{.Port}};
        server_name localhost {{.Domain}};
        root "{{.DocRoot}}";
        index index.php index.html;

        location / {
            try_files $uri $uri/ /index.php?$query_string;
        }

        location ~ \.php$ {
            fastcgi_pass 127.0.0.1:{{.CGIPort}};
            fastcgi_index index.php;
            fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
            include "{{.FastCGIParams}}";
        }
    }
}
`

func (s *Supervisor) startNginx() (ServiceStatus, error) {
	status := ServiceStatus{Name: "web"}
	if existing := s.State.RunningPIDs["web"]; existing != 0 && IsProcessRunning(existing) {
		status.PID = existing
		status.Port = s.State.AllocatedPorts["web"]
		status.URL = serviceURL("web", status.Port)
		status.Running = true
		return status, nil
	}

	nginxExe := paths.NginxExe(defaultNginxVersion)
	if _, err := os.Stat(nginxExe); err != nil {
		return status, fmt.Errorf("Nginx %s is not installed\nRun: phpvm install nginx@1.30", defaultNginxVersion)
	}

	preferredPort := 8000
	if s.Manifest.Server != nil && s.Manifest.Server.Port > 0 {
		preferredPort = s.Manifest.Server.Port
	}
	port, err := s.State.AllocatePort("web", preferredPort)
	if err != nil {
		return status, err
	}
	cgiPort, err := s.State.AllocatePort("php-cgi", 0)
	if err != nil {
		return status, err
	}
	if err := s.startPHPCGI(cgiPort); err != nil {
		return status, fmt.Errorf("cannot start PHP-CGI: %w", err)
	}

	confDir := filepath.Join(paths.ProjectStateDir(s.Manifest.ProjectRoot), "nginx")
	if err := os.MkdirAll(confDir, 0755); err != nil {
		return status, err
	}
	confPath := filepath.Join(confDir, "nginx.conf")
	pidFile := filepath.Join(confDir, "nginx.pid")
	serviceDir := paths.ServiceDir("nginx", defaultNginxVersion)
	tempDir := filepath.Join(serviceDir, "temp")
	_ = os.MkdirAll(filepath.Join(serviceDir, "logs"), 0755)
	_ = os.MkdirAll(tempDir, 0755)

	domain := "localhost"
	if s.Manifest.Project != nil && s.Manifest.Project.Domain != "" {
		domain = s.Manifest.Project.Domain
	}

	data := map[string]string{
		"LogDir":        filepath.ToSlash(s.LogDir),
		"PidFile":       filepath.ToSlash(pidFile),
		"MimeTypes":     filepath.ToSlash(filepath.Join(serviceDir, "conf", "mime.types")),
		"FastCGIParams": filepath.ToSlash(filepath.Join(serviceDir, "conf", "fastcgi_params")),
		"Port":          strconv.Itoa(port),
		"CGIPort":       strconv.Itoa(cgiPort),
		"DocRoot":       filepath.ToSlash(s.documentRoot()),
		"Domain":        domain,
		"TempDir":       filepath.ToSlash(tempDir),
	}
	tmpl, err := template.New("nginx").Parse(nginxConfigTemplate)
	if err != nil {
		return status, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return status, err
	}
	if err := os.WriteFile(confPath, buf.Bytes(), 0644); err != nil {
		return status, fmt.Errorf("cannot write nginx config: %w", err)
	}

	logFile, err := os.OpenFile(filepath.Join(s.LogDir, "nginx-startup.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return status, err
	}
	defer logFile.Close()

	cmd := exec.Command(nginxExe, "-c", confPath, "-p", serviceDir)
	cmd.Dir = serviceDir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return status, fmt.Errorf("cannot start Nginx: %w", err)
	}
	_ = cmd.Process.Release()
	if err := waitForPortBound(port); err != nil {
		if pid := readPIDFile(pidFile); pid > 0 {
			_ = stopProcess(pid)
		}
		delete(s.State.RunningPIDs, "web")
		return status, err
	}
	realPID := cmd.Process.Pid
	if pid := readPIDFile(pidFile); pid > 0 {
		realPID = pid
	}
	s.State.RunningPIDs["web"] = realPID
	status.PID = realPID
	status.Port = port
	status.URL = serviceURL("web", port)
	status.Running = true
	return status, nil
}

func readPIDFile(path string) int {
	for i := 0; i < 10; i++ {
		data, err := os.ReadFile(path)
		if err == nil {
			if pid, _ := strconv.Atoi(strings.TrimSpace(string(data))); pid > 0 {
				return pid
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return 0
}

func (s *Supervisor) startPHPCGI(port int) error {
	if existing := s.State.RunningPIDs["php-cgi"]; existing != 0 && IsProcessRunning(existing) && isPortBound(port) {
		return nil
	}
	logFile, err := os.OpenFile(filepath.Join(s.LogDir, "php-cgi.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.Command(s.Runtime.PHPCGIExe, "-b", fmt.Sprintf("127.0.0.1:%d", port), "-c", s.Runtime.PHPIniPath)
	cmd.Dir = s.Manifest.ProjectRoot
	env := injector.BuildEnv(injector.Runtime{
		PHPBinDir:  s.Runtime.PHPBinDir,
		PHPIniPath: s.Runtime.PHPIniPath,
		PHPVersion: s.Runtime.PHPVersion,
		ProjectID:  s.State.ProjectHash,
	})
	cmd.Env = append(env, "PHP_FCGI_MAX_REQUESTS=0")
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return err
	}
	s.State.RunningPIDs["php-cgi"] = cmd.Process.Pid
	_ = cmd.Process.Release()
	if err := waitForPortBound(port); err != nil {
		_ = stopProcess(cmd.Process.Pid)
		delete(s.State.RunningPIDs, "php-cgi")
		return err
	}
	return nil
}

func waitForPortBound(port int) error {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if isPortBound(port) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("service did not bind to port %d within 5s", port)
}

func isPortBound(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
	if err == nil {
		conn.Close()
		return true
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return true
	}
	_ = ln.Close()
	return false
}

func isPortFree(port int) bool {
	return !isPortBound(port)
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
	if name == "mysql" && port > 0 {
		return fmt.Sprintf("mysql://127.0.0.1:%d", port)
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
