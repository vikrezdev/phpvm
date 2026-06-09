# phpvm — PHP Version Manager for Windows

> "Git for local PHP runtimes."

phpvm is an open-source, Windows-first runtime orchestration tool that gives every PHP project its own isolated environment — the right PHP version, extensions, and services — without touching global machine state.

---

## The Problem It Solves

XAMPP assumes one machine = one PHP environment.  
Modern developers work across multiple projects with conflicting requirements.

| Project | Needs |
|---|---|
| Laravel 8 | PHP 8.1 |
| Laravel 11 | PHP 8.3+ |
| Legacy WordPress | PHP 7.4 |
| Experimental | PHP 8.4 |

Switching manually means: broken configs, DLL conflicts, Apache crashes, duplicated installs, and wasted hours.

phpvm eliminates this entirely.

---

## How It Works (30-second version)

1. Drop a `runtime.yml` in your project root
2. Run `phpvm up`
3. The correct PHP version, extensions, and services activate — **scoped only to that project** — without mutating your machine globally

---

## Core Concepts

| Concept | What it means |
|---|---|
| **Runtime Pack** | An immutable, isolated folder containing a specific PHP version + its extensions |
| **Runtime Manifest** | A `runtime.yml` file in the project root declaring what the project needs |
| **Environment Injection** | Temporarily scoping the correct PATH to the active terminal session only |
| **Process Supervisor** | A lightweight daemon managing per-project Apache/Nginx, MySQL, queues |

---

## Agent Navigation Guide

If you are an AI agent working on this codebase, read files in this order:

```
1. README.md                          ← you are here
2. docs/architecture/OVERVIEW.md      ← system architecture + data flow
3. docs/architecture/RUNTIME_PACKS.md ← immutable runtime pack design
4. docs/architecture/ENV_INJECTION.md ← how PATH scoping works on Windows
5. docs/specs/MANIFEST_SPEC.md        ← runtime.yml format + validation rules
6. docs/specs/CLI_SPEC.md             ← all CLI commands, flags, behavior
7. docs/agent-guides/PHASE_1.md       ← what to build first
8. docs/agent-guides/PHASE_2.md       ← core engine implementation
9. docs/agent-guides/PHASE_3.md       ← CLI implementation
10. docs/agent-guides/PHASE_4.md      ← process supervisor
```

---

## Repository Structure (Target)

```
phpvm/
├── README.md
├── runtime.yml.example
├── go.mod
├── go.sum
├── main.go
├── cmd/                        ← CLI command handlers (Cobra)
│   ├── root.go
│   ├── up.go
│   ├── use.go
│   ├── install.go
│   ├── init.go
│   ├── snapshot.go
│   └── status.go
├── internal/
│   ├── manifest/               ← runtime.yml parsing + validation
│   ├── resolver/               ← matches manifest → installed runtime pack
│   ├── injector/               ← scoped PATH injection (Windows)
│   ├── downloader/             ← fetches PHP builds from registry
│   ├── packs/                  ← runtime pack management
│   ├── supervisor/             ← process lifecycle (Apache, MySQL, etc.)
│   └── proxy/                  ← reverse proxy for .local domains
├── registry/                   ← known PHP versions + download URLs
├── docs/
│   ├── architecture/
│   ├── specs/
│   └── agent-guides/
└── testdata/
```

---

## Tech Stack

| Layer | Choice | Reason |
|---|---|---|
| Core language | Go | Single binary, fast CLI, excellent process management, Windows support |
| CLI framework | Cobra + Viper | Industry standard for Go CLIs |
| Process management | os/exec + custom supervisor | Lightweight, no daemon overhead |
| Config format | YAML | Familiar to PHP devs (docker-compose, Laravel) |
| Distribution | Single `.exe` + install script | Zero-friction for Windows devs |

---

## Guiding Principles

1. **No global mutation** — phpvm never permanently changes your system PATH or overwrites global configs
2. **Immutable runtime packs** — installed PHP versions are never modified after install
3. **Project-scoped** — every setting, every service, every port is tied to a project
4. **Explicit over magic** — runtime.yml is always the source of truth
5. **Fast** — `phpvm up` should take under 2 seconds on a warm cache
6. **Windows-first** — solve the hardest platform properly; don't paper over it

---

## Status

🔴 Pre-development — architecture phase
