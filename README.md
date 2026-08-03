# phpvm — PHP Version Manager for Windows

> "Git for local PHP runtimes."

`phpvm` is an open-source, Windows-first runtime orchestration tool that gives every PHP project its own isolated environment — the exact PHP version, extensions, web server (Nginx or PHP built-in), and database (MySQL) — without touching global machine state.

---

## The Problem It Solves

XAMPP assumes one machine = one PHP environment. Modern developers work across multiple projects with conflicting requirements:

| Project | Needs |
|---|---|
| Laravel 8 | PHP 8.1 |
| Laravel 11 | PHP 8.3+ |
| Legacy WordPress | PHP 7.4 |
| Experimental | PHP 8.4 |

Switching manually means broken configs, DLL conflicts, web server crashes, duplicated installs, and wasted hours. `phpvm` eliminates this entirely.

---

## Quick Start (30 Seconds)

### 1. Install `phpvm`
```powershell
irm https://raw.githubusercontent.com/Vikrez22/phpvm/main/install.ps1 | iex
```

### 2. Initialize your project
```powershell
cd C:\my-project
phpvm init
```

### 3. Install required runtimes & start environment
```powershell
phpvm install
phpvm up
```

The correct PHP version, enabled extensions, Nginx web server, and MySQL database activate — **scoped only to that project** — without mutating your global system PATH.

---

## Command Reference

| Command | Description |
|---|---|
| `phpvm init` | Generate a `runtime.yml` manifest in the current directory |
| `phpvm install [pack]` | Install a runtime pack (`php@8.3`, `nginx@1.30`, `mysql@8`) or all manifest requirements |
| `phpvm up` | Start project web/database services & inject environment into shell |
| `phpvm status` | Show PIDs, allocated ports, database connection details, and health |
| `phpvm logs [service]` | View live log output for `web`, `mysql`, `nginx`, or `php-cgi` |
| `phpvm down [--all]` | Stop running project services (or all projects using `--all`) |
| `phpvm run <cmd>` | Execute a command using the project's isolated PHP runtime |
| `phpvm shell` | Launch an interactive PowerShell session scoped to the project PHP |
| `phpvm use <version>` | Switch local terminal session to a specific installed PHP version |
| `phpvm list [--available]` | List installed (or available upstream) PHP and service packs |
| `phpvm uninstall <pack>` | Remove an installed runtime or service pack |
| `phpvm snapshot <name>` | Backup project runtime state to a `.tar.gz` archive |
| `phpvm restore <name>` | Restore project runtime state from a backup archive |
| `phpvm doctor` | Diagnose environment health, VC++ redistributables, & PATH conflicts |
| `phpvm gui` | Launch the desktop Web Dashboard and System Tray companion |
| `phpvm update` | Self-update `phpvm` binary and download fresh upstream registry metadata |

---

## Core Concepts

| Concept | What it means |
|---|---|
| **Runtime Pack** | An immutable, isolated folder containing a specific PHP version + extensions (`%APPDATA%\phpvm\runtimes`) |
| **Runtime Manifest** | A `runtime.yml` file in the project root declaring project dependencies |
| **Environment Injection** | Temporarily scoping `PATH` and `PHP_INI_SCAN_DIR` to the active shell session only |
| **Process Supervisor** | Lightweight manager supervising per-project Nginx, PHP-CGI, and MySQL processes |

---

## Repository Structure

```
phpvm/
├── cmd/                        ← Cobra CLI command handlers (up, down, status, logs, etc.)
├── internal/
│   ├── manifest/               ← runtime.yml parsing + validation
│   ├── resolver/               ← Matches manifest → installed runtime packs
│   ├── injector/               ← Scoped PATH injection for Windows sessions
│   ├── downloader/             ← Fetches PHP/Nginx/MySQL builds with SHA256/MD5 validation
│   ├── packs/                  ← Runtime & service pack management
│   ├── supervisor/             ← Process supervision (Nginx, PHP-CGI, MySQL)
│   ├── state/                  ← Per-project state (.phpvm/state.json, port allocation)
│   ├── ini/                    ← Scoped php.ini generation
│   └── paths/                  ← Standardized directory paths (%APPDATA%\phpvm)
├── registry/                   ← Downstream registry index & URLs
├── install.ps1                 ← One-line PowerShell installation script
└── .github/workflows/          ← CI/CD automated release pipeline
```

---

## Guiding Principles

1. **No global mutation** — `phpvm` never permanently changes your system PATH or overwrites global configs
2. **Immutable runtime packs** — installed PHP versions are never modified after installation
3. **Project-scoped** — every setting, every service, every port is tied to a project
4. **Explicit over magic** — `runtime.yml` is always the source of truth
5. **Fast** — `phpvm up` starts services under 2 seconds on a warm cache
6. **Windows-first** — built natively for Windows environment isolation

---

## Status

🟢 **Phase 5 — Packaging & Release Distribution** (Core engine, CLI surface, Nginx/PHP-CGI/MySQL supervision, and health diagnostics complete).
