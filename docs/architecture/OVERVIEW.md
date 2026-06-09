# Architecture Overview

> Agent instruction: Read this file completely before touching any code.  
> This is the authoritative system design document.

---

## The Core Mental Model

phpvm is a **runtime orchestration layer** that sits between your projects and your machine's PHP installations.

```
┌─────────────────────────────────────────────────────────┐
│                    Developer                            │
│              runs: phpvm up                             │
└─────────────────────────┬───────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────┐
│                  phpvm CLI (Go binary)                  │
│                                                         │
│  1. Reads runtime.yml from project root                 │
│  2. Resolves → installed runtime pack                   │
│  3. Injects scoped PATH for this session                │
│  4. Starts per-project services                         │
└──────┬──────────────────┬──────────────────┬────────────┘
       │                  │                  │
       ▼                  ▼                  ▼
┌─────────────┐  ┌──────────────┐  ┌─────────────────────┐
│ Runtime     │  │ Environment  │  │ Process Supervisor  │
│ Pack Store  │  │ Injector     │  │                     │
│             │  │              │  │ - Apache/Nginx       │
│ php/8.1/    │  │ Scoped PATH  │  │ - MySQL             │
│ php/8.2/    │  │ (no global   │  │ - Redis             │
│ php/8.3/    │  │  mutation)   │  │ - Queues            │
│ php/8.4/    │  │              │  │                     │
└─────────────┘  └──────────────┘  └─────────────────────┘
```

---

## The Five Subsystems

### 1. Manifest Reader (`internal/manifest`)

**Job:** Parse and validate `runtime.yml` from the project root.

**Input:** Raw YAML file from disk  
**Output:** Typed `Manifest` struct

**Rules:**
- Walk up directory tree from CWD until `runtime.yml` is found (like Git finding `.git/`)
- Return error with clear message if no manifest found
- Validate all fields against known versions and constraints
- Never mutate the manifest file — read-only

---

### 2. Runtime Resolver (`internal/resolver`)

**Job:** Given a `Manifest`, find the matching installed runtime pack on disk.

**Input:** `Manifest` struct  
**Output:** `ResolvedRuntime` struct (concrete paths to all binaries)

**Rules:**
- Check `%APPDATA%\phpvm\runtimes\php\{version}\` for the pack
- If pack not found → return `ErrPackNotInstalled` with install hint
- Resolve exact binary paths: `php.exe`, `php-cgi.exe`, `php.ini`
- Resolve extension directory path
- Never download automatically — only resolve what exists

---

### 3. Environment Injector (`internal/injector`)

**Job:** Activate a runtime for the current terminal session without mutating global PATH.

**Input:** `ResolvedRuntime` struct  
**Output:** Modified child process environment

**This is the hardest part on Windows. See `ENV_INJECTION.md` for full detail.**

**Rules:**
- Prepend runtime pack bin path to PATH *only* for the spawned shell/process
- Never call `setx` (that would be permanent/global)
- Use `os.Setenv` scoped to the current process and its children
- On `phpvm shell` — spawn a new shell with injected environment
- On `phpvm run <cmd>` — exec the command with injected environment

---

### 4. Runtime Pack Manager (`internal/packs` + `internal/downloader`)

**Job:** Download, verify, and install PHP runtime packs.

**Input:** PHP version string (e.g. `"8.3"`)  
**Output:** Installed pack at `%APPDATA%\phpvm\runtimes\php\8.3\`

**Rules:**
- Download from official Windows PHP builds: `https://windows.php.net/downloads/`
- Verify SHA256 checksum before extracting
- Extract to versioned, immutable directory
- Never overwrite an existing pack — delete first if reinstalling
- Pack directory is read-only after install (set file attributes)
- Store pack metadata in `pack.json` inside the pack directory

---

### 5. Process Supervisor (`internal/supervisor`)

**Job:** Start, stop, and monitor per-project services.

**Input:** `Manifest` (which services are needed), `ResolvedRuntime`  
**Output:** Running processes with PIDs tracked in project state file

**Rules:**
- Each project gets its own port allocation (stored in `.phpvm/state.json`)
- Supervisor state stored in `%APPDATA%\phpvm\state\{project-hash}\`
- On `phpvm up` — start all declared services
- On `phpvm down` — gracefully stop all project services
- On `phpvm status` — report running/stopped state of each service
- Never share ports between projects

---

## Data Flow: `phpvm up`

```
phpvm up
    │
    ├─ 1. Find runtime.yml (walk up from CWD)
    │
    ├─ 2. Parse + validate manifest
    │       → Manifest{ PHP: "8.3", MySQL: "8", Node: "20" }
    │
    ├─ 3. Resolve runtime packs
    │       → Check: %APPDATA%\phpvm\runtimes\php\8.3\  ✓ exists
    │       → Check: %APPDATA%\phpvm\runtimes\mysql\8\  ✗ missing
    │       → Error: "MySQL 8 not installed. Run: phpvm install mysql@8"
    │
    ├─ 4. (if all packs present) Build injected environment
    │       → PATH = C:\Users\...\phpvm\runtimes\php\8.3\bin;%PATH%
    │
    ├─ 5. Start process supervisor for this project
    │       → Start Apache on port 8083 (auto-allocated)
    │       → Start MySQL on port 3383 (auto-allocated)
    │       → Register reverse proxy: myapp.local → localhost:8083
    │
    └─ 6. Print status summary + active URLs
```

---

## State Management

phpvm maintains two kinds of state:

### Global State (`%APPDATA%\phpvm\`)
```
%APPDATA%\phpvm\
├── runtimes/           ← installed runtime packs (immutable)
│   ├── php/
│   │   ├── 8.1/
│   │   ├── 8.2/
│   │   └── 8.3/
│   ├── mysql/
│   └── node/
├── state/              ← per-project runtime state
│   └── {project-hash}/
│       ├── state.json  ← PIDs, ports, active services
│       └── logs/
├── registry.json       ← known downloadable versions + URLs
└── config.json         ← global phpvm preferences
```

### Project State (`.phpvm/` in project root)
```
.phpvm/
├── state.json          ← allocated ports, last-used versions
└── .gitignore          ← auto-generated, ignores state.json
```

`runtime.yml` → committed to Git  
`.phpvm/state.json` → gitignored (machine-specific)

---

## Error Handling Philosophy

Every error must:
1. State **what** went wrong (specific, not generic)
2. State **why** it went wrong (root cause)
3. Tell the developer **what to do next** (actionable)

```
Bad:  "Error: pack not found"
Good: "PHP 8.3 runtime pack is not installed.
       Run: phpvm install php@8.3"

Bad:  "Error: port in use"
Good: "Port 3306 is already in use by another process (PID 1234).
       phpvm has allocated port 3383 for this project instead."
```

---

## Key Design Constraints

| Constraint | Reason |
|---|---|
| Single binary distribution | Zero install friction for Windows devs |
| No global PATH mutation | Other projects must not be affected |
| Immutable runtime packs | Deterministic, cacheable, shareable |
| Manifest is source of truth | Machine state is always reconstructable |
| Project hash for state keys | Supports moving/renaming project folders |
| Graceful degradation | Missing optional services warn, don't block |
