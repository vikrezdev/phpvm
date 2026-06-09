# Phase 4 — Process Supervisor & Services

> Agent instruction: Do not start this phase until all Phase 3 checklist items are complete.  
> This phase adds per-project web server, database, and reverse proxy management.  
> Estimated effort: 7–10 days of focused work.  
> This is the hardest phase — Windows process management has real edge cases.

---

## Goal

By the end of Phase 4, `phpvm up` starts a full per-project environment:
- Nginx (PHP-FPM via php-cgi) or Apache
- MySQL (per-project, isolated port)
- Reverse proxy routing `myapp.local` → correct project
- `phpvm down` gracefully stops everything
- `phpvm status` shows live PID + port information

---

## Prerequisites

- [ ] All Phase 3 checklist items complete
- [ ] Nginx portable Windows build available (see Task 0)
- [ ] MySQL portable Windows build available (see Task 0)
- [ ] Read this entire document before writing any code

---

## Task 0: Bundled Service Binaries Strategy

phpvm cannot assume Nginx or MySQL are installed on the developer's machine.  
It must manage its own portable copies.

### Nginx (Windows portable)

Download from: https://nginx.org/en/download.html  
Use the **Windows binary** (`nginx/Windows-x.x.x`).  
It is a single directory — no installer needed.

Install path: `%APPDATA%\phpvm\services\nginx\{version}\`

### MySQL (Windows portable / zip distribution)

Download from: https://dev.mysql.com/downloads/mysql/  
Use the **ZIP Archive** (not the installer).  
Extract to: `%APPDATA%\phpvm\services\mysql\{version}\`

### PHP-CGI (ships with PHP pack)

`php-cgi.exe` is already in every PHP pack's `bin\` directory.  
No separate install needed.

### Directory Layout

```
%APPDATA%\phpvm\services\
├── nginx\
│   └── 1.26.2\
│       ├── nginx.exe
│       ├── conf\          ← base config (never modified by phpvm)
│       └── logs\
└── mysql\
    └── 8.0.36\
        ├── bin\
        │   ├── mysqld.exe
        │   └── mysql.exe
        └── share\
```

Add service versions to `registry.json` under `"nginx"` and `"mysql"` keys,  
with the same download/checksum structure as PHP packs.

---

## Task 1: Service Pack Installer (`internal/packs/services.go`)

Extend the pack installer to handle Nginx and MySQL downloads.

```go
// internal/packs/services.go

package packs

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/yourname/phpvm/internal/downloader"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/registry"
)

// InstallNginx downloads and extracts the portable Nginx binary.
func InstallNginx(version string, info *registry.BuildInfo) error {
    destDir := paths.ServiceDir("nginx", version)

    if _, err := os.Stat(destDir); err == nil {
        return fmt.Errorf("Nginx %s is already installed", version)
    }

    fmt.Printf("Installing Nginx %s...\n", version)

    filename := fmt.Sprintf("nginx-%s.zip", version)
    zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filename)
    if err != nil {
        return err
    }

    fmt.Print("Verifying checksum... ")
    if err := downloader.VerifySHA256(zipPath, info.SHA256); err != nil {
        os.Remove(zipPath)
        return err
    }
    fmt.Println("✓")

    stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "nginx-"+version)
    if err := extractZip(zipPath, stagingDir); err != nil {
        return fmt.Errorf("extraction failed: %w", err)
    }

    // Nginx zip has a top-level folder: nginx-1.26.2/
    // Find it and move its contents to destDir
    topLevel, err := findSingleDir(stagingDir)
    if err != nil {
        topLevel = stagingDir
    }

    os.MkdirAll(filepath.Dir(destDir), 0755)
    if err := os.Rename(topLevel, destDir); err != nil {
        if err := copyDir(topLevel, destDir); err != nil {
            return fmt.Errorf("cannot install Nginx: %w", err)
        }
        os.RemoveAll(stagingDir)
    }

    os.Remove(zipPath)
    fmt.Printf("✓ Nginx %s installed\n", version)
    return nil
}

// InstallMySQL downloads and extracts the portable MySQL zip.
func InstallMySQL(version string, info *registry.BuildInfo) error {
    destDir := paths.ServiceDir("mysql", version)

    if _, err := os.Stat(destDir); err == nil {
        return fmt.Errorf("MySQL %s is already installed", version)
    }

    fmt.Printf("Installing MySQL %s...\n", version)

    filename := fmt.Sprintf("mysql-%s.zip", version)
    zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filename)
    if err != nil {
        return err
    }

    fmt.Print("Verifying checksum... ")
    if err := downloader.VerifySHA256(zipPath, info.SHA256); err != nil {
        os.Remove(zipPath)
        return err
    }
    fmt.Println("✓")

    stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "mysql-"+version)
    if err := extractZip(zipPath, stagingDir); err != nil {
        return fmt.Errorf("extraction failed: %w", err)
    }

    topLevel, err := findSingleDir(stagingDir)
    if err != nil {
        topLevel = stagingDir
    }

    os.MkdirAll(filepath.Dir(destDir), 0755)
    if err := os.Rename(topLevel, destDir); err != nil {
        if err := copyDir(topLevel, destDir); err != nil {
            return fmt.Errorf("cannot install MySQL: %w", err)
        }
        os.RemoveAll(stagingDir)
    }

    os.Remove(zipPath)
    fmt.Printf("✓ MySQL %s installed\n", version)
    return nil
}

// findSingleDir returns the path of the one subdirectory in parent,
// used to unwrap zip archives that have a top-level folder.
func findSingleDir(parent string) (string, error) {
    entries, err := os.ReadDir(parent)
    if err != nil {
        return "", err
    }
    dirs := []string{}
    for _, e := range entries {
        if e.IsDir() {
            dirs = append(dirs, filepath.Join(parent, e.Name()))
        }
    }
    if len(dirs) == 1 {
        return dirs[0], nil
    }
    return "", fmt.Errorf("expected single top-level directory, found %d", len(dirs))
}
```

Add `ServiceDir` to `internal/paths/paths.go`:

```go
func ServiceDir(service, version string) string {
    return filepath.Join(Root(), "services", service, version)
}

func ServiceBin(service, version, binary string) string {
    return filepath.Join(ServiceDir(service, version), "bin", binary)
}

func NginxExe(version string) string {
    return filepath.Join(ServiceDir("nginx", version), "nginx.exe")
}

func MySQLdExe(version string) string {
    return filepath.Join(ServiceDir("mysql", version), "bin", "mysqld.exe")
}
```

---

## Task 2: Process Supervisor (`internal/supervisor/`)

The supervisor manages the lifecycle of all services for one project.

### Core Types

```go
// internal/supervisor/supervisor.go

package supervisor

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "syscall"
    "time"

    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/internal/resolver"
    "github.com/yourname/phpvm/internal/state"
)

// ServiceStatus represents the state of one managed service.
type ServiceStatus struct {
    Name    string
    Running bool
    PID     int
    Port    int
    URL     string
    Error   string
}

// Supervisor manages all services for one project.
type Supervisor struct {
    Manifest    *manifest.Manifest
    Runtime     *resolver.ResolvedRuntime
    State       *state.ProjectState
    LogDir      string
}

// New creates a Supervisor for the given project.
func New(m *manifest.Manifest, rt *resolver.ResolvedRuntime, ps *state.ProjectState) *Supervisor {
    logDir := filepath.Join(paths.ProjectStateDir(m.ProjectRoot), "logs")
    os.MkdirAll(logDir, 0755)

    return &Supervisor{
        Manifest: m,
        Runtime:  rt,
        State:    ps,
        LogDir:   logDir,
    }
}

// Up starts all services declared in the manifest.
func (s *Supervisor) Up() ([]ServiceStatus, error) {
    var statuses []ServiceStatus

    // Start web server
    if s.Manifest.Server == nil || s.Manifest.Server.Engine != "none" {
        engine := "nginx"
        if s.Manifest.Server != nil && s.Manifest.Server.Engine != "" {
            engine = s.Manifest.Server.Engine
        }

        preferredPort := 0
        if s.Manifest.Server != nil {
            preferredPort = s.Manifest.Server.Port
        }

        status, err := s.startWebServer(engine, preferredPort)
        if err != nil {
            status.Error = err.Error()
        }
        statuses = append(statuses, status)
    }

    // Start database
    if s.Manifest.Database != nil && s.Manifest.Database.Engine != "none" {
        status, err := s.startDatabase(s.Manifest.Database.Engine, s.Manifest.Database.Version)
        if err != nil {
            status.Error = err.Error()
        }
        statuses = append(statuses, status)
    }

    // Save updated state (PIDs, ports)
    s.State.Save()

    return statuses, nil
}

// Down stops all running services for this project.
func (s *Supervisor) Down() ([]ServiceStatus, error) {
    var statuses []ServiceStatus

    for name, pid := range s.State.RunningPIDs {
        status := ServiceStatus{Name: name}

        proc, err := os.FindProcess(pid)
        if err != nil {
            status.Error = fmt.Sprintf("process not found (PID %d)", pid)
            statuses = append(statuses, status)
            continue
        }

        // Graceful shutdown: SIGTERM then wait, then SIGKILL
        if err := gracefulStop(proc); err != nil {
            status.Error = err.Error()
        } else {
            status.Running = false
        }

        statuses = append(statuses, status)
        delete(s.State.RunningPIDs, name)
    }

    s.State.Save()
    return statuses, nil
}

// Status returns current status of all project services.
func (s *Supervisor) Status() []ServiceStatus {
    var statuses []ServiceStatus

    for name, pid := range s.State.RunningPIDs {
        running := isProcessRunning(pid)
        port := s.State.AllocatedPorts[name]
        statuses = append(statuses, ServiceStatus{
            Name:    name,
            Running: running,
            PID:     pid,
            Port:    port,
            URL:     buildServiceURL(name, port),
        })
    }

    return statuses
}
```

### Web Server Management

```go
// internal/supervisor/webserver.go

package supervisor

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "text/template"
    "bytes"

    "github.com/yourname/phpvm/internal/paths"
)

func (s *Supervisor) startWebServer(engine string, preferredPort int) (ServiceStatus, error) {
    port, err := s.State.AllocatePort("http", preferredPort)
    if err != nil {
        return ServiceStatus{Name: engine}, err
    }

    switch engine {
    case "nginx":
        return s.startNginx(port)
    case "apache":
        return s.startApache(port)
    default:
        return ServiceStatus{}, fmt.Errorf("unknown web server engine: %s", engine)
    }
}

const nginxConfigTemplate = `
# Generated by phpvm — do not edit manually
# Project: {{.ProjectName}}

worker_processes 1;
error_log "{{.LogDir}}/nginx-error.log";
pid "{{.PidFile}}";

events {
    worker_connections 64;
}

http {
    include       mime.types;
    default_type  application/octet-stream;

    access_log "{{.LogDir}}/nginx-access.log";

    sendfile on;
    keepalive_timeout 65;

    server {
        listen {{.Port}};
        server_name localhost {{.Domain}};

        root "{{.DocRoot}}";
        index index.php index.html;

        location / {
            try_files $uri $uri/ /index.php?$query_string;
        }

        location ~ \.php$ {
            fastcgi_pass 127.0.0.1:{{.CGIPort}};
            fastcgi_index index.php;
            fastcgi_param SCRIPT_FILENAME $realpath_root$fastcgi_script_name;
            include fastcgi_params;
        }

        location ~ /\.ht {
            deny all;
        }
    }
}
`

func (s *Supervisor) startNginx(port int) (ServiceStatus, error) {
    status := ServiceStatus{Name: "nginx", Port: port}

    // Resolve Nginx version
    nginxVersion := "1.26.2" // TODO: get from manifest or config
    nginxExe := paths.NginxExe(nginxVersion)

    if _, err := os.Stat(nginxExe); err != nil {
        return status, fmt.Errorf(
            "Nginx %s is not installed\nRun: phpvm install nginx@%s",
            nginxVersion, nginxVersion)
    }

    // Allocate a CGI port for php-cgi FastCGI
    cgiPort, err := s.State.AllocatePort("php-cgi", 0)
    if err != nil {
        return status, err
    }

    // Start php-cgi as FastCGI server
    if err := s.startPHPCGI(cgiPort); err != nil {
        return status, fmt.Errorf("cannot start PHP-CGI: %w", err)
    }

    // Generate per-project nginx config
    confDir := filepath.Join(paths.ProjectStateDir(s.Manifest.ProjectRoot), "nginx")
    os.MkdirAll(confDir, 0755)
    confPath := filepath.Join(confDir, "nginx.conf")
    pidFile := filepath.Join(confDir, "nginx.pid")

    docRoot := filepath.Join(s.Manifest.ProjectRoot, "public")
    if s.Manifest.Server != nil && s.Manifest.Server.Root != "" {
        docRoot = filepath.Join(s.Manifest.ProjectRoot, s.Manifest.Server.Root)
    }

    domain := "phpvm.local"
    if s.Manifest.Project != nil && s.Manifest.Project.Domain != "" {
        domain = s.Manifest.Project.Domain
    }

    data := map[string]interface{}{
        "ProjectName": getProjectName(s.Manifest),
        "LogDir":      filepath.ToSlash(s.LogDir),
        "PidFile":     filepath.ToSlash(pidFile),
        "Port":        port,
        "CGIPort":     cgiPort,
        "DocRoot":     filepath.ToSlash(docRoot),
        "Domain":      domain,
    }

    tmpl, _ := template.New("nginx").Parse(nginxConfigTemplate)
    var buf bytes.Buffer
    tmpl.Execute(&buf, data)

    if err := os.WriteFile(confPath, buf.Bytes(), 0644); err != nil {
        return status, fmt.Errorf("cannot write nginx config: %w", err)
    }

    // Start Nginx with our config
    cmd := exec.Command(nginxExe, "-c", confPath, "-p", filepath.Dir(nginxExe))
    cmd.SysProcAttr = &syscall.SysProcAttr{
        CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
    }

    logFile, _ := os.OpenFile(
        filepath.Join(s.LogDir, "nginx-startup.log"),
        os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644,
    )
    cmd.Stdout = logFile
    cmd.Stderr = logFile

    if err := cmd.Start(); err != nil {
        return status, fmt.Errorf("cannot start Nginx: %w", err)
    }

    s.State.RunningPIDs["nginx"] = cmd.Process.Pid
    status.Running = true
    status.PID = cmd.Process.Pid
    status.URL = fmt.Sprintf("http://localhost:%d", port)

    return status, nil
}

func (s *Supervisor) startPHPCGI(port int) error {
    phpCGI := filepath.Join(s.Runtime.PHPBinDir, "php-cgi.exe")

    cmd := exec.Command(phpCGI,
        "-b", fmt.Sprintf("127.0.0.1:%d", port),
        "-c", s.Runtime.PHPIniPath,
    )
    cmd.Env = append(os.Environ(),
        fmt.Sprintf("PHPRC=%s", filepath.Dir(s.Runtime.PHPIniPath)),
        "PHP_INI_SCAN_DIR=",
    )
    cmd.SysProcAttr = &syscall.SysProcAttr{
        CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
    }

    logFile, _ := os.OpenFile(
        filepath.Join(s.LogDir, "php-cgi.log"),
        os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644,
    )
    cmd.Stdout = logFile
    cmd.Stderr = logFile

    if err := cmd.Start(); err != nil {
        return err
    }

    s.State.RunningPIDs["php-cgi"] = cmd.Process.Pid
    s.State.AllocatedPorts["php-cgi"] = port

    // Give php-cgi 500ms to bind
    time.Sleep(500 * time.Millisecond)

    // Verify it actually started
    if !isProcessRunning(cmd.Process.Pid) {
        return fmt.Errorf("php-cgi exited immediately — check %s for errors",
            filepath.Join(s.LogDir, "php-cgi.log"))
    }

    return nil
}
```

### Database Management

```go
// internal/supervisor/database.go

package supervisor

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "syscall"
    "time"

    "github.com/yourname/phpvm/internal/paths"
)

func (s *Supervisor) startDatabase(engine, version string) (ServiceStatus, error) {
    status := ServiceStatus{Name: engine}

    switch engine {
    case "mysql", "mariadb":
        return s.startMySQL(version)
    default:
        return status, fmt.Errorf("unsupported database engine: %s", engine)
    }
}

func (s *Supervisor) startMySQL(version string) (ServiceStatus, error) {
    status := ServiceStatus{Name: "mysql"}

    // Prefer non-standard port to avoid conflict with any existing MySQL
    port, err := s.State.AllocatePort("mysql", 3307)
    if err != nil {
        return status, err
    }
    status.Port = port

    mysqldExe := paths.MySQLdExe(version)
    if _, err := os.Stat(mysqldExe); err != nil {
        return status, fmt.Errorf(
            "MySQL %s is not installed\nRun: phpvm install mysql@%s",
            version, version)
    }

    // Per-project MySQL data directory
    dataDir := filepath.Join(paths.ProjectStateDir(s.Manifest.ProjectRoot), "mysql-data")
    needsInit := false

    if _, err := os.Stat(dataDir); os.IsNotExist(err) {
        os.MkdirAll(dataDir, 0755)
        needsInit = true
    }

    // Initialize MySQL data directory if first run
    if needsInit {
        fmt.Printf("  Initializing MySQL data directory... ")
        initCmd := exec.Command(mysqldExe,
            "--initialize-insecure",
            fmt.Sprintf("--datadir=%s", dataDir),
            "--console",
        )
        initCmd.Stdout = os.Stdout
        initCmd.Stderr = os.Stderr
        if err := initCmd.Run(); err != nil {
            return status, fmt.Errorf("MySQL initialization failed: %w", err)
        }
        fmt.Println("✓")
    }

    // Generate per-project my.ini
    myIniPath, err := s.generateMySQLConfig(dataDir, port)
    if err != nil {
        return status, err
    }

    // Start mysqld
    cmd := exec.Command(mysqldExe,
        fmt.Sprintf("--defaults-file=%s", myIniPath),
        "--console",
    )
    cmd.SysProcAttr = &syscall.SysProcAttr{
        CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
    }

    logFile, _ := os.OpenFile(
        filepath.Join(s.LogDir, "mysql.log"),
        os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644,
    )
    cmd.Stdout = logFile
    cmd.Stderr = logFile

    if err := cmd.Start(); err != nil {
        return status, fmt.Errorf("cannot start MySQL: %w", err)
    }

    s.State.RunningPIDs["mysql"] = cmd.Process.Pid

    // Wait for MySQL to become ready (up to 15 seconds)
    if err := waitForMySQL(port, 15*time.Second); err != nil {
        return status, fmt.Errorf("MySQL did not start in time: %w\nCheck: %s",
            err, filepath.Join(s.LogDir, "mysql.log"))
    }

    status.Running = true
    status.PID = cmd.Process.Pid
    status.URL = fmt.Sprintf("localhost:%d", port)

    return status, nil
}

func (s *Supervisor) generateMySQLConfig(dataDir string, port int) (string, error) {
    confDir := filepath.Join(paths.ProjectStateDir(s.Manifest.ProjectRoot), "mysql")
    os.MkdirAll(confDir, 0755)
    confPath := filepath.Join(confDir, "my.ini")

    content := fmt.Sprintf(`# Generated by phpvm — do not edit manually
[mysqld]
port=%d
datadir="%s"
socket="%s"
log_error="%s"
pid_file="%s"
default_authentication_plugin=mysql_native_password

# Performance (dev settings)
innodb_buffer_pool_size=64M
max_connections=20
`,
        port,
        filepath.ToSlash(dataDir),
        filepath.ToSlash(filepath.Join(confDir, "mysql.sock")),
        filepath.ToSlash(filepath.Join(s.LogDir, "mysql-error.log")),
        filepath.ToSlash(filepath.Join(confDir, "mysql.pid")),
    )

    return confPath, os.WriteFile(confPath, []byte(content), 0644)
}

func waitForMySQL(port int, timeout time.Duration) error {
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        conn, err := net.DialTimeout("tcp",
            fmt.Sprintf("127.0.0.1:%d", port),
            500*time.Millisecond)
        if err == nil {
            conn.Close()
            return nil
        }
        time.Sleep(500 * time.Millisecond)
    }
    return fmt.Errorf("timed out after %v", timeout)
}
```

---

## Task 3: Process Utilities (`internal/supervisor/process.go`)

```go
// internal/supervisor/process.go

package supervisor

import (
    "fmt"
    "os"
    "time"
)

// gracefulStop sends SIGTERM (Windows: Kill), waits up to 5s, then force-kills.
func gracefulStop(proc *os.Process) error {
    // On Windows there's no SIGTERM — we use Interrupt first, then Kill
    if err := proc.Signal(os.Interrupt); err != nil {
        // Process may already be gone
        return nil
    }

    done := make(chan error, 1)
    go func() {
        _, err := proc.Wait()
        done <- err
    }()

    select {
    case <-done:
        return nil
    case <-time.After(5 * time.Second):
        proc.Kill()
        return nil
    }
}

// isProcessRunning checks if a PID corresponds to a running process.
func isProcessRunning(pid int) bool {
    proc, err := os.FindProcess(pid)
    if err != nil {
        return false
    }
    // On Windows, FindProcess always succeeds — we need to signal to test
    err = proc.Signal(syscall.Signal(0))
    return err == nil
}

func buildServiceURL(name string, port int) string {
    switch name {
    case "nginx", "apache":
        return fmt.Sprintf("http://localhost:%d", port)
    case "mysql":
        return fmt.Sprintf("localhost:%d", port)
    default:
        return fmt.Sprintf("localhost:%d", port)
    }
}

func getProjectName(m *manifest.Manifest) string {
    if m.Project != nil && m.Project.Name != "" {
        return m.Project.Name
    }
    return filepath.Base(m.ProjectRoot)
}
```

---

## Task 4: Reverse Proxy (`internal/proxy/`)

The reverse proxy maps `myapp.local` → the project's allocated HTTP port.  
It runs as a single shared instance on port 80 (or 8000 if port 80 is taken).

```go
// internal/proxy/proxy.go

package proxy

import (
    "fmt"
    "net"
    "net/http"
    "net/http/httputil"
    "net/url"
    "strings"
    "sync"
)

// Route maps a hostname to an upstream port.
type Route struct {
    Host     string
    Port     int
    Project  string
}

// Proxy is a shared reverse proxy for all active phpvm projects.
type Proxy struct {
    routes map[string]Route // host → Route
    mu     sync.RWMutex
    server *http.Server
}

var global = &Proxy{
    routes: map[string]Route{},
}

// Register adds a route to the proxy.
func Register(host string, port int, project string) {
    global.mu.Lock()
    defer global.mu.Unlock()
    global.routes[host] = Route{Host: host, Port: port, Project: project}
}

// Deregister removes a route.
func Deregister(host string) {
    global.mu.Lock()
    defer global.mu.Unlock()
    delete(global.routes, host)
}

// Start launches the reverse proxy server on the given port.
func Start(port int) error {
    global.server = &http.Server{
        Addr:    fmt.Sprintf(":%d", port),
        Handler: global,
    }
    return global.server.ListenAndServe()
}

// ServeHTTP implements http.Handler — routes incoming requests.
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    host := r.Host
    // Strip port from Host header if present
    if h, _, err := net.SplitHostPort(host); err == nil {
        host = h
    }

    p.mu.RLock()
    route, ok := p.routes[host]
    p.mu.RUnlock()

    if !ok {
        http.Error(w,
            fmt.Sprintf("phpvm: no project registered for host '%s'\n"+
                "Make sure the project is running: phpvm up", host),
            http.StatusServiceUnavailable)
        return
    }

    target, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", route.Port))
    proxy := httputil.NewSingleHostReverseProxy(target)
    proxy.ServeHTTP(w, r)
}
```

### Hosts File Management

The proxy only works if `myapp.local` resolves to `127.0.0.1`.  
phpvm must add entries to the Windows hosts file — **this requires admin elevation**.

```go
// internal/proxy/hosts.go

package proxy

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

const hostsFile = `C:\Windows\System32\drivers\etc\hosts`
const phpvmMarker = "# phpvm managed"

// AddHost adds a hosts entry for a domain.
// Returns ErrNeedsElevation if the file cannot be written.
func AddHost(domain string) error {
    if isAlreadyInHosts(domain) {
        return nil
    }

    f, err := os.OpenFile(hostsFile, os.O_APPEND|os.O_WRONLY, 0644)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(
                "cannot modify hosts file — admin rights required\n"+
                "Run phpvm as Administrator once to add: 127.0.0.1 %s\n"+
                "Or add it manually to: %s",
                domain, hostsFile,
            )
        }
        return err
    }
    defer f.Close()

    _, err = fmt.Fprintf(f, "\n127.0.0.1 %s %s\n", domain, phpvmMarker)
    return err
}

// RemoveHost removes phpvm-managed hosts entries for a domain.
func RemoveHost(domain string) error {
    data, err := os.ReadFile(hostsFile)
    if err != nil {
        return err
    }

    var lines []string
    scanner := bufio.NewScanner(strings.NewReader(string(data)))
    for scanner.Scan() {
        line := scanner.Text()
        if strings.Contains(line, domain) && strings.Contains(line, phpvmMarker) {
            continue // skip phpvm-managed entries for this domain
        }
        lines = append(lines, line)
    }

    return os.WriteFile(hostsFile, []byte(strings.Join(lines, "\n")), 0644)
}

func isAlreadyInHosts(domain string) bool {
    data, err := os.ReadFile(hostsFile)
    if err != nil {
        return false
    }
    return strings.Contains(string(data), domain)
}
```

> Agent note: Hosts file writes require administrator privileges on Windows.  
> phpvm must handle `ErrNeedsElevation` gracefully — warn the developer and  
> skip the domain feature rather than crashing. The tool must be **fully usable**  
> without the `.local` domain feature if elevation is not available.

---

## Task 5: Update `phpvm up` Command (Full Version)

Replace the Phase 3 stub with the full implementation:

```go
// cmd/up.go (Phase 4 replacement)

func runUp(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()

    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    name := getProjectName(m)
    fmt.Printf("phpvm — starting environment for %s\n\n", color.CyanString(name))

    // Resolve PHP runtime
    rt, err := resolver.ResolvePHP(m.Runtime.PHP)
    if err != nil {
        return err
    }

    // Generate project-scoped ini
    iniPath, err := packs.GenerateProjectIni(m, rt)
    if err != nil {
        return err
    }
    rt.PHPIniPath = iniPath

    // Load project state
    ps, _ := state.Load(m.ProjectRoot)
    ps.ActivePHP = rt.PHPVersion

    // Start services
    sup := supervisor.New(m, rt, ps)
    statuses, err := sup.Up()
    if err != nil {
        return err
    }

    // Print service status
    green := color.New(color.FgGreen).SprintFunc()
    red := color.New(color.FgRed).SprintFunc()

    fmt.Printf("  %s PHP %s (NTS x64)\n", green("✓"), rt.PHPVersion)

    for _, status := range statuses {
        if status.Error != "" {
            fmt.Printf("  %s %-12s %s\n", red("✗"), status.Name, status.Error)
        } else {
            fmt.Printf("  %s %-12s %s\n", green("✓"), status.Name, status.URL)
        }
    }

    // Register reverse proxy domain
    if m.Project != nil && m.Project.Domain != "" {
        if err := proxy.AddHost(m.Project.Domain); err != nil {
            fmt.Printf("\n  ⚠ Domain not configured: %v\n", err)
        } else {
            fmt.Printf("\n  %s Domain  → http://%s\n", green("✓"), m.Project.Domain)
        }
    }

    ps.Save()

    fmt.Println()

    // Open activated shell
    noShell, _ := cmd.Flags().GetBool("no-shell")
    if noShell {
        return nil
    }

    fmt.Printf("Type 'exit' to close this shell (services keep running).\n\n")

    return injector.SpawnShell(injector.Runtime{
        PHPBinDir:  rt.PHPBinDir,
        PHPIniPath: iniPath,
        PHPVersion: rt.PHPVersion,
    })
}
```

---

## Task 6: Update `phpvm down` and `phpvm status`

Update both commands to use the supervisor's real PIDs and service status.  
See `docs/specs/CLI_SPEC.md` for expected output format.

```go
// cmd/down.go
func runDown(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()
    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    ps, err := state.Load(m.ProjectRoot)
    if err != nil {
        return err
    }

    rt, _ := resolver.ResolvePHP(m.Runtime.PHP)

    sup := supervisor.New(m, rt, ps)
    fmt.Printf("Stopping %s environment...\n", getProjectName(m))

    statuses, _ := sup.Down()
    for _, s := range statuses {
        if s.Error != "" {
            fmt.Printf("  ⚠ %s: %s\n", s.Name, s.Error)
        } else {
            fmt.Printf("  ✓ %s stopped\n", s.Name)
        }
    }

    // Remove hosts entry
    if m.Project != nil && m.Project.Domain != "" {
        proxy.RemoveHost(m.Project.Domain)
    }

    fmt.Println("Done.")
    return nil
}
```

---

## Phase 4 Completion Checklist

- [ ] `phpvm install nginx@1.26.2` downloads and installs portable Nginx
- [ ] `phpvm install mysql@8` downloads and installs portable MySQL
- [ ] `phpvm up` starts Nginx + PHP-CGI FastCGI, project is accessible on `localhost:{port}`
- [ ] `phpvm up` starts MySQL, project can connect via `127.0.0.1:{port}`
- [ ] Each project gets different ports (no conflicts between two running projects)
- [ ] `phpvm down` gracefully stops all services and cleans up PIDs
- [ ] `phpvm status` shows real PIDs, ports, and running/stopped state
- [ ] `phpvm up` with admin rights adds `{project}.local` to hosts file
- [ ] `phpvm up` without admin rights warns but continues without the domain
- [ ] PHP-CGI FastCGI process is restarted if it crashes (basic watchdog)
- [ ] MySQL data directory is initialized on first run (`--initialize-insecure`)
- [ ] Service logs are written to `.phpvm/logs/`
- [ ] All tests pass
- [ ] Two projects can be `phpvm up` simultaneously with no conflicts
- [ ] `phpvm doctor` includes service binary checks

---

## Proceed to Phase 5

When all items above are checked, read `docs/agent-guides/PHASE_5.md`.
