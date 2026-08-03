package injector

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Runtime struct {
	PHPBinDir  string
	NodeBinDir string
	PHPIniPath string
	PHPVersion string
	ProjectID  string
}

func BuildEnv(rt Runtime) []string {
	env := os.Environ()
	prepend := []string{rt.PHPBinDir}
	if rt.NodeBinDir != "" {
		prepend = append(prepend, rt.NodeBinDir)
	}

	result := make([]string, 0, len(env)+6)
	foundPath := false
	for _, e := range env {
		if strings.HasPrefix(strings.ToUpper(e), "PATH=") {
			foundPath = true
			existing := strings.SplitN(e, "=", 2)[1]
			result = append(result, "PATH="+strings.Join(prepend, ";")+";"+existing)
			continue
		}
		result = append(result, e)
	}
	if !foundPath {
		result = append(result, "PATH="+strings.Join(prepend, ";"))
	}

	phpRc := filepath.Dir(rt.PHPIniPath)
	if idx := strings.LastIndex(rt.PHPIniPath, "\\"); idx != -1 && !strings.Contains(phpRc, "\\") {
		phpRc = rt.PHPIniPath[:idx]
	}

	result = append(result,
		"PHPVM_ACTIVE=1",
		"PHPVM_PHP_VERSION="+rt.PHPVersion,
		"PHPVM_PROJECT="+rt.ProjectID,
		"PHP_INI_SCAN_DIR=",
		"PHPRC="+phpRc,
		"PATH_OVERRIDE="+rt.PHPBinDir,
	)
	return result
}

func SpawnShell(rt Runtime, shell string) error {
	if shell == "" {
		shell = detectShell()
	}
	cmd := exec.Command(shell)
	cmd.Env = BuildEnv(rt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RunCommand(rt Runtime, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no command specified")
	}
	name := resolveCommand(rt, args[0])
	cmd := exec.Command(name, args[1:]...)
	cmd.Env = BuildEnv(rt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func resolveCommand(rt Runtime, name string) string {
	if filepath.IsAbs(name) || strings.ContainsAny(name, `\/`) {
		return name
	}

	paths := []string{rt.PHPBinDir}
	if rt.NodeBinDir != "" {
		paths = append(paths, rt.NodeBinDir)
	}

	names := []string{name}
	if runtime.GOOS == "windows" && filepath.Ext(name) == "" {
		names = append(names, name+".exe", name+".bat", name+".cmd")
	}

	for _, dir := range paths {
		for _, candidate := range names {
			fullPath := filepath.Join(dir, candidate)
			if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
				return fullPath
			}
		}
	}
	return name
}

func detectShell() string {
	if shell := os.Getenv("COMSPEC"); shell != "" {
		return shell
	}
	if shell := os.Getenv("ComSpec"); shell != "" {
		return shell
	}
	return "cmd.exe"
}
