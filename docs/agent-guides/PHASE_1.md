# Phase 1 — Foundation

> Agent instruction: This is your starting point. Do not write application code  
> until you have completed every task in this phase.  
> Estimated effort: 3–5 days of focused work.

---

## Goal

Establish the project skeleton, Go module, and the two most foundational  
internal packages: `manifest` (reads runtime.yml) and `resolver` (finds packs on disk).

By the end of Phase 1, `phpvm init` and `phpvm list` should work end-to-end.

---

## Prerequisites

Before starting:

- [ ] Go 1.22+ installed (`go version`)
- [ ] Read `docs/architecture/OVERVIEW.md` completely
- [ ] Read `docs/architecture/RUNTIME_PACKS.md` completely
- [ ] Read `docs/specs/MANIFEST_SPEC.md` completely

---

## Task 1: Initialize the Go Module

```bash
mkdir phpvm
cd phpvm
git init
go mod init github.com/yourname/phpvm
```

Install core dependencies:
```bash
go get github.com/spf13/cobra@latest       # CLI framework
go get github.com/spf13/viper@latest       # Config management
go get gopkg.in/yaml.v3@latest             # YAML parsing
go get github.com/fatih/color@latest       # Terminal colors
go get github.com/schollz/progressbar/v3   # Download progress bar
```

Create `.gitignore`:
```
phpvm.exe
phpvm
dist/
*.log
.phpvm/state.json
```

---

## Task 2: Project Directory Structure

Create this structure (empty files are fine at this stage):

```
phpvm/
├── main.go
├── cmd/
│   ├── root.go
│   ├── init.go
│   ├── list.go
│   └── version.go
├── internal/
│   ├── manifest/
│   │   ├── manifest.go       ← types + YAML parsing
│   │   └── manifest_test.go
│   ├── resolver/
│   │   ├── resolver.go       ← finds installed packs
│   │   └── resolver_test.go
│   └── paths/
│       └── paths.go          ← all filesystem paths (centralized)
├── registry/
│   └── registry.go           ← reads/writes registry.json
├── testdata/
│   ├── valid-manifest.yml
│   ├── minimal-manifest.yml
│   └── invalid-manifest.yml
└── docs/
```

---

## Task 3: Centralize All File Paths (`internal/paths`)

**This is critical.** All filesystem paths must go through one package.  
Never hardcode paths anywhere else.

```go
// internal/paths/paths.go

package paths

import (
    "os"
    "path/filepath"
)

// Root returns the phpvm data directory.
// Windows: %APPDATA%\phpvm
func Root() string {
    appData := os.Getenv("APPDATA")
    if appData == "" {
        // Fallback for non-Windows or testing
        home, _ := os.UserHomeDir()
        return filepath.Join(home, ".phpvm")
    }
    return filepath.Join(appData, "phpvm")
}

func RuntimesDir() string {
    return filepath.Join(Root(), "runtimes")
}

func PHPDir(version string) string {
    return filepath.Join(RuntimesDir(), "php", version)
}

func PHPBinDir(version string) string {
    return filepath.Join(PHPDir(version), "bin")
}

func PHPExe(version string) string {
    return filepath.Join(PHPBinDir(version), "php.exe")
}

func PHPExtDir(version string) string {
    return filepath.Join(PHPDir(version), "ext")
}

func PackJSON(runtime, version string) string {
    return filepath.Join(RuntimesDir(), runtime, version, "pack.json")
}

func StateDir() string {
    return filepath.Join(Root(), "state")
}

func RegistryFile() string {
    return filepath.Join(Root(), "registry.json")
}

func GlobalConfig() string {
    return filepath.Join(Root(), "config.json")
}

// ProjectStateDir returns the .phpvm directory inside a project.
func ProjectStateDir(projectRoot string) string {
    return filepath.Join(projectRoot, ".phpvm")
}

// ProjectStateFile returns path to the project's state.json.
func ProjectStateFile(projectRoot string) string {
    return filepath.Join(ProjectStateDir(projectRoot), "state.json")
}

// ProjectIniFile returns path to the generated php.ini for a project.
func ProjectIniFile(projectRoot string) string {
    return filepath.Join(ProjectStateDir(projectRoot), "php.ini")
}
```

---

## Task 4: Implement the Manifest Package

### Types

```go
// internal/manifest/manifest.go

package manifest

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "gopkg.in/yaml.v3"
)

// Manifest represents a parsed runtime.yml file.
type Manifest struct {
    PhpvmSchema string         `yaml:"phpvm"`
    Runtime     RuntimeSection `yaml:"runtime"`
    Database    *DBSection     `yaml:"database,omitempty"`
    Extensions  []string       `yaml:"extensions,omitempty"`
    Server      *ServerSection `yaml:"server,omitempty"`
    Environment map[string]string `yaml:"environment,omitempty"`
    Project     *ProjectSection  `yaml:"project,omitempty"`

    // Set after parsing — not from YAML
    FilePath    string         `yaml:"-"`
    ProjectRoot string         `yaml:"-"`
}

type RuntimeSection struct {
    PHP      string `yaml:"php"`
    Node     string `yaml:"node,omitempty"`
    Composer string `yaml:"composer,omitempty"`
}

type DBSection struct {
    Engine  string `yaml:"engine"`
    Version string `yaml:"version"`
}

type ServerSection struct {
    Engine string `yaml:"engine,omitempty"`
    Port   int    `yaml:"port,omitempty"`
    Root   string `yaml:"root,omitempty"`
}

type ProjectSection struct {
    Name   string `yaml:"name,omitempty"`
    Domain string `yaml:"domain,omitempty"`
}
```

### Parse Function

```go
// Find walks up from startDir looking for runtime.yml.
// Returns the manifest and the directory it was found in.
func Find(startDir string) (*Manifest, error) {
    dir := startDir
    for {
        candidate := filepath.Join(dir, "runtime.yml")
        if _, err := os.Stat(candidate); err == nil {
            return ParseFile(candidate)
        }
        parent := filepath.Dir(dir)
        if parent == dir {
            return nil, fmt.Errorf(
                "no runtime.yml found in %s or any parent directory\n"+
                "Run: phpvm init", startDir)
        }
        dir = parent
    }
}

// ParseFile reads and validates a manifest from a specific path.
func ParseFile(path string) (*Manifest, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("cannot read runtime.yml: %w", err)
    }

    var m Manifest
    if err := yaml.Unmarshal(data, &m); err != nil {
        return nil, fmt.Errorf("invalid runtime.yml syntax: %w", err)
    }

    m.FilePath = path
    m.ProjectRoot = filepath.Dir(path)

    if err := m.Validate(); err != nil {
        return nil, err
    }

    return &m, nil
}
```

### Validate Function

```go
func (m *Manifest) Validate() error {
    if m.PhpvmSchema == "" {
        return fmt.Errorf("runtime.yml is missing required field 'phpvm'\nAdd: phpvm: \"1\"")
    }

    if m.Runtime.PHP == "" {
        return fmt.Errorf("runtime.yml is missing required field 'runtime.php'\nExample: php: \"8.3\"")
    }

    // Detect unquoted float version (e.g. yaml parsed 8.3 as "8.3" string — fine,
    // but 8.10 would parse as "8.1" — we should validate the format)
    if !isValidVersionString(m.Runtime.PHP) {
        return fmt.Errorf(
            "runtime.php must be a quoted version string\n"+
            "Use: php: \"8.3\" not php: %s", m.Runtime.PHP)
    }

    if m.Database != nil {
        if m.Database.Engine == "mysql" || m.Database.Engine == "mariadb" {
            if m.Database.Version == "" {
                return fmt.Errorf(
                    "database.version is required when database.engine is '%s'",
                    m.Database.Engine)
            }
        }
    }

    if m.Server != nil && m.Server.Port != 0 {
        if m.Server.Port < 1024 || m.Server.Port > 65535 {
            return fmt.Errorf("server.port must be between 1024 and 65535")
        }
    }

    return nil
}

func isValidVersionString(v string) bool {
    // Must match: "8", "8.3", "8.3.14"
    parts := strings.Split(v, ".")
    if len(parts) > 3 {
        return false
    }
    for _, p := range parts {
        if len(p) == 0 {
            return false
        }
        for _, c := range p {
            if c < '0' || c > '9' {
                return false
            }
        }
    }
    return true
}
```

---

## Task 5: Implement the Resolver Package

```go
// internal/resolver/resolver.go

package resolver

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
    "strings"

    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/paths"
)

// ResolvedRuntime holds concrete paths to all binaries for an environment.
type ResolvedRuntime struct {
    PHPVersion string
    PHPExe     string
    PHPCGIExe  string
    PHPExtDir  string
    PHPBinDir  string
    PHPIniPath string   // will be set to project-scoped ini
}

// ErrPackNotInstalled is returned when a required pack isn't on disk.
type ErrPackNotInstalled struct {
    Runtime string
    Version string
}

func (e *ErrPackNotInstalled) Error() string {
    return fmt.Sprintf(
        "%s %s is not installed\nRun: phpvm install %s@%s",
        e.Runtime, e.Version, strings.ToLower(e.Runtime), e.Version)
}

// ResolvePHP resolves the PHP pack for a given version specifier.
// Version can be "8.3" (minor) or "8.3.14" (exact).
func ResolvePHP(version string) (*ResolvedRuntime, error) {
    resolved, err := resolveVersion("php", version)
    if err != nil {
        return nil, err
    }

    phpDir := paths.PHPDir(resolved)
    binDir := paths.PHPBinDir(resolved)

    return &ResolvedRuntime{
        PHPVersion: resolved,
        PHPExe:     filepath.Join(binDir, "php.exe"),
        PHPCGIExe:  filepath.Join(binDir, "php-cgi.exe"),
        PHPExtDir:  paths.PHPExtDir(resolved),
        PHPBinDir:  binDir,
    }, nil
}

// resolveVersion finds the best-matching installed version for a specifier.
// "8.3" → finds highest installed 8.3.x
// "8.3.14" → finds exact match
func resolveVersion(runtime, specifier string) (string, error) {
    runtimeDir := filepath.Join(paths.RuntimesDir(), runtime)

    entries, err := os.ReadDir(runtimeDir)
    if err != nil {
        if os.IsNotExist(err) {
            return "", &ErrPackNotInstalled{Runtime: runtime, Version: specifier}
        }
        return "", fmt.Errorf("cannot read runtimes directory: %w", err)
    }

    var candidates []string
    for _, e := range entries {
        if !e.IsDir() {
            continue
        }
        name := e.Name()
        if strings.HasPrefix(name, specifier) {
            candidates = append(candidates, name)
        }
    }

    if len(candidates) == 0 {
        return "", &ErrPackNotInstalled{Runtime: runtime, Version: specifier}
    }

    // Sort descending — pick highest patch version
    sort.Sort(sort.Reverse(sort.StringSlice(candidates)))
    return candidates[0], nil
}

// ResolveFromManifest resolves all runtimes declared in a manifest.
func ResolveFromManifest(m *manifest.Manifest) (*ResolvedRuntime, error) {
    rt, err := ResolvePHP(m.Runtime.PHP)
    if err != nil {
        return nil, err
    }
    return rt, nil
}
```

---

## Task 6: Wire Up the CLI Skeleton

```go
// main.go
package main

import "github.com/yourname/phpvm/cmd"

func main() {
    cmd.Execute()
}
```

```go
// cmd/root.go
package cmd

import (
    "os"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "phpvm",
    Short: "PHP version manager for Windows",
    Long:  `phpvm — per-project PHP runtime orchestration. https://github.com/yourname/phpvm`,
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

func init() {
    rootCmd.PersistentFlags().Bool("json", false, "Output as JSON")
    rootCmd.PersistentFlags().BoolP("quiet", "q", false, "Suppress output")
    rootCmd.PersistentFlags().Bool("no-color", false, "Disable color")
}
```

Add stub commands for `version` and `list` so the binary compiles and runs.

---

## Task 7: Write Tests

Every package needs tests before moving to Phase 2.

**Required test coverage:**

`internal/manifest`:
- Parse a valid minimal manifest
- Parse a full manifest with all fields
- Error on missing `phpvm` field
- Error on missing `runtime.php`
- Error on unquoted version
- Error on missing `database.version` when engine is set
- `Find()` walks up directory tree correctly

`internal/resolver`:
- Resolves exact version ("8.3.14") when installed
- Resolves minor version ("8.3") to highest installed patch
- Returns `ErrPackNotInstalled` when not found
- Error message includes `phpvm install` hint

```bash
go test ./...
```

All tests must pass before proceeding to Phase 2.

---

## Phase 1 Completion Checklist

- [ ] `go mod init` complete, dependencies installed
- [ ] Project directory structure in place
- [ ] `internal/paths` package complete
- [ ] `internal/manifest` package complete with validation
- [ ] `internal/resolver` package complete
- [ ] `phpvm version` command works
- [ ] `phpvm list` shows installed runtimes (even if empty)
- [ ] All tests passing (`go test ./...`)
- [ ] `go build .` produces a working `phpvm.exe`
- [ ] `runtime.yml.example` in project root

---

## Proceed to Phase 2

When all items above are checked, read `docs/agent-guides/PHASE_2.md`.
