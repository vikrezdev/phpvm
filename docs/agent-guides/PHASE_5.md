# Phase 5 — Open Source Launch

> Agent instruction: Do not start this phase until all Phase 4 checklist items are complete.  
> This phase prepares phpvm for public release as a polished open-source tool.  
> Estimated effort: 3–5 days of focused work.

---

## Goal

By the end of Phase 5, phpvm is publicly released:
- Single-command Windows installer
- GitHub releases with pre-built binaries
- Clean public README with GIF demo
- GitHub Actions CI/CD pipeline
- Registry hosted on GitHub and kept up to date

---

## Task 1: Build System (`Makefile`)

```makefile
# Makefile

BINARY_NAME=phpvm
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -s -w"

.PHONY: build build-windows test lint clean release

build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

build-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME).exe .

test:
	go test ./... -v -race -coverprofile=coverage.out

test-short:
	go test ./... -short

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME).exe coverage.out

release: clean test build-windows
	mkdir -p dist
	cp $(BINARY_NAME).exe dist/
	cd dist && sha256sum $(BINARY_NAME).exe > $(BINARY_NAME).exe.sha256

install: build-windows
	cp $(BINARY_NAME).exe $(USERPROFILE)/bin/$(BINARY_NAME).exe
```

---

## Task 2: Version Embedding (`main.go`)

```go
// main.go

package main

import "github.com/yourname/phpvm/cmd"

// These are set at build time via ldflags
var (
    Version   = "dev"
    BuildTime = "unknown"
)

func main() {
    cmd.SetVersion(Version, BuildTime)
    cmd.Execute()
}
```

```go
// cmd/version.go

package cmd

import (
    "fmt"
    "runtime"

    "github.com/spf13/cobra"
)

var (
    version   = "dev"
    buildTime = "unknown"
)

func SetVersion(v, bt string) {
    version = v
    buildTime = bt
}

var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Show phpvm version",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Printf("phpvm %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
        fmt.Printf("Build: %s\n", buildTime)
    },
}
```

---

## Task 3: Windows Installer Script (`install.ps1`)

This is the one-liner install script. Developers run:

```powershell
irm https://raw.githubusercontent.com/yourname/phpvm/main/install.ps1 | iex
```

```powershell
# install.ps1
# phpvm Windows installer
# Usage: irm https://raw.githubusercontent.com/yourname/phpvm/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

$repo = "yourname/phpvm"
$binary = "phpvm.exe"

Write-Host "phpvm installer" -ForegroundColor Cyan
Write-Host "===============" -ForegroundColor Cyan

# Detect architecture
$arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "386" }

# Get latest release from GitHub API
Write-Host "Fetching latest release..."
$release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/latest"
$version = $release.tag_name

# Find the Windows binary asset
$asset = $release.assets | Where-Object { $_.name -like "*windows*$arch*" } | Select-Object -First 1
if (-not $asset) {
    Write-Error "No Windows binary found in release $version"
    exit 1
}

# Download directory
$installDir = "$env:USERPROFILE\.phpvm\bin"
New-Item -ItemType Directory -Force -Path $installDir | Out-Null

$dest = "$installDir\$binary"

Write-Host "Downloading phpvm $version..."
Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $dest

# Verify checksum if available
$checksumAsset = $release.assets | Where-Object { $_.name -like "*windows*$arch*.sha256" } | Select-Object -First 1
if ($checksumAsset) {
    Write-Host "Verifying checksum..."
    $expectedFile = "$installDir\phpvm.exe.sha256"
    Invoke-WebRequest -Uri $checksumAsset.browser_download_url -OutFile $expectedFile
    $expected = (Get-Content $expectedFile).Split(" ")[0].ToLower()
    $actual = (Get-FileHash -Path $dest -Algorithm SHA256).Hash.ToLower()
    if ($expected -ne $actual) {
        Remove-Item $dest
        Write-Error "Checksum verification failed. Download may be corrupted."
        exit 1
    }
    Remove-Item $expectedFile
    Write-Host "Checksum verified." -ForegroundColor Green
}

# Add to PATH if not already there
$userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($userPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable(
        "PATH",
        "$installDir;$userPath",
        "User"
    )
    Write-Host "Added $installDir to PATH"
    Write-Host "Restart your terminal to use phpvm." -ForegroundColor Yellow
}

Write-Host ""
Write-Host "phpvm $version installed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Get started:"
Write-Host "  cd your-project"
Write-Host "  phpvm init"
Write-Host "  phpvm install"
Write-Host "  phpvm up"
```

---

## Task 4: GitHub Actions CI/CD (`.github/workflows/`)

### `.github/workflows/ci.yml`

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    runs-on: windows-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true

      - name: Run tests
        run: go test ./... -v -race

      - name: Build
        run: go build -o phpvm.exe .

      - name: Smoke test
        run: ./phpvm.exe version
```

### `.github/workflows/release.yml`

```yaml
name: Release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  release:
    runs-on: windows-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true

      - name: Run tests
        run: go test ./...

      - name: Build Windows binary
        run: |
          $version = "${{ github.ref_name }}"
          $buildTime = (Get-Date -Format "yyyy-MM-ddTHH:mm:ssZ")
          go build -ldflags "-X main.Version=$version -X main.BuildTime=$buildTime -s -w" -o phpvm.exe .

      - name: Compute SHA256
        run: |
          $hash = (Get-FileHash phpvm.exe -Algorithm SHA256).Hash.ToLower()
          "$hash  phpvm.exe" | Out-File phpvm.exe.sha256 -Encoding ASCII

      - name: Create GitHub Release
        uses: softprops/action-gh-release@v2
        with:
          files: |
            phpvm.exe
            phpvm.exe.sha256
          generate_release_notes: true
          draft: false
          prerelease: ${{ contains(github.ref_name, '-') }}
```

---

## Task 5: Registry Updater Script (`scripts/update-registry.go`)

This script scrapes the PHP Windows downloads page and updates `registry/registry.json`.  
Run it manually before each release to ensure the registry is current.

```go
// scripts/update-registry/main.go

package main

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "regexp"
    "strings"
    "time"
)

// This script fetches the latest PHP Windows builds and updates registry.json.
// Run: go run scripts/update-registry/main.go

const phpWindowsReleasesURL = "https://windows.php.net/downloads/releases/"

func main() {
    fmt.Println("Updating PHP Windows registry...")

    builds, err := fetchPHPBuilds()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    // Load existing registry
    data, _ := os.ReadFile("registry/registry.json")
    var reg map[string]interface{}
    json.Unmarshal(data, &reg)

    // TODO: full implementation would:
    // 1. Parse the downloads page HTML for NTS x64 zip files
    // 2. Download each zip to compute the real SHA256
    // 3. Update registry.json with real checksums
    // 4. Write back to registry/registry.json

    fmt.Printf("Found %d PHP builds\n", len(builds))
    fmt.Println("Update registry/registry.json with real SHA256 checksums before release.")
}

func fetchPHPBuilds() ([]string, error) {
    resp, err := http.Get(phpWindowsReleasesURL)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    // Find NTS x64 zip links
    re := regexp.MustCompile(`php-(\d+\.\d+\.\d+)-nts-Win32-[a-z0-9]+-x64\.zip`)
    matches := re.FindAllString(string(body), -1)

    return matches, nil
}
```

---

## Task 6: Public README (Final Version)

The public README is the first thing developers see on GitHub.  
It must be compelling, concise, and technically accurate.

```markdown
# phpvm — PHP Version Manager for Windows

> Switch PHP versions per-project. No XAMPP conflicts. No broken environments.

[![CI](https://github.com/yourname/phpvm/actions/workflows/ci.yml/badge.svg)](...)
[![Release](https://img.shields.io/github/v/release/yourname/phpvm)](...)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## The Problem

You're working on three PHP projects simultaneously:

| Project          | Requires  |
|------------------|-----------|
| Legacy WordPress | PHP 7.4   |
| Client Laravel 8 | PHP 8.1   |
| New Laravel 11   | PHP 8.3   |

With XAMPP, switching PHP versions means editing configs, swapping DLLs,
and restarting Apache. One wrong move and everything breaks.

**phpvm solves this.** Each project declares the PHP version it needs,
and phpvm activates the right one automatically — scoped to that project,
without touching the rest of your machine.

---

## Install

```powershell
irm https://raw.githubusercontent.com/yourname/phpvm/main/install.ps1 | iex
```

Requires: Windows 10/11 x64, PowerShell 5+

---

## Quick Start

```powershell
# In your project directory
phpvm init          # creates runtime.yml
phpvm install       # installs declared PHP version
phpvm up            # activates environment + opens shell

# Now php points to the version your project needs
php --version       # PHP 8.3.14
composer install    # uses same PHP 8.3
php artisan serve   # correct version, every time
```

---

## How It Works

Drop a `runtime.yml` in your project:

```yaml
phpvm: "1"

runtime:
  php: "8.3"

database:
  engine: mysql
  version: "8"

server:
  engine: nginx
```

phpvm reads this file, activates the correct PHP runtime in your terminal session,
and starts per-project services on auto-allocated ports.

**Nothing is modified globally.** Close the shell — everything goes back to normal.

---

## Commands

| Command | What it does |
|---|---|
| `phpvm init` | Generate runtime.yml for current project |
| `phpvm install` | Install all runtimes declared in runtime.yml |
| `phpvm install php@8.3` | Install a specific PHP version |
| `phpvm up` | Start environment + activated shell |
| `phpvm down` | Stop all project services |
| `phpvm shell` | Open activated shell (no services) |
| `phpvm run php artisan migrate` | Run one command in project environment |
| `phpvm use 8.3` | Switch PHP version in runtime.yml |
| `phpvm list` | List installed PHP versions |
| `phpvm status` | Show running services and ports |
| `phpvm doctor` | Diagnose issues |
| `phpvm snapshot` | Save reproducible environment snapshot |

---

## Why Not Docker?

Docker solves isolation correctly, but for local PHP development it is:
- Slow (especially filesystem on Windows)
- Complex to configure
- Overkill for most projects

phpvm gives you **container-like isolation with native performance**.

## Why Not Laragon?

Laragon is a great tool, but it manages machine-global state.
phpvm is **per-project** — each project has its own runtime, its own ports, its own services.

---

## License

MIT — see [LICENSE](LICENSE)
```

---

## Task 7: `runtime.yml.example`

Include in the repo root as a reference:

```yaml
# runtime.yml.example
# Copy this to your project root as runtime.yml and customize.
# Docs: https://github.com/yourname/phpvm/blob/main/docs/specs/MANIFEST_SPEC.md

phpvm: "1"

runtime:
  php: "8.3"           # PHP version (required)
  node: "20"           # Node.js version (optional)
  composer: "2"        # Composer version (optional)

database:
  engine: mysql        # mysql | mariadb | sqlite | none
  version: "8"

extensions:            # PHP extensions to enable
  - redis
  - imagick
  - intl

server:
  engine: nginx        # nginx | apache | none
  port: 8080           # optional — auto-allocated if omitted
  root: public         # document root relative to project

environment:           # extra env vars for this project
  APP_ENV: local
  APP_DEBUG: "true"

project:
  name: my-app
  domain: myapp.local  # requires hosts file entry (phpvm manages this)
```

---

## Phase 5 Completion Checklist

- [ ] `make build-windows` produces a single `phpvm.exe`
- [ ] Version and build time embedded in binary
- [ ] `install.ps1` installs and adds to PATH with one command
- [ ] SHA256 checksum generated for every release binary
- [ ] GitHub Actions CI runs tests on every PR
- [ ] GitHub Actions Release publishes binary on every tag push
- [ ] Registry `registry.json` has real SHA256 checksums (not placeholders)
- [ ] Public README is clear, concise, and accurate
- [ ] `runtime.yml.example` is in repo root
- [ ] `LICENSE` file (MIT) is in repo root
- [ ] `CONTRIBUTING.md` explains how to add a new PHP version to the registry
- [ ] `docs/` is complete and linked from README
- [ ] First release tagged: `git tag v0.1.0 && git push --tags`

---

## Post-Launch

After publishing:

1. Post on r/PHP, r/webdev, and r/golang — explain what makes it different
2. Submit to https://awesome-go.com under "DevOps Tools"
3. File issues for planned Phase 6 features (Xdebug integration, VS Code extension, WSL2 support)
4. Monitor GitHub issues — the most common pain points from real users will guide v0.2

**The positioning when talking about phpvm:**  
*Not "a XAMPP alternative." Not "another local server."*  
*"Version-controlled local PHP runtimes."*

That framing is what makes it interesting to the people who need it most.
