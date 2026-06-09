# CLI Specification

> Agent instruction: This document defines every CLI command phpvm exposes.  
> Implement commands in the order listed in Phase 3 of the agent guides.  
> Use the Cobra library for all command definitions.

---

## Design Principles

- Commands are **verbs** that describe what the developer wants to do
- Output is **human-readable by default**, JSON-serializable with `--json` flag
- Every destructive action requires confirmation (or `--yes` to skip)
- All errors go to stderr; all output goes to stdout
- Exit codes: `0` = success, `1` = general error, `2` = config/manifest error, `3` = runtime not installed

---

## Command Overview

```
phpvm
├── init              Create a runtime.yml in the current directory
├── up                Start the project environment
├── down              Stop the project environment
├── shell             Open a new shell with the project runtime activated
├── run <cmd>         Run a command in the project environment
├── status            Show environment status
├── install           Install a runtime pack
├── uninstall         Remove a runtime pack
├── use               Switch PHP version for current project
├── list              List installed runtimes or available versions
├── update            Update the phpvm runtime registry
├── snapshot          Save a snapshot of the current environment
├── restore           Restore environment from a snapshot
├── doctor            Diagnose common issues
└── version           Show phpvm version
```

---

## `phpvm init`

**Purpose:** Generate a `runtime.yml` in the current project directory.

```
USAGE:
  phpvm init [flags]

FLAGS:
  --php string       PHP version (default: latest stable)
  --mysql string     MySQL version (optional)
  --nginx            Use Nginx as server (default)
  --apache           Use Apache as server
  --yes              Skip interactive prompts, use defaults

BEHAVIOR:
  1. If runtime.yml already exists: ask to overwrite (--yes skips)
  2. Detect project type from composer.json (Laravel, Symfony, WordPress, etc.)
  3. Suggest sensible defaults based on project type
  4. Write runtime.yml to CWD

EXAMPLE OUTPUT:
  $ phpvm init

  Detected: Laravel 11 project

  ? PHP version: 8.3
  ? Database engine: mysql
  ? MySQL version: 8
  ? Web server: nginx
  ? Extensions: redis, imagick (detected from composer.json)

  ✓ Created runtime.yml
  Next: run 'phpvm install' then 'phpvm up'

ERROR CASES:
  - Not in a directory with composer.json or index.php: warn but proceed
  - runtime.yml exists: prompt before overwrite
```

---

## `phpvm up`

**Purpose:** Start the full project environment (services + injection).

```
USAGE:
  phpvm up [flags]

FLAGS:
  --no-server        Skip starting web server
  --no-db            Skip starting database
  --shell            Open an activated shell after starting services (default: true)

BEHAVIOR:
  1. Find runtime.yml (walk up from CWD)
  2. Parse and validate manifest
  3. Resolve all runtime packs — if any missing, list them and exit with hint
  4. Generate project-scoped php.ini in .phpvm/
  5. Allocate ports if needed, save to .phpvm/state.json
  6. Start web server (per-project)
  7. Start database (per-project)
  8. Start other declared services
  9. Print status summary
  10. Open activated shell

EXAMPLE OUTPUT:
  $ phpvm up

  phpvm — starting environment for my-laravel-app

  ✓ PHP 8.3.14 (NTS x64)
  ✓ MySQL 8.0.36 → port 3383
  ✓ Nginx → http://localhost:8080
  ✓ Domain → http://myapp.local
  ✓ Environment injected

  php --version    PHP 8.3.14 (cli)
  composer         2.8.1

  Type 'exit' to stop the environment.

ERROR CASES:
  - runtime.yml not found: "No runtime.yml found. Run: phpvm init"
  - Pack not installed: "PHP 8.3 is not installed. Run: phpvm install php@8.3"
  - Port in use: auto-allocate alternative, warn user
```

---

## `phpvm down`

**Purpose:** Stop all services for the current project.

```
USAGE:
  phpvm down [flags]

FLAGS:
  --all              Stop all running phpvm environments (all projects)

BEHAVIOR:
  1. Find runtime.yml for current project
  2. Look up running PIDs from state file
  3. Gracefully stop each service (SIGTERM, wait 5s, SIGKILL)
  4. Clean up PID files
  5. Report what was stopped

EXAMPLE OUTPUT:
  $ phpvm down

  Stopping my-laravel-app environment...
  ✓ Nginx stopped
  ✓ MySQL stopped
  Done.
```

---

## `phpvm shell`

**Purpose:** Open a new shell with the project runtime activated (no services).

```
USAGE:
  phpvm shell [flags]

FLAGS:
  --cmd              Force cmd.exe as shell
  --powershell       Force PowerShell as shell

BEHAVIOR:
  1. Find and validate runtime.yml
  2. Resolve runtime packs
  3. Build injected environment (see ENV_INJECTION.md)
  4. Spawn shell with modified environment
  5. Shell prompt optionally shows active version

EXAMPLE OUTPUT:
  $ phpvm shell

  Activating PHP 8.3 for my-laravel-app...
  (phpvm: php8.3) C:\projects\my-laravel-app>
```

---

## `phpvm run <cmd>`

**Purpose:** Run a single command in the project environment.

```
USAGE:
  phpvm run <command> [args...]

EXAMPLES:
  phpvm run php artisan migrate
  phpvm run composer install
  phpvm run php --version
  phpvm run php -r "echo PHP_VERSION;"

BEHAVIOR:
  1. Find and validate runtime.yml
  2. Resolve runtime packs
  3. Build injected environment
  4. exec() the command with injected env
  5. Pipe all stdin/stdout/stderr through
  6. Exit with the command's exit code

NOTE:
  All arguments after 'run' are passed verbatim to the command.
  phpvm does not interpret them.
```

---

## `phpvm install`

**Purpose:** Download and install a runtime pack.

```
USAGE:
  phpvm install [runtime@version] [flags]

  If no argument given, installs all runtimes declared in runtime.yml.

FLAGS:
  --arch string      Architecture: x64 (default), x86

EXAMPLES:
  phpvm install               # install everything in runtime.yml
  phpvm install php@8.3       # install PHP 8.3 (latest patch)
  phpvm install php@8.3.14    # install exact version
  phpvm install mysql@8       # install MySQL 8
  phpvm install node@20       # install Node 20 LTS

EXAMPLE OUTPUT:
  $ phpvm install php@8.3

  Installing PHP 8.3.14 (NTS x64)...
  Downloading [████████████████████] 32MB/32MB
  Verifying checksum... ✓
  Extracting...
  Generating php.ini...
  ✓ PHP 8.3.14 installed

  Run 'phpvm up' to start your environment.

ERROR CASES:
  - Version not in registry: "PHP 8.5 is not available. Run: phpvm list php"
  - Already installed: "PHP 8.3.14 is already installed. Use --force to reinstall."
  - Disk space insufficient: show required vs available
  - Checksum mismatch: "Download corrupted. Please try again."
```

---

## `phpvm uninstall`

**Purpose:** Remove an installed runtime pack.

```
USAGE:
  phpvm uninstall <runtime@version> [flags]

FLAGS:
  --yes              Skip confirmation prompt

EXAMPLE:
  phpvm uninstall php@8.1

  This will remove PHP 8.1 (2 projects use this version).
  Are you sure? [y/N]

ERROR CASES:
  - Version not installed: warn and exit cleanly
```

---

## `phpvm use`

**Purpose:** Update the PHP version in the current project's runtime.yml.

```
USAGE:
  phpvm use <version>

EXAMPLES:
  phpvm use 8.3
  phpvm use 8.4

BEHAVIOR:
  1. Read existing runtime.yml
  2. Update runtime.php to new version
  3. Write back to file
  4. If new version not installed: prompt to install

EXAMPLE OUTPUT:
  $ phpvm use 8.3

  Updated runtime.yml: PHP 8.1 → 8.3
  PHP 8.3 is not installed. Install now? [Y/n]
```

---

## `phpvm list`

**Purpose:** List installed runtimes or available versions.

```
USAGE:
  phpvm list [runtime] [flags]

FLAGS:
  --available        Show versions available for download
  --installed        Show only installed versions (default)

EXAMPLES:
  phpvm list               # list all installed runtimes
  phpvm list php           # list installed PHP versions
  phpvm list php --available  # list downloadable PHP versions

EXAMPLE OUTPUT:
  $ phpvm list php

  Installed PHP versions:
    8.3.14   NTS x64   (active in 2 projects)
    8.2.26   NTS x64
    8.1.31   NTS x64   ⚠ EOL
```

---

## `phpvm status`

**Purpose:** Show what's currently running.

```
USAGE:
  phpvm status [flags]

FLAGS:
  --all              Show status for all projects, not just current

EXAMPLE OUTPUT:
  $ phpvm status

  Project: my-laravel-app
  Runtime: PHP 8.3.14

  Services:
  ● Nginx        running   http://localhost:8080  (PID 12345)
  ● MySQL 8      running   localhost:3383         (PID 12346)
  ○ Redis        stopped

  Domain: http://myapp.local
```

---

## `phpvm snapshot`

**Purpose:** Save the current environment state for reproducibility.

```
USAGE:
  phpvm snapshot [name] [flags]

FLAGS:
  --export           Export snapshot as a shareable file

EXAMPLES:
  phpvm snapshot
  phpvm snapshot pre-upgrade
  phpvm snapshot --export > environment.phpvm-snapshot

BEHAVIOR:
  Saves exact versions (not ranges) to .phpvm/snapshots/{name}.yml
  Including: exact PHP patch version, extension states, composer version

EXAMPLE OUTPUT:
  $ phpvm snapshot pre-upgrade

  ✓ Snapshot saved: .phpvm/snapshots/pre-upgrade.yml
    PHP: 8.3.14
    MySQL: 8.0.36
    Composer: 2.8.1
    Extensions: redis, imagick, intl
```

---

## `phpvm doctor`

**Purpose:** Diagnose common issues with the phpvm installation and environment.

```
USAGE:
  phpvm doctor

CHECKS:
  ✓ phpvm binary is up to date
  ✓ %APPDATA%\phpvm directory exists and is writable
  ✓ PHP 8.3 pack is valid (checksum verified)
  ✗ PHP 8.1 pack may be corrupted (checksum mismatch)
      Fix: phpvm install php@8.1 --force
  ✓ No PATH conflicts detected
  ⚠ Windows Defender may slow phpvm down
      Fix: Add %APPDATA%\phpvm to Windows Defender exclusions

EXIT CODES:
  0 = all checks passed
  1 = warnings only
  2 = errors found
```

---

## `phpvm version`

```
USAGE:
  phpvm version

OUTPUT:
  phpvm 0.1.0 (windows/amd64)
  Build: 2025-01-15T10:00:00Z
  Commit: abc1234
```

---

## Global Flags (all commands)

```
--json         Output as JSON instead of human-readable text
--quiet        Suppress all non-error output
--verbose      Show detailed debug output
--no-color     Disable color output
--help         Show help for any command
```

---

## Exit Codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | General error |
| 2 | Manifest error (invalid runtime.yml) |
| 3 | Runtime not installed |
| 4 | Service failed to start |
| 5 | Permission error |
| 130 | Interrupted (Ctrl+C) |
