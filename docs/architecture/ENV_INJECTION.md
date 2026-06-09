# Environment Injection on Windows

> Agent instruction: This is the most Windows-specific and technically sensitive  
> part of phpvm. Read every section carefully before implementing the injector.

---

## The Problem

When a developer runs `phpvm up`, phpvm must make `php`, `composer`, and other  
runtime binaries available in the developer's terminal — **but only for that project**.

The naive approach is to permanently modify PATH:
```
setx PATH "C:\phpvm\runtimes\php\8.3\bin;%PATH%"
```

**This is wrong.** `setx` permanently modifies the user's registry-level PATH.  
If the developer has two terminals open — one for a PHP 8.1 project and one for 8.3 —  
they would conflict.

phpvm must scope the runtime to the **current process tree only**.

---

## Windows PATH Scoping: How It Works

Windows processes inherit environment variables from their parent process.

If phpvm spawns a new shell (or patches the current one) with a modified `PATH`,  
that modified PATH exists only in that shell and its children.  
Closing the shell destroys the modification.  
Other terminals are never affected.

This is exactly how `nvm use` and `pyenv shell` work.

---

## Two Injection Modes

phpvm supports two injection strategies depending on context:

### Mode 1: Shell Spawn (`phpvm shell`)

phpvm spawns a **new shell process** with the injected environment.

```
phpvm shell
    │
    ├─ Build modified ENV:
    │    PATH = C:\Users\Victor\AppData\Roaming\phpvm\runtimes\php\8.3\bin
    │          + C:\Users\Victor\AppData\Roaming\phpvm\runtimes\node\20\bin
    │          + {original PATH}
    │
    ├─ Set PHPVM_ACTIVE=1
    ├─ Set PHPVM_PHP_VERSION=8.3
    ├─ Set PHPVM_PROJECT={project-hash}
    │
    └─ exec: cmd.exe /K  (or powershell.exe, or Windows Terminal)
             with modified ENV block
```

The developer now has a shell where `php --version` returns 8.3.  
Closing it returns to normal.

### Mode 2: Single Command (`phpvm run <cmd>`)

phpvm runs **one command** with the injected environment, then exits.

```
phpvm run php artisan migrate
    │
    ├─ Build same modified ENV
    └─ exec: php artisan migrate
             with injected ENV
             stdout/stderr piped through
```

---

## Implementation in Go

```go
// internal/injector/injector.go

package injector

import (
    "os"
    "os/exec"
    "path/filepath"
    "strings"
)

type Runtime struct {
    PHPBinDir  string  // e.g. C:\Users\...\phpvm\runtimes\php\8.3\bin
    NodeBinDir string  // optional
    PHPIniPath string  // project-scoped php.ini
    PHPVersion string  // e.g. "8.3.14"
}

// BuildEnv takes the current environment and prepends runtime paths.
// It never calls setx. It never modifies os.Environ() globally.
// Returns a new []string suitable for exec.Cmd.Env
func BuildEnv(rt Runtime) []string {
    env := os.Environ()

    // Build the prepend path
    prepend := []string{rt.PHPBinDir}
    if rt.NodeBinDir != "" {
        prepend = append(prepend, rt.NodeBinDir)
    }

    // Inject into a copy of the current env
    result := make([]string, 0, len(env)+5)
    for _, e := range env {
        if strings.HasPrefix(strings.ToUpper(e), "PATH=") {
            // Prepend our paths to the existing PATH value
            existing := strings.SplitN(e, "=", 2)[1]
            newPath := strings.Join(prepend, ";") + ";" + existing
            result = append(result, "PATH="+newPath)
        } else {
            result = append(result, e)
        }
    }

    // Append phpvm marker variables
    result = append(result,
        "PHPVM_ACTIVE=1",
        "PHPVM_PHP_VERSION="+rt.PHPVersion,
        "PHP_INI_SCAN_DIR=",                     // disable system ini scan
        "PHPRC="+filepath.Dir(rt.PHPIniPath),    // point PHP to our ini
    )

    return result
}

// SpawnShell opens a new shell with the injected environment.
func SpawnShell(rt Runtime) error {
    env := BuildEnv(rt)

    shell := detectShell() // returns "cmd.exe", "powershell.exe", or "pwsh.exe"

    cmd := exec.Command(shell)
    cmd.Env = env
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    return cmd.Run()
}

// RunCommand runs a single command with injected environment.
func RunCommand(rt Runtime, args []string) error {
    if len(args) == 0 {
        return fmt.Errorf("no command specified")
    }

    env := BuildEnv(rt)

    cmd := exec.Command(args[0], args[1:]...)
    cmd.Env = env
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    return cmd.Run()
}

func detectShell() string {
    // Check COMSPEC, then fallback to cmd.exe
    if shell := os.Getenv("COMSPEC"); shell != "" {
        return shell
    }
    return "cmd.exe"
}
```

---

## The PHPRC and PHP_INI_SCAN_DIR Trick

PHP on Windows looks for its `php.ini` in several places — and may pick up a system-level ini  
that conflicts with what phpvm intends.

To guarantee the project-scoped ini is used:

| Variable | Value | Effect |
|---|---|---|
| `PHPRC` | Path to `.phpvm\` in project root | PHP loads `php.ini` from this directory |
| `PHP_INI_SCAN_DIR` | Empty string `""` | Disables additional ini directory scanning |

Setting both in the injected environment ensures **PHP only reads phpvm's generated ini**,  
not any system-level configuration.

---

## The `phpvm activate` Approach (Alternative)

For developers who want to activate a runtime in their **existing** terminal  
(without spawning a sub-shell), phpvm can print a shell script to be sourced:

```
phpvm activate
```

Output (cmd.exe):
```batch
SET PATH=C:\Users\Victor\AppData\Roaming\phpvm\runtimes\php\8.3\bin;%PATH%
SET PHPVM_ACTIVE=1
SET PHPVM_PHP_VERSION=8.3
```

The developer pipes this to their shell:
```
FOR /F "delims=" %i IN ('phpvm activate') DO @%i
```

Or for PowerShell:
```powershell
phpvm activate | Invoke-Expression
```

This is a **power-user feature** — the default workflow is always `phpvm shell` or `phpvm run`.

---

## What phpvm Must NEVER Do

| Action | Why It's Forbidden |
|---|---|
| `setx PATH ...` | Permanently modifies the user's PATH in Windows registry |
| `reg add HKCU\Environment ...` | Same as setx — permanent, system-wide |
| Modify `C:\Windows\System32\php.ini` | System-level pollution |
| Modify XAMPP's `php.ini` | Would break XAMPP for other projects |
| Write to `HKLM` registry keys | Requires admin rights and affects all users |

---

## Detecting Existing Activation

If `PHPVM_ACTIVE=1` is already set, a new `phpvm shell` or `phpvm up` should warn:

```
⚠ phpvm is already active in this shell (PHP 8.1, project: old-laravel-app)
   Starting a new phpvm shell will nest environments.
   Run 'exit' to return to the previous environment, or continue to nest.
```

---

## Shell Prompt Integration (Optional, Phase 4)

phpvm can provide a shell prompt segment showing the active PHP version.  
This is **optional** and must never be required for phpvm to function.

```
PS C:\projects\myapp> phpvm shell
(phpvm: php8.3) PS C:\projects\myapp>
```

Implementation: Read `PHPVM_PHP_VERSION` from environment in a prompt hook.  
Provide optional PowerShell and cmd.exe profile snippets.
