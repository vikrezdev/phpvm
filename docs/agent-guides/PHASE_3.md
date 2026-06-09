# Phase 3 — CLI Implementation

> Agent instruction: Do not start this phase until all Phase 2 checklist items are complete.  
> This phase completes the full CLI surface area and project state management.  
> Estimated effort: 4–6 days of focused work.

---

## Goal

By the end of Phase 3, phpvm is a complete, usable tool for PHP version management.  
All commands in `docs/specs/CLI_SPEC.md` must work except the process supervisor  
commands (`up` with services, `down`, `status` with service status) — those are Phase 4.

`phpvm up` in Phase 3 means: resolve + inject + open shell (no web server or DB yet).

---

## Prerequisites

- [ ] All Phase 2 checklist items complete
- [ ] Read `docs/specs/CLI_SPEC.md` completely

---

## Task 1: Project State Management (`internal/state/`)

Every project needs a small state file to track ports, active versions, and PIDs.

```go
// internal/state/state.go

package state

import (
    "crypto/md5"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/yourname/phpvm/internal/paths"
)

// ProjectState holds runtime state for one project (not committed to Git).
type ProjectState struct {
    ProjectRoot    string            `json:"project_root"`
    ProjectHash    string            `json:"project_hash"`
    ActivePHP      string            `json:"active_php,omitempty"`
    AllocatedPorts map[string]int    `json:"allocated_ports,omitempty"` // "http" → 8080
    RunningPIDs    map[string]int    `json:"running_pids,omitempty"`    // "nginx" → 12345
    LastActivated  time.Time         `json:"last_activated,omitempty"`
}

// Load reads project state from .phpvm/state.json.
// Returns an empty state if the file doesn't exist yet.
func Load(projectRoot string) (*ProjectState, error) {
    path := paths.ProjectStateFile(projectRoot)
    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            return &ProjectState{
                ProjectRoot:    projectRoot,
                ProjectHash:    HashProject(projectRoot),
                AllocatedPorts: map[string]int{},
                RunningPIDs:    map[string]int{},
            }, nil
        }
        return nil, fmt.Errorf("cannot read project state: %w", err)
    }

    var s ProjectState
    if err := json.Unmarshal(data, &s); err != nil {
        // Corrupt state — start fresh rather than blocking the developer
        return &ProjectState{
            ProjectRoot:    projectRoot,
            ProjectHash:    HashProject(projectRoot),
            AllocatedPorts: map[string]int{},
            RunningPIDs:    map[string]int{},
        }, nil
    }
    return &s, nil
}

// Save writes state to .phpvm/state.json.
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

// HashProject creates a stable short identifier for a project path.
// Used as key for global state storage.
func HashProject(projectRoot string) string {
    h := md5.Sum([]byte(filepath.ToSlash(projectRoot)))
    return fmt.Sprintf("%x", h[:6])
}

// AllocatePort finds and reserves a free port for a named service.
// If the service already has a port, returns the existing one.
func (s *ProjectState) AllocatePort(service string, preferred int) (int, error) {
    if existing, ok := s.AllocatedPorts[service]; ok {
        return existing, nil
    }

    port, err := findFreePort(preferred)
    if err != nil {
        return 0, err
    }

    s.AllocatedPorts[service] = port
    return port, nil
}

func findFreePort(preferred int) (int, error) {
    import "net"
    // Try preferred port first
    if preferred > 0 {
        ln, err := net.Listen("tcp", fmt.Sprintf(":%d", preferred))
        if err == nil {
            ln.Close()
            return preferred, nil
        }
    }

    // Auto-allocate starting from 8080
    for port := 8080; port < 9000; port++ {
        ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
        if err == nil {
            ln.Close()
            return port, nil
        }
    }
    return 0, fmt.Errorf("no free ports available in range 8080-8999")
}
```

---

## Task 2: `phpvm init` Command

```go
// cmd/init.go

package cmd

import (
    "bufio"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
    Use:   "init",
    Short: "Create a runtime.yml in the current directory",
    RunE:  runInit,
}

func init() {
    rootCmd.AddCommand(initCmd)
    initCmd.Flags().String("php", "", "PHP version (default: 8.3)")
    initCmd.Flags().String("mysql", "", "MySQL version (optional)")
    initCmd.Flags().Bool("nginx", true, "Use Nginx as web server")
    initCmd.Flags().Bool("apache", false, "Use Apache as web server")
    initCmd.Flags().BoolP("yes", "y", false, "Skip interactive prompts")
}

func runInit(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()
    manifestPath := filepath.Join(cwd, "runtime.yml")

    if _, err := os.Stat(manifestPath); err == nil {
        yes, _ := cmd.Flags().GetBool("yes")
        if !yes {
            fmt.Print("runtime.yml already exists. Overwrite? [y/N] ")
            reader := bufio.NewReader(os.Stdin)
            answer, _ := reader.ReadString('\n')
            if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "y") {
                fmt.Println("Cancelled.")
                return nil
            }
        }
    }

    // Detect project type
    projectType := detectProjectType(cwd)
    if projectType != "" {
        fmt.Printf("Detected: %s\n\n", projectType)
    }

    // Gather values
    phpVersion := promptOrFlag(cmd, "php", "PHP version", "8.3")
    mysqlVersion := promptOrFlag(cmd, "mysql", "MySQL version (leave blank to skip)", "")

    serverEngine := "nginx"
    useApache, _ := cmd.Flags().GetBool("apache")
    if useApache {
        serverEngine = "apache"
    }

    // Build manifest content
    content := buildManifestContent(phpVersion, mysqlVersion, serverEngine, cwd)

    if err := os.WriteFile(manifestPath, []byte(content), 0644); err != nil {
        return fmt.Errorf("cannot write runtime.yml: %w", err)
    }

    fmt.Println("\n✓ Created runtime.yml")
    fmt.Println("Next: run 'phpvm install' to install missing runtimes, then 'phpvm up'")
    return nil
}

func buildManifestContent(php, mysql, server, projectDir string) string {
    name := filepath.Base(projectDir)
    domain := strings.ToLower(strings.ReplaceAll(name, "_", "-")) + ".local"

    lines := []string{
        "# runtime.yml — managed by phpvm",
        `phpvm: "1"`,
        "",
        "runtime:",
        fmt.Sprintf(`  php: "%s"`, php),
    }

    if mysql != "" {
        lines = append(lines,
            "",
            "database:",
            "  engine: mysql",
            fmt.Sprintf(`  version: "%s"`, mysql),
        )
    }

    lines = append(lines,
        "",
        "server:",
        fmt.Sprintf("  engine: %s", server),
        "",
        "project:",
        fmt.Sprintf("  name: %s", name),
        fmt.Sprintf("  domain: %s", domain),
    )

    return strings.Join(lines, "\n") + "\n"
}

func detectProjectType(dir string) string {
    composerPath := filepath.Join(dir, "composer.json")
    data, err := os.ReadFile(composerPath)
    if err != nil {
        return ""
    }

    content := string(data)
    switch {
    case strings.Contains(content, "laravel/framework"):
        // Check version
        if strings.Contains(content, `"^11`) {
            return "Laravel 11 project"
        }
        if strings.Contains(content, `"^10`) {
            return "Laravel 10 project"
        }
        return "Laravel project"
    case strings.Contains(content, "symfony/symfony"):
        return "Symfony project"
    case strings.Contains(content, "wordpress"):
        return "WordPress project"
    default:
        return "PHP project (composer.json found)"
    }
}

func promptOrFlag(cmd *cobra.Command, flag, label, defaultVal string) string {
    // If flag was explicitly set, use it
    if cmd.Flags().Changed(flag) {
        val, _ := cmd.Flags().GetString(flag)
        return val
    }

    yes, _ := cmd.Flags().GetBool("yes")
    if yes {
        return defaultVal
    }

    // Interactive prompt
    fmt.Printf("%s [%s]: ", label, defaultVal)
    reader := bufio.NewReader(os.Stdin)
    answer, _ := reader.ReadString('\n')
    answer = strings.TrimSpace(answer)

    if answer == "" {
        return defaultVal
    }
    return answer
}
```

---

## Task 3: `phpvm up` (Phase 3 version — no services yet)

```go
// cmd/up.go

package cmd

import (
    "fmt"
    "os"

    "github.com/fatih/color"
    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/injector"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/packs"
    "github.com/yourname/phpvm/internal/resolver"
    "github.com/yourname/phpvm/internal/state"
)

var upCmd = &cobra.Command{
    Use:   "up",
    Short: "Start the project environment",
    RunE:  runUp,
}

func init() {
    rootCmd.AddCommand(upCmd)
    upCmd.Flags().Bool("no-shell", false, "Don't open an activated shell")
}

func runUp(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()

    // 1. Find and validate manifest
    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    projectName := getProjectName(m)
    fmt.Printf("phpvm — starting environment for %s\n\n", color.CyanString(projectName))

    // 2. Resolve PHP runtime
    rt, err := resolver.ResolvePHP(m.Runtime.PHP)
    if err != nil {
        return err
    }

    // 3. Generate project-scoped ini
    iniPath, err := packs.GenerateProjectIni(m, rt)
    if err != nil {
        return err
    }
    rt.PHPIniPath = iniPath

    // 4. Load/update project state
    ps, err := state.Load(m.ProjectRoot)
    if err != nil {
        return err
    }
    ps.ActivePHP = rt.PHPVersion
    if err := ps.Save(); err != nil {
        // Non-fatal — warn but continue
        fmt.Fprintf(os.Stderr, "⚠ Could not save project state: %v\n", err)
    }

    // 5. Print status
    green := color.New(color.FgGreen).SprintFunc()
    fmt.Printf("  %s PHP %s (NTS x64)\n", green("✓"), rt.PHPVersion)
    fmt.Printf("  %s php.ini → .phpvm/php.ini\n", green("✓"))
    fmt.Println()

    // Phase 4 will add service startup here
    if m.Database != nil {
        fmt.Printf("  ⚠ Database services not yet managed (Phase 4)\n")
    }

    // 6. Inject and open shell
    noShell, _ := cmd.Flags().GetBool("no-shell")
    if noShell {
        fmt.Println("Environment ready. Run 'phpvm shell' to activate.")
        return nil
    }

    fmt.Printf("Opening activated shell (PHP %s)...\n", rt.PHPVersion)
    fmt.Printf("Type 'exit' to return to your normal shell.\n\n")

    return injector.SpawnShell(injector.Runtime{
        PHPBinDir:  rt.PHPBinDir,
        PHPIniPath: iniPath,
        PHPVersion: rt.PHPVersion,
    })
}

func getProjectName(m *manifest.Manifest) string {
    if m.Project != nil && m.Project.Name != "" {
        return m.Project.Name
    }
    return filepath.Base(m.ProjectRoot)
}
```

---

## Task 4: `phpvm use` Command

```go
// cmd/use.go

package cmd

import (
    "bufio"
    "fmt"
    "os"
    "strings"

    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/resolver"
)

var useCmd = &cobra.Command{
    Use:   "use <version>",
    Short: "Switch PHP version for the current project",
    Args:  cobra.ExactArgs(1),
    RunE:  runUse,
}

func init() {
    rootCmd.AddCommand(useCmd)
}

func runUse(cmd *cobra.Command, args []string) error {
    version := args[0]
    cwd, _ := os.Getwd()

    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    oldVersion := m.Runtime.PHP

    // Check if new version is installed
    _, err = resolver.ResolvePHP(version)
    notInstalled := err != nil

    // Update the manifest file
    if err := updateManifestPHPVersion(m.FilePath, oldVersion, version); err != nil {
        return fmt.Errorf("cannot update runtime.yml: %w", err)
    }

    fmt.Printf("Updated runtime.yml: PHP %s → %s\n", oldVersion, version)

    if notInstalled {
        fmt.Printf("\nPHP %s is not installed.\n", version)
        fmt.Print("Install now? [Y/n] ")
        reader := bufio.NewReader(os.Stdin)
        answer, _ := reader.ReadString('\n')
        answer = strings.TrimSpace(strings.ToLower(answer))
        if answer == "" || answer == "y" {
            return runInstall(cmd, []string{"php@" + version})
        }
        fmt.Printf("Run 'phpvm install php@%s' when ready.\n", version)
    }

    return nil
}

// updateManifestPHPVersion rewrites the php: field in runtime.yml.
// Uses string replacement to preserve comments and formatting.
func updateManifestPHPVersion(filePath, old, new string) error {
    data, err := os.ReadFile(filePath)
    if err != nil {
        return err
    }

    content := string(data)

    // Replace  php: "8.x"  with  php: "new"
    oldLine := fmt.Sprintf(`php: "%s"`, old)
    newLine := fmt.Sprintf(`php: "%s"`, new)
    updated := strings.Replace(content, oldLine, newLine, 1)

    if updated == content {
        // Try without quotes (shouldn't happen but be safe)
        oldLine = fmt.Sprintf("php: %s", old)
        newLine = fmt.Sprintf(`php: "%s"`, new)
        updated = strings.Replace(content, oldLine, newLine, 1)
    }

    return os.WriteFile(filePath, []byte(updated), 0644)
}
```

---

## Task 5: `phpvm status` Command (Phase 3 version)

```go
// cmd/status.go

package cmd

import (
    "fmt"
    "os"

    "github.com/fatih/color"
    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/resolver"
    "github.com/yourname/phpvm/internal/state"
)

var statusCmd = &cobra.Command{
    Use:   "status",
    Short: "Show environment status for current project",
    RunE:  runStatus,
}

func init() {
    rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()

    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    ps, _ := state.Load(m.ProjectRoot)

    fmt.Printf("Project: %s\n", color.CyanString(getProjectName(m)))
    fmt.Printf("Manifest: %s\n\n", m.FilePath)

    // PHP
    _, resolveErr := resolver.ResolvePHP(m.Runtime.PHP)
    if resolveErr != nil {
        fmt.Printf("  PHP %s   %s (not installed)\n",
            m.Runtime.PHP,
            color.RedString("✗"))
        fmt.Printf("  Fix: phpvm install php@%s\n", m.Runtime.PHP)
    } else {
        fmt.Printf("  PHP %s   %s\n",
            m.Runtime.PHP,
            color.GreenString("✓ installed"))
    }

    // Active version from state
    if ps.ActivePHP != "" {
        fmt.Printf("  Last active: PHP %s\n", ps.ActivePHP)
    }

    // Services (Phase 4 will expand this)
    if m.Database != nil {
        fmt.Printf("\n  Database: %s %s  %s\n",
            m.Database.Engine, m.Database.Version,
            color.YellowString("(managed in Phase 4)"))
    }

    return nil
}
```

---

## Task 6: `phpvm doctor` Command

```go
// cmd/doctor.go

package cmd

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"

    "github.com/fatih/color"
    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/internal/resolver"
)

var doctorCmd = &cobra.Command{
    Use:   "doctor",
    Short: "Diagnose common phpvm issues",
    RunE:  runDoctor,
}

func init() {
    rootCmd.AddCommand(doctorCmd)
}

type check struct {
    label string
    run   func() (warn bool, msg string)
}

func runDoctor(cmd *cobra.Command, args []string) error {
    green := color.New(color.FgGreen).SprintFunc()
    yellow := color.New(color.FgYellow).SprintFunc()
    red := color.New(color.FgRed).SprintFunc()

    checks := []check{
        {
            label: "phpvm data directory exists and is writable",
            run: func() (bool, string) {
                dir := paths.Root()
                if err := os.MkdirAll(dir, 0755); err != nil {
                    return false, fmt.Sprintf("Cannot create %s: %v", dir, err)
                }
                testFile := filepath.Join(dir, ".write_test")
                if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
                    return false, fmt.Sprintf("Directory not writable: %s", dir)
                }
                os.Remove(testFile)
                return true, ""
            },
        },
        {
            label: "No conflicting PHP in system PATH",
            run: func() (bool, string) {
                phpPath, err := exec.LookPath("php")
                if err != nil {
                    return true, "" // No PHP in PATH at all — that's fine
                }
                // Check if it's one of ours
                if filepath.HasPrefix(phpPath, paths.RuntimesDir()) {
                    return true, ""
                }
                return false, fmt.Sprintf(
                    "php found at %s (not managed by phpvm)\n"+
                    "  This may conflict with phpvm-managed environments.\n"+
                    "  Consider removing it from your system PATH.",
                    phpPath,
                )
            },
        },
        {
            label: "At least one PHP version installed",
            run: func() (bool, string) {
                runtimesDir := filepath.Join(paths.RuntimesDir(), "php")
                entries, err := os.ReadDir(runtimesDir)
                if err != nil || len(entries) == 0 {
                    return false, "No PHP versions installed.\n  Run: phpvm install php@8.3"
                }
                return true, fmt.Sprintf("%d version(s) installed", len(entries))
            },
        },
        {
            label: "APPDATA environment variable set",
            run: func() (bool, string) {
                if os.Getenv("APPDATA") == "" {
                    return false, "APPDATA is not set. phpvm may not find its data directory."
                }
                return true, ""
            },
        },
    }

    hasErrors := false
    hasWarnings := false

    fmt.Println("phpvm doctor\n")

    for _, c := range checks {
        ok, msg := c.run()
        if ok {
            fmt.Printf("  %s %s\n", green("✓"), c.label)
            if msg != "" {
                fmt.Printf("    %s\n", msg)
            }
        } else if msg != "" && len(msg) < 80 {
            // Short message = warning
            fmt.Printf("  %s %s\n", yellow("⚠"), c.label)
            fmt.Printf("    %s\n", msg)
            hasWarnings = true
        } else {
            fmt.Printf("  %s %s\n", red("✗"), c.label)
            if msg != "" {
                fmt.Printf("    %s\n", msg)
            }
            hasErrors = true
        }
    }

    fmt.Println()
    if hasErrors {
        fmt.Println(red("Issues found. Fix the errors above and re-run phpvm doctor."))
        os.Exit(2)
    } else if hasWarnings {
        fmt.Println(yellow("Warnings found. phpvm should work but review the above."))
        os.Exit(1)
    } else {
        fmt.Println(green("All checks passed. phpvm is healthy."))
    }

    return nil
}
```

---

## Task 7: `phpvm snapshot` Command

```go
// cmd/snapshot.go

package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"

    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/internal/resolver"
)

var snapshotCmd = &cobra.Command{
    Use:   "snapshot [name]",
    Short: "Save a snapshot of the current environment",
    RunE:  runSnapshot,
}

func init() {
    rootCmd.AddCommand(snapshotCmd)
}

func runSnapshot(cmd *cobra.Command, args []string) error {
    cwd, _ := os.Getwd()

    m, err := manifest.Find(cwd)
    if err != nil {
        return err
    }

    // Resolve exact version (not range)
    rt, err := resolver.ResolvePHP(m.Runtime.PHP)
    if err != nil {
        return err
    }

    name := "snapshot-" + time.Now().Format("2006-01-02-150405")
    if len(args) > 0 {
        name = args[0]
    }

    snapshotDir := filepath.Join(paths.ProjectStateDir(m.ProjectRoot), "snapshots")
    os.MkdirAll(snapshotDir, 0755)

    snapshotPath := filepath.Join(snapshotDir, name+".yml")

    lines := []string{
        "# phpvm snapshot",
        fmt.Sprintf("# Created: %s", time.Now().Format(time.RFC3339)),
        fmt.Sprintf("# Project: %s", getProjectName(m)),
        "",
        `phpvm: "1"`,
        "snapshot:",
        fmt.Sprintf("  name: %s", name),
        fmt.Sprintf("  created_at: %s", time.Now().Format(time.RFC3339)),
        "",
        "runtime:",
        fmt.Sprintf(`  php: "%s"`, rt.PHPVersion), // exact version
    }

    if m.Runtime.Node != "" {
        lines = append(lines, fmt.Sprintf(`  node: "%s"`, m.Runtime.Node))
    }

    if len(m.Extensions) > 0 {
        lines = append(lines, "", "extensions:")
        for _, ext := range m.Extensions {
            lines = append(lines, fmt.Sprintf("  - %s", ext))
        }
    }

    content := strings.Join(lines, "\n") + "\n"

    if err := os.WriteFile(snapshotPath, []byte(content), 0644); err != nil {
        return fmt.Errorf("cannot write snapshot: %w", err)
    }

    fmt.Printf("✓ Snapshot saved: .phpvm/snapshots/%s.yml\n", name)
    fmt.Printf("  PHP: %s\n", rt.PHPVersion)
    if len(m.Extensions) > 0 {
        fmt.Printf("  Extensions: %s\n", strings.Join(m.Extensions, ", "))
    }

    return nil
}
```

---

## Task 8: `phpvm update` Command

```go
// cmd/update.go

package cmd

import (
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/registry"
)

const registryURL = "https://raw.githubusercontent.com/yourname/phpvm/main/registry/registry.json"

var updateCmd = &cobra.Command{
    Use:   "update",
    Short: "Update the phpvm runtime registry",
    RunE:  runUpdate,
}

func init() {
    rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
    fmt.Print("Fetching latest registry... ")

    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Get(registryURL)
    if err != nil {
        return fmt.Errorf("cannot reach update server: %w\nCheck your internet connection.", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("update server returned HTTP %d", resp.StatusCode)
    }

    var reg registry.Registry
    if err := json.NewDecoder(resp.Body).Decode(&reg); err != nil {
        return fmt.Errorf("invalid registry data from server: %w", err)
    }

    if err := reg.Save(); err != nil {
        return fmt.Errorf("cannot save updated registry: %w", err)
    }

    fmt.Println("✓")
    fmt.Printf("Registry updated (schema v%d, %s)\n", reg.Schema, reg.UpdatedAt.Format("2006-01-02"))

    // Show newly available versions
    fmt.Println("\nAvailable PHP versions:")
    for minor, v := range reg.PHP {
        fmt.Printf("  php@%-6s  latest: %s\n", minor, v.Latest)
    }

    return nil
}
```

---

## Phase 3 Completion Checklist

- [ ] `phpvm init` generates a valid `runtime.yml` with project detection
- [ ] `phpvm up` activates environment and opens shell with correct PHP
- [ ] `phpvm use 8.3` updates `runtime.yml` and prompts to install if needed
- [ ] `phpvm status` shows resolved/unresolved pack status
- [ ] `phpvm snapshot` saves exact version snapshot to `.phpvm/snapshots/`
- [ ] `phpvm doctor` runs all health checks and exits with correct code
- [ ] `phpvm update` fetches latest registry from GitHub
- [ ] `phpvm list` shows installed versions with usage count
- [ ] `phpvm uninstall php@8.1` removes pack with confirmation
- [ ] All commands respect `--json`, `--quiet`, `--no-color` flags
- [ ] Error messages always include an actionable fix hint
- [ ] All tests pass (`go test ./...`)
- [ ] Binary compiles and runs on Windows (`GOOS=windows go build .`)

---

## Proceed to Phase 4

When all items above are checked, read `docs/agent-guides/PHASE_4.md`.
