# Windows-Specific Gotchas & Solutions

> Agent instruction: Read this document whenever you hit a Windows-specific issue.  
> These are real problems you WILL encounter. Solutions are provided for each.

---

## 1. DLL Conflicts and OpenSSL

### Problem
PHP on Windows ships with its own OpenSSL DLLs (`libssl-3-x64.dll`, `libcrypto-3-x64.dll`).  
If another version of OpenSSL is on the system PATH, PHP may load the wrong one and crash.

### Solution
When spawning PHP processes, prepend the PHP pack's bin directory to PATH  
**before** any system directories. The injector already does this.

Additionally, set `PATH_OVERRIDE` in the injected environment to ensure  
the PHP pack's directory is checked first for DLL loading.

### Detection
If PHP crashes immediately with no output, run:
```
phpvm run php --version 2>&1
```
Error like `The code execution cannot proceed because libssl-3-x64.dll was not found`  
means a DLL conflict. Verify the PHP pack's bin directory is first in the injected PATH.

---

## 2. CRLF vs LF in PHP ini Files

### Problem
Windows text editors sometimes save files with `\r\n` line endings.  
PHP's ini parser handles this, but some regex-based config parsers in phpvm may not.

### Solution
Always use `strings.ReplaceAll(content, "\r\n", "\n")` when reading ini or config files.  
Always write output files with `\n` only (Go's `os.WriteFile` does not add CRLF).

---

## 3. File Path Separators

### Problem
PHP and Nginx expect forward slashes in config files, even on Windows.  
Windows APIs return backslashes from `filepath.Join`.

### Solution
Always use `filepath.ToSlash(path)` before embedding a Windows path into:
- `php.ini` (`extension_dir`, `error_log`, etc.)
- Nginx config (`root`, `error_log`, `access_log`, `pid`, etc.)
- MySQL config (`datadir`, `log_error`, etc.)

`filepath.Join` for OS operations, `filepath.ToSlash` for config file content.

---

## 4. Port 80 Requires Admin Rights on Windows

### Problem
Binding to port 80 (HTTP) requires Administrator privileges on Windows.  
This means the reverse proxy cannot run on port 80 without elevation.

### Solution
Default the reverse proxy to port 8000 (or auto-allocate).  
Only attempt port 80 if phpvm detects it is running as Administrator:

```go
func isRunningAsAdmin() bool {
    // Try to open a file only accessible to admins
    f, err := os.Open(`\\.\PHYSICALDRIVE0`)
    if err != nil {
        return false
    }
    f.Close()
    return true
}
```

If not admin, document clearly that `myapp.local` resolves to port 8000, not 80:
- hosts entry: `127.0.0.1 myapp.local`
- proxy runs on: `http://myapp.local:8000`

---

## 5. Antivirus / Windows Defender False Positives

### Problem
Windows Defender and many AV tools flag Go binaries as suspicious because:
- They are statically linked (unusual for Windows)
- They perform process spawning
- They modify PATH environment variables

### Solution
1. The phpvm binary must be **code-signed** before v1.0 release
2. Submit to Windows Defender for whitelisting: https://www.microsoft.com/en-us/wdsi/filesubmission
3. In `phpvm doctor`, suggest adding `%APPDATA%\phpvm` to Defender exclusions:

```
phpvm doctor output:
⚠ Windows Defender may slow phpvm operations
  Fix: Add exclusion in Windows Security → Virus & threat protection → Exclusions
  Path to exclude: C:\Users\{name}\AppData\Roaming\phpvm
```

---

## 6. Long Path Support

### Problem
Windows has a default MAX_PATH limit of 260 characters.  
PHP extension paths inside `%APPDATA%` can get close to this limit for users  
with long usernames or deep project paths.

### Solution
phpvm should check and enable long path support if possible:

```go
// Check if long paths are enabled (Windows 10 1607+)
func checkLongPathSupport() bool {
    // Registry key: HKLM\SYSTEM\CurrentControlSet\Control\FileSystem\LongPathsEnabled
    k, err := registry.OpenKey(registry.LOCAL_MACHINE,
        `SYSTEM\CurrentControlSet\Control\FileSystem`,
        registry.QUERY_VALUE)
    if err != nil {
        return false
    }
    defer k.Close()

    val, _, err := k.GetIntegerValue("LongPathsEnabled")
    return err == nil && val == 1
}
```

In `phpvm doctor`, warn if long paths are disabled:
```
⚠ Long path support is disabled
  Some projects with deep directory structures may fail
  Fix: Enable in Group Policy or run:
  reg add HKLM\SYSTEM\CurrentControlSet\Control\FileSystem /v LongPathsEnabled /t REG_DWORD /d 1 /f
  (requires Administrator)
```

Use `golang.org/x/sys/windows/registry` package for registry access.

---

## 7. Process Cleanup on Crash

### Problem
If phpvm crashes or is killed (Ctrl+C), child processes (Nginx, MySQL, php-cgi)  
may keep running as orphans. On Windows, child processes are not automatically  
killed when the parent exits.

### Solution
Use a Windows Job Object to group phpvm's child processes:

```go
// internal/supervisor/job.go

package supervisor

import (
    "golang.org/x/sys/windows"
)

// createJobObject creates a Windows Job Object that kills all children
// when the job object handle is closed (i.e., when phpvm exits).
func createJobObject() (windows.Handle, error) {
    job, err := windows.CreateJobObject(nil, nil)
    if err != nil {
        return 0, err
    }

    info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
        BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
            LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
        },
    }

    _, err = windows.SetInformationJobObject(
        job,
        windows.JobObjectExtendedLimitInformation,
        uintptr(unsafe.Pointer(&info)),
        uint32(unsafe.Sizeof(info)),
    )
    return job, err
}

// assignProcessToJob adds a process to the job object.
func assignProcessToJob(job windows.Handle, proc *os.Process) error {
    handle, err := windows.OpenProcess(
        windows.PROCESS_ALL_ACCESS, false, uint32(proc.Pid))
    if err != nil {
        return err
    }
    defer windows.CloseHandle(handle)
    return windows.AssignProcessToJobObject(job, handle)
}
```

Create the job object when `phpvm up` starts services.  
Assign each child process to it.  
When phpvm exits (normally or via crash), the Job Object is closed,  
and Windows automatically terminates all child processes.

**Fallback:** If Job Objects fail (e.g., process is already in a job),  
register a signal handler to kill children on exit:

```go
c := make(chan os.Signal, 1)
signal.Notify(c, os.Interrupt, syscall.SIGTERM)
go func() {
    <-c
    supervisor.Down()
    os.Exit(0)
}()
```

---

## 8. MySQL `--initialize-insecure` on Windows

### Problem
MySQL initialization on Windows can fail silently if:
- The data directory path contains spaces
- The data directory path contains non-ASCII characters
- Visual C++ Redistributable is not installed

### Solution
```go
// Always use double-quoted paths and short paths where possible
initCmd := exec.Command(mysqldExe,
    "--initialize-insecure",
    "--datadir="+dataDir,   // no spaces in phpvm-managed paths
    "--console",
    "--log-error-verbosity=3",
)
```

For the Visual C++ Redistributable issue, `phpvm doctor` should check:
```
✗ Visual C++ Redistributable 2022 not detected
  MySQL requires it to run.
  Download: https://aka.ms/vs/17/release/vc_redist.x64.exe
```

Detection:
```go
func hasVCRedist() bool {
    // Check registry for VC++ 2022 x64
    k, err := registry.OpenKey(registry.LOCAL_MACHINE,
        `SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`,
        registry.QUERY_VALUE)
    if err != nil {
        return false
    }
    k.Close()
    return true
}
```

---

## 9. Symlinks Require Developer Mode or Admin

### Problem
Windows requires either Developer Mode or Administrator rights to create symlinks.  
phpvm must not rely on symlinks for any critical functionality.

### Solution
**Never use symlinks in phpvm.** Use:
- Direct binary paths in injected PATH
- Config file references to absolute paths
- Copy-on-write or hardlinks as fallback where needed

If a future feature requires symlinks (e.g., a global `php` shim),  
make it optional and check for permissions first.

---

## 10. Nginx on Windows: Worker Processes = 1

### Problem
Nginx's Windows port only supports `worker_processes 1`.  
Using a higher value causes Nginx to fail on Windows.

### Solution
Always generate Nginx configs with `worker_processes 1;` on Windows.  
This is already in the generated config template in Phase 4.

---

## 11. APPDATA vs LOCALAPPDATA

### Problem
`%APPDATA%` roams with the user profile in domain environments.  
`%LOCALAPPDATA%` is machine-local.

For large runtime packs (PHP binaries, MySQL), `%LOCALAPPDATA%` is better  
because it doesn't slow down profile sync in corporate environments.

### Solution
Use `%LOCALAPPDATA%` for large binary packs:
```go
func RuntimesDir() string {
    localAppData := os.Getenv("LOCALAPPDATA")
    if localAppData == "" {
        localAppData = os.Getenv("APPDATA")
    }
    return filepath.Join(localAppData, "phpvm", "runtimes")
}
```

Use `%APPDATA%` for small config files and state:
```go
func ConfigDir() string {
    return filepath.Join(os.Getenv("APPDATA"), "phpvm")
}
```

---

## 12. Windows Terminal vs cmd.exe vs PowerShell

### Problem
`phpvm shell` needs to open the right shell for the developer's environment.  
Developers use cmd.exe, PowerShell 5, PowerShell 7 (pwsh), and Windows Terminal.

### Solution
```go
func detectShell() string {
    // Check if running inside Windows Terminal
    if os.Getenv("WT_SESSION") != "" {
        // Use the current shell process
        return os.Getenv("COMSPEC")
    }

    // Prefer PowerShell 7 (pwsh) if available
    if pwsh, err := exec.LookPath("pwsh.exe"); err == nil {
        return pwsh
    }

    // Fall back to PowerShell 5
    if ps, err := exec.LookPath("powershell.exe"); err == nil {
        return ps
    }

    // Default: cmd.exe via COMSPEC
    if comspec := os.Getenv("COMSPEC"); comspec != "" {
        return comspec
    }

    return "cmd.exe"
}
```

For PowerShell, the shell invocation should use `-NoExit` to stay open:
```go
func spawnShellCmd(shell string, env []string) *exec.Cmd {
    var cmd *exec.Cmd

    base := strings.ToLower(filepath.Base(shell))
    switch {
    case strings.HasPrefix(base, "pwsh") || strings.HasPrefix(base, "powershell"):
        cmd = exec.Command(shell, "-NoExit", "-Command",
            fmt.Sprintf(`$env:PHPVM_ACTIVE=1; Write-Host "(phpvm: php%s)" -ForegroundColor Green`,
                phpVersion))
    default:
        // cmd.exe — /K keeps it open, runs an echo
        cmd = exec.Command(shell, "/K",
            fmt.Sprintf(`echo phpvm: PHP %s activated`, phpVersion))
    }

    cmd.Env = env
    return cmd
}
```
