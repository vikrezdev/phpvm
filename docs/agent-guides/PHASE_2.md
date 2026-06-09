# Phase 2 — Core Engine

> Agent instruction: Do not start this phase until all Phase 1 checklist items are complete.  
> This phase builds the download, installation, and environment injection subsystems.  
> Estimated effort: 5–7 days of focused work.

---

## Goal

By the end of Phase 2, a developer can:
1. Run `phpvm install php@8.3` and have PHP 8.3 downloaded, verified, and installed
2. Run `phpvm shell` and get a working shell where `php --version` returns the correct version
3. Run `phpvm run php -r "echo PHP_VERSION;"` and get the correct output

No web server, no database yet — that is Phase 4.

---

## Prerequisites

- [ ] All Phase 1 checklist items complete
- [ ] Read `docs/architecture/RUNTIME_PACKS.md` completely
- [ ] Read `docs/architecture/ENV_INJECTION.md` completely

---

## Task 1: Registry System (`registry/`)

The registry maps version specifiers to download URLs and checksums.

### File: `registry/registry.go`

```go
package registry

import (
    "encoding/json"
    "fmt"
    "os"
    "time"

    "github.com/yourname/phpvm/internal/paths"
)

type Registry struct {
    Schema    int                        `json:"schema"`
    UpdatedAt time.Time                  `json:"updated_at"`
    PHP       map[string]RuntimeVersions `json:"php"`
    MySQL     map[string]RuntimeVersions `json:"mysql,omitempty"`
    Node      map[string]RuntimeVersions `json:"node,omitempty"`
}

type RuntimeVersions struct {
    Latest   string                     `json:"latest"`
    Versions map[string]ArchVariants    `json:"versions"`
}

type ArchVariants struct {
    X64NTS *BuildInfo `json:"x64_nts,omitempty"`
    X64TS  *BuildInfo `json:"x64_ts,omitempty"`
    X86NTS *BuildInfo `json:"x86_nts,omitempty"`
}

type BuildInfo struct {
    URL    string `json:"url"`
    SHA256 string `json:"sha256"`
    Size   int64  `json:"size_bytes,omitempty"`
}

// Load reads the registry from disk.
// If not found, returns the bundled default registry.
func Load() (*Registry, error) {
    path := paths.RegistryFile()
    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            return defaultRegistry(), nil
        }
        return nil, fmt.Errorf("cannot read registry: %w", err)
    }

    var r Registry
    if err := json.Unmarshal(data, &r); err != nil {
        return nil, fmt.Errorf("corrupt registry file: %w\nFix: phpvm update", err)
    }
    return &r, nil
}

// Save writes the registry to disk.
func (r *Registry) Save() error {
    data, err := json.MarshalIndent(r, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(paths.RegistryFile(), data, 0644)
}

// ResolvePHP returns the BuildInfo for a PHP version specifier.
// Accepts "8.3" (latest patch of that minor) or "8.3.14" (exact).
func (r *Registry) ResolvePHP(specifier string) (exactVersion string, info *BuildInfo, err error) {
    // Try minor version match first
    if minor, ok := r.PHP[specifier]; ok {
        exact := minor.Latest
        v, ok2 := minor.Versions[exact]
        if !ok2 {
            return "", nil, fmt.Errorf("registry error: latest version %s not found", exact)
        }
        if v.X64NTS == nil {
            return "", nil, fmt.Errorf("no x64 NTS build available for PHP %s", exact)
        }
        return exact, v.X64NTS, nil
    }

    // Try exact version match
    // Extract minor from "8.3.14" → "8.3"
    parts := splitVersion(specifier)
    if len(parts) == 3 {
        minor := parts[0] + "." + parts[1]
        if mv, ok := r.PHP[minor]; ok {
            if v, ok2 := mv.Versions[specifier]; ok2 {
                if v.X64NTS == nil {
                    return "", nil, fmt.Errorf("no x64 NTS build for PHP %s", specifier)
                }
                return specifier, v.X64NTS, nil
            }
        }
    }

    return "", nil, fmt.Errorf(
        "PHP %s is not available in the registry\nRun: phpvm update\nOr list available: phpvm list php --available",
        specifier,
    )
}

func splitVersion(v string) []string {
    result := []string{}
    start := 0
    for i, c := range v {
        if c == '.' {
            result = append(result, v[start:i])
            start = i + 1
        }
    }
    result = append(result, v[start:])
    return result
}
```

### File: `registry/defaults.go`

This file contains the bundled registry so phpvm works offline for known versions.  
It must be kept up to date as new PHP versions release.

```go
package registry

import "time"

func defaultRegistry() *Registry {
    return &Registry{
        Schema:    1,
        UpdatedAt: time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
        PHP: map[string]RuntimeVersions{
            "8.4": {
                Latest: "8.4.3",
                Versions: map[string]ArchVariants{
                    "8.4.3": {
                        X64NTS: &BuildInfo{
                            URL:    "https://windows.php.net/downloads/releases/php-8.4.3-nts-Win32-vs17-x64.zip",
                            SHA256: "REPLACE_WITH_REAL_CHECKSUM",
                        },
                    },
                },
            },
            "8.3": {
                Latest: "8.3.15",
                Versions: map[string]ArchVariants{
                    "8.3.15": {
                        X64NTS: &BuildInfo{
                            URL:    "https://windows.php.net/downloads/releases/php-8.3.15-nts-Win32-vs16-x64.zip",
                            SHA256: "REPLACE_WITH_REAL_CHECKSUM",
                        },
                    },
                },
            },
            "8.2": {
                Latest: "8.2.27",
                Versions: map[string]ArchVariants{
                    "8.2.27": {
                        X64NTS: &BuildInfo{
                            URL:    "https://windows.php.net/downloads/releases/php-8.2.27-nts-Win32-vs16-x64.zip",
                            SHA256: "REPLACE_WITH_REAL_CHECKSUM",
                        },
                    },
                },
            },
            "8.1": {
                Latest: "8.1.31",
                Versions: map[string]ArchVariants{
                    "8.1.31": {
                        X64NTS: &BuildInfo{
                            URL:    "https://windows.php.net/downloads/releases/php-8.1.31-nts-Win32-vs16-x64.zip",
                            SHA256: "REPLACE_WITH_REAL_CHECKSUM",
                        },
                    },
                },
            },
            "7.4": {
                Latest: "7.4.33",
                Versions: map[string]ArchVariants{
                    "7.4.33": {
                        X64NTS: &BuildInfo{
                            URL:    "https://windows.php.net/downloads/releases/archives/php-7.4.33-nts-Win32-vc15-x64.zip",
                            SHA256: "REPLACE_WITH_REAL_CHECKSUM",
                        },
                    },
                },
            },
        },
    }
}
```

> Agent note: Before shipping, replace all `REPLACE_WITH_REAL_CHECKSUM` values  
> with the real SHA256 hashes from https://windows.php.net/downloads/releases/  
> Do NOT ship with placeholder checksums — verification would always fail.

---

## Task 2: Downloader Package (`internal/downloader/`)

```go
// internal/downloader/downloader.go

package downloader

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"

    "github.com/schollz/progressbar/v3"
)

// Download fetches a URL to a local file with a progress bar.
// Returns the path to the downloaded file.
func Download(url, destDir, filename string) (string, error) {
    if err := os.MkdirAll(destDir, 0755); err != nil {
        return "", fmt.Errorf("cannot create download directory: %w", err)
    }

    destPath := filepath.Join(destDir, filename)

    // Resume: if partially downloaded, skip
    // For simplicity in v1, always re-download
    tmpPath := destPath + ".tmp"

    resp, err := http.Get(url)
    if err != nil {
        return "", fmt.Errorf("download failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("download failed: HTTP %d from %s", resp.StatusCode, url)
    }

    f, err := os.Create(tmpPath)
    if err != nil {
        return "", fmt.Errorf("cannot create temp file: %w", err)
    }
    defer f.Close()

    bar := progressbar.DefaultBytes(resp.ContentLength, "Downloading")

    if _, err := io.Copy(io.MultiWriter(f, bar), resp.Body); err != nil {
        os.Remove(tmpPath)
        return "", fmt.Errorf("download interrupted: %w", err)
    }

    f.Close()
    if err := os.Rename(tmpPath, destPath); err != nil {
        return "", fmt.Errorf("cannot finalize download: %w", err)
    }

    return destPath, nil
}

// VerifySHA256 checks that a file matches an expected checksum.
func VerifySHA256(filePath, expected string) error {
    f, err := os.Open(filePath)
    if err != nil {
        return fmt.Errorf("cannot open file for verification: %w", err)
    }
    defer f.Close()

    h := sha256.New()
    if _, err := io.Copy(h, f); err != nil {
        return fmt.Errorf("checksum computation failed: %w", err)
    }

    actual := hex.EncodeToString(h.Sum(nil))
    if actual != expected {
        return fmt.Errorf(
            "checksum mismatch — download may be corrupted\n"+
            "  expected: %s\n"+
            "  got:      %s\n"+
            "Please try again.",
            expected, actual,
        )
    }
    return nil
}

// TempDownloadDir returns the temp directory for phpvm downloads.
func TempDownloadDir() string {
    return filepath.Join(os.TempDir(), "phpvm", "downloads")
}
```

---

## Task 3: Pack Installer (`internal/packs/`)

```go
// internal/packs/installer.go

package packs

import (
    "archive/zip"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    "github.com/yourname/phpvm/internal/downloader"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/registry"
)

// PackMeta is written to pack.json after successful install.
type PackMeta struct {
    Version          string    `json:"version"`
    VersionMinor     string    `json:"version_minor"`
    Architecture     string    `json:"architecture"`
    ThreadSafety     string    `json:"thread_safety"`
    InstalledAt      time.Time `json:"installed_at"`
    SourceURL        string    `json:"source_url"`
    ChecksumSHA256   string    `json:"checksum_sha256"`
    ComposerVersion  string    `json:"composer_version,omitempty"`
    PhpvmSchema      int       `json:"phpvm_schema"`
}

// InstallPHP downloads, verifies, extracts, and registers a PHP runtime pack.
func InstallPHP(version string, info *registry.BuildInfo, exactVersion string) error {
    packDir := paths.PHPDir(exactVersion)

    // Check if already installed
    if _, err := os.Stat(packDir); err == nil {
        return fmt.Errorf("PHP %s is already installed\nUse --force to reinstall", exactVersion)
    }

    fmt.Printf("Installing PHP %s (NTS x64)\n", exactVersion)

    // Step 1: Download
    filename := fmt.Sprintf("php-%s-nts-x64.zip", exactVersion)
    zipPath, err := downloader.Download(info.URL, downloader.TempDownloadDir(), filename)
    if err != nil {
        return err
    }

    // Step 2: Verify checksum
    fmt.Print("Verifying checksum... ")
    if err := downloader.VerifySHA256(zipPath, info.SHA256); err != nil {
        os.Remove(zipPath)
        return err
    }
    fmt.Println("✓")

    // Step 3: Extract to staging
    stagingDir := filepath.Join(os.TempDir(), "phpvm", "staging", "php-"+exactVersion)
    fmt.Print("Extracting... ")
    if err := extractZip(zipPath, stagingDir); err != nil {
        return fmt.Errorf("extraction failed: %w", err)
    }
    fmt.Println("✓")

    // Step 4: Detect layout and normalize
    // PHP zips extract their contents directly (no top-level folder)
    // So stagingDir already has php.exe, ext/, etc.
    if err := validatePHPExtract(stagingDir); err != nil {
        return fmt.Errorf("invalid PHP archive layout: %w", err)
    }

    // Step 5: Generate php.ini
    if err := generatePHPIni(stagingDir, exactVersion); err != nil {
        return fmt.Errorf("failed to generate php.ini: %w", err)
    }

    // Step 6: Write pack.json
    minor := majorMinor(exactVersion)
    meta := PackMeta{
        Version:        exactVersion,
        VersionMinor:   minor,
        Architecture:   "x64",
        ThreadSafety:   "nts",
        InstalledAt:    time.Now().UTC(),
        SourceURL:      info.URL,
        ChecksumSHA256: info.SHA256,
        PhpvmSchema:    1,
    }
    metaData, _ := json.MarshalIndent(meta, "", "  ")
    if err := os.WriteFile(filepath.Join(stagingDir, "pack.json"), metaData, 0644); err != nil {
        return fmt.Errorf("failed to write pack.json: %w", err)
    }

    // Step 7: Move staging → final (atomic on same drive)
    if err := os.MkdirAll(filepath.Dir(packDir), 0755); err != nil {
        return fmt.Errorf("cannot create runtimes directory: %w", err)
    }
    if err := os.Rename(stagingDir, packDir); err != nil {
        // Rename can fail across drives — fall back to copy+delete
        if err2 := copyDir(stagingDir, packDir); err2 != nil {
            return fmt.Errorf("cannot move pack to final location: %w", err2)
        }
        os.RemoveAll(stagingDir)
    }

    // Step 8: Cleanup temp zip
    os.Remove(zipPath)

    fmt.Printf("✓ PHP %s installed\n", exactVersion)
    fmt.Printf("\nRun 'phpvm up' to start your environment.\n")
    return nil
}

func validatePHPExtract(dir string) error {
    required := []string{"php.exe", "php-cgi.exe", "ext"}
    for _, f := range required {
        if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
            return fmt.Errorf("expected file/dir missing in PHP archive: %s", f)
        }
    }
    return nil
}

func generatePHPIni(phpDir, version string) error {
    // Use php.ini-production as base
    basePath := filepath.Join(phpDir, "php.ini-production")
    base, err := os.ReadFile(basePath)
    if err != nil {
        // php.ini-production not found — create minimal ini
        base = []byte{}
    }

    ini := string(base)

    // Append phpvm-managed settings at the end
    // These override any settings in the base ini
    ini += fmt.Sprintf(`

; === phpvm managed settings — do not edit below this line ===
extension_dir = "ext"

; Core extensions always enabled
extension=curl
extension=mbstring
extension=openssl
extension=pdo_mysql
extension=pdo_sqlite
extension=fileinfo
extension=zip

; Performance
opcache.enable=1
opcache.enable_cli=0
opcache.memory_consumption=128
opcache.max_accelerated_files=10000

; Error reporting for development
error_reporting=E_ALL
display_errors=On
display_startup_errors=On
log_errors=On

; Limits
memory_limit=256M
max_execution_time=60
upload_max_filesize=100M
post_max_size=100M
`)

    return os.WriteFile(filepath.Join(phpDir, "php.ini"), []byte(ini), 0644)
}

func extractZip(src, dest string) error {
    r, err := zip.OpenReader(src)
    if err != nil {
        return err
    }
    defer r.Close()

    os.MkdirAll(dest, 0755)

    for _, f := range r.File {
        fpath := filepath.Join(dest, f.Name)

        if f.FileInfo().IsDir() {
            os.MkdirAll(fpath, 0755)
            continue
        }

        if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
            return err
        }

        outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
        if err != nil {
            return err
        }

        rc, err := f.Open()
        if err != nil {
            outFile.Close()
            return err
        }

        _, err = io.Copy(outFile, rc)
        outFile.Close()
        rc.Close()

        if err != nil {
            return err
        }
    }

    return nil
}

func majorMinor(version string) string {
    parts := []byte(version)
    dots := 0
    for i, c := range parts {
        if c == '.' {
            dots++
            if dots == 2 {
                return version[:i]
            }
        }
    }
    return version
}

// copyDir recursively copies src to dst (cross-drive fallback).
func copyDir(src, dst string) error {
    return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        rel, err := filepath.Rel(src, path)
        if err != nil {
            return err
        }
        target := filepath.Join(dst, rel)
        if info.IsDir() {
            return os.MkdirAll(target, info.Mode())
        }
        return copyFile(path, target, info.Mode())
    })
}

func copyFile(src, dst string, mode os.FileMode) error {
    in, err := os.Open(src)
    if err != nil {
        return err
    }
    defer in.Close()

    out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
    if err != nil {
        return err
    }
    defer out.Close()

    _, err = io.Copy(out, in)
    return err
}
```

---

## Task 4: INI Generator (`internal/packs/ini.go`)

The project-scoped INI is separate from the pack's global `php.ini`.  
It is generated fresh every time `phpvm up` runs.

```go
// internal/packs/ini.go

package packs

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/paths"
    "github.com/yourname/phpvm/internal/resolver"
)

// GenerateProjectIni creates a project-scoped php.ini in .phpvm/php.ini.
// This ini is passed to PHP via PHPRC env var — it does NOT modify the pack.
func GenerateProjectIni(m *manifest.Manifest, rt *resolver.ResolvedRuntime) (string, error) {
    stateDir := paths.ProjectStateDir(m.ProjectRoot)
    if err := os.MkdirAll(stateDir, 0755); err != nil {
        return "", fmt.Errorf("cannot create .phpvm directory: %w", err)
    }

    // Always-enabled core extensions
    coreExts := []string{
        "curl", "mbstring", "openssl",
        "pdo", "pdo_mysql", "pdo_sqlite",
        "fileinfo", "zip", "tokenizer",
        "json", "ctype",
    }

    // Merge with project-declared extensions (deduplicated)
    allExts := mergeExtensions(coreExts, m.Extensions)

    var lines []string
    lines = append(lines,
        "; Generated by phpvm — do not edit manually",
        fmt.Sprintf("; Project: %s", projectName(m)),
        fmt.Sprintf("; PHP: %s", rt.PHPVersion),
        "",
        fmt.Sprintf(`extension_dir = "%s"`, rt.PHPExtDir),
        "",
        "; Extensions",
    )

    for _, ext := range allExts {
        lines = append(lines, fmt.Sprintf("extension=%s", ext))
    }

    lines = append(lines,
        "",
        "; Development settings",
        "error_reporting=E_ALL",
        "display_errors=On",
        "display_startup_errors=On",
        "log_errors=On",
        fmt.Sprintf(`error_log = "%s"`, filepath.Join(stateDir, "php_errors.log")),
        "",
        "; Limits",
        "memory_limit=256M",
        "max_execution_time=60",
        "upload_max_filesize=100M",
        "post_max_size=100M",
    )

    content := strings.Join(lines, "\n") + "\n"
    iniPath := paths.ProjectIniFile(m.ProjectRoot)
    if err := os.WriteFile(iniPath, []byte(content), 0644); err != nil {
        return "", fmt.Errorf("cannot write project php.ini: %w", err)
    }

    return iniPath, nil
}

func mergeExtensions(base, extra []string) []string {
    seen := map[string]bool{}
    result := []string{}
    for _, e := range append(base, extra...) {
        if !seen[e] {
            seen[e] = true
            result = append(result, e)
        }
    }
    return result
}

func projectName(m *manifest.Manifest) string {
    if m.Project != nil && m.Project.Name != "" {
        return m.Project.Name
    }
    return filepath.Base(m.ProjectRoot)
}
```

---

## Task 5: Environment Injector (`internal/injector/`)

Implement exactly as specified in `docs/architecture/ENV_INJECTION.md`.

Key points to implement:
- `BuildEnv(rt Runtime) []string` — never calls setx
- `SpawnShell(rt Runtime) error` — opens cmd.exe or powershell with injected env
- `RunCommand(rt Runtime, args []string) error` — runs one command
- `detectShell()` — checks COMSPEC, falls back to cmd.exe
- Sets `PHPRC` and `PHP_INI_SCAN_DIR=""` to guarantee correct ini loading

See the full code listing in `docs/architecture/ENV_INJECTION.md`.

---

## Task 6: Wire Up `phpvm install` Command

```go
// cmd/install.go

package cmd

import (
    "fmt"
    "strings"

    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/packs"
    "github.com/yourname/phpvm/registry"
)

var installCmd = &cobra.Command{
    Use:   "install [runtime@version]",
    Short: "Install a runtime pack",
    Long: `Install a PHP (or MySQL/Node) runtime pack.

Examples:
  phpvm install              # install everything in runtime.yml
  phpvm install php@8.3      # install PHP 8.3 (latest patch)
  phpvm install php@8.3.14   # install exact version`,
    RunE: runInstall,
}

func init() {
    rootCmd.AddCommand(installCmd)
    installCmd.Flags().Bool("force", false, "Reinstall even if already installed")
}

func runInstall(cmd *cobra.Command, args []string) error {
    reg, err := registry.Load()
    if err != nil {
        return err
    }

    // No args → install from runtime.yml
    if len(args) == 0 {
        return installFromManifest(reg)
    }

    return installTarget(reg, args[0])
}

func installFromManifest(reg *registry.Registry) error {
    m, err := manifest.Find(".")
    if err != nil {
        return err
    }

    fmt.Printf("Installing runtimes for %s...\n\n", projectNameFromManifest(m))
    return installTarget(reg, "php@"+m.Runtime.PHP)
}

func installTarget(reg *registry.Registry, target string) error {
    parts := strings.SplitN(target, "@", 2)
    if len(parts) != 2 {
        return fmt.Errorf("invalid format: use runtime@version (e.g. php@8.3)")
    }

    runtime := strings.ToLower(parts[0])
    version := parts[1]

    switch runtime {
    case "php":
        exactVersion, info, err := reg.ResolvePHP(version)
        if err != nil {
            return err
        }
        return packs.InstallPHP(version, info, exactVersion)
    default:
        return fmt.Errorf("unknown runtime: %s\nSupported: php, mysql, node", runtime)
    }
}

func projectNameFromManifest(m *manifest.Manifest) string {
    if m.Project != nil && m.Project.Name != "" {
        return m.Project.Name
    }
    return filepath.Base(m.ProjectRoot)
}
```

---

## Task 7: Wire Up `phpvm shell` and `phpvm run`

```go
// cmd/shell.go

package cmd

import (
    "os"

    "github.com/spf13/cobra"
    "github.com/yourname/phpvm/internal/injector"
    "github.com/yourname/phpvm/internal/manifest"
    "github.com/yourname/phpvm/internal/packs"
    "github.com/yourname/phpvm/internal/resolver"
)

var shellCmd = &cobra.Command{
    Use:   "shell",
    Short: "Open a shell with the project runtime activated",
    RunE:  runShell,
}

var runCmd = &cobra.Command{
    Use:   "run <command> [args...]",
    Short: "Run a command in the project environment",
    RunE:  runRun,
    // DisableFlagParsing prevents cobra from consuming flags meant for the sub-command
    DisableFlagParsing: true,
}

func init() {
    rootCmd.AddCommand(shellCmd)
    rootCmd.AddCommand(runCmd)
}

func buildRuntime(cmd *cobra.Command) (*injector.Runtime, error) {
    cwd, err := os.Getwd()
    if err != nil {
        return nil, err
    }

    m, err := manifest.Find(cwd)
    if err != nil {
        return nil, err
    }

    rt, err := resolver.ResolvePHP(m.Runtime.PHP)
    if err != nil {
        return nil, err
    }

    // Generate project-scoped ini
    iniPath, err := packs.GenerateProjectIni(m, rt)
    if err != nil {
        return nil, err
    }
    rt.PHPIniPath = iniPath

    return &injector.Runtime{
        PHPBinDir:  rt.PHPBinDir,
        PHPIniPath: iniPath,
        PHPVersion: rt.PHPVersion,
    }, nil
}

func runShell(cmd *cobra.Command, args []string) error {
    rt, err := buildRuntime(cmd)
    if err != nil {
        return err
    }

    fmt.Printf("Activating PHP %s...\n", rt.PHPVersion)
    return injector.SpawnShell(*rt)
}

func runRun(cmd *cobra.Command, args []string) error {
    if len(args) == 0 {
        return fmt.Errorf("usage: phpvm run <command> [args...]")
    }

    rt, err := buildRuntime(cmd)
    if err != nil {
        return err
    }

    return injector.RunCommand(*rt, args)
}
```

---

## Task 8: `.phpvm` Gitignore

When phpvm creates the `.phpvm/` directory in a project, it must also  
create a `.gitignore` inside it so state files are never committed:

```go
// internal/packs/project.go

func EnsureProjectDir(projectRoot string) error {
    stateDir := paths.ProjectStateDir(projectRoot)
    if err := os.MkdirAll(stateDir, 0755); err != nil {
        return err
    }

    gitignorePath := filepath.Join(stateDir, ".gitignore")
    if _, err := os.Stat(gitignorePath); os.IsNotExist(err) {
        content := "# phpvm — machine-specific state, do not commit\nstate.json\nphp.ini\n*.log\n"
        os.WriteFile(gitignorePath, []byte(content), 0644)
    }

    return nil
}
```

---

## Phase 2 Completion Checklist

- [ ] `registry` package loads bundled defaults + reads/writes `registry.json`
- [ ] `phpvm install php@8.3` downloads, verifies, and extracts a PHP pack
- [ ] Checksum verification rejects a corrupted download
- [ ] `phpvm shell` opens a shell where `php --version` returns correct version
- [ ] `phpvm run php -r "echo PHP_VERSION;"` outputs correct version
- [ ] Project `.phpvm/php.ini` is generated with correct extension paths
- [ ] `PHPRC` and `PHP_INI_SCAN_DIR` are set in injected environment
- [ ] `.phpvm/.gitignore` is auto-created
- [ ] `phpvm list` shows installed PHP versions
- [ ] All tests pass (`go test ./...`)
- [ ] No global PATH mutation occurs (verify with `echo %PATH%` in a separate terminal)

---

## Proceed to Phase 3

When all items above are checked, read `docs/agent-guides/PHASE_3.md`.
