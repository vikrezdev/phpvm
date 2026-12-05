package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose common phpvm issues",
	RunE: func(cmd *cobra.Command, args []string) error {
		warnings := 0
		errors := 0
		fmt.Println("phpvm doctor")
		fmt.Println()

		if err := os.MkdirAll(paths.Root(), 0755); err != nil {
			fmt.Printf("x phpvm data directory writable: %v\n", err)
			errors++
		} else if err := writeProbe(paths.Root()); err != nil {
			fmt.Printf("x phpvm data directory writable: %v\n", err)
			errors++
		} else {
			fmt.Println("ok phpvm data directory exists and is writable")
		}

		if phpPath, err := exec.LookPath("php"); err == nil && !strings.HasPrefix(filepath.ToSlash(phpPath), filepath.ToSlash(paths.RuntimesDir())) {
			fmt.Printf("warn system PHP appears before phpvm injection: %s\n", phpPath)
			warnings++
		} else {
			fmt.Println("ok no unmanaged PHP conflict detected")
		}

		versions, err := resolver.InstalledVersions("php")
		if err != nil {
			fmt.Printf("x installed PHP versions readable: %v\n", err)
			errors++
		} else if len(versions) == 0 {
			fmt.Println("warn no PHP versions installed")
			fmt.Println("Fix: phpvm install php@8.3")
			warnings++
		} else {
			fmt.Printf("ok %d PHP version(s) installed\n", len(versions))
		}

		if versions, err := installedVersions("nginx"); err == nil && len(versions) > 0 {
			fmt.Printf("ok %d Nginx version(s) installed\n", len(versions))
		} else {
			fmt.Println("warn no Nginx versions installed")
			fmt.Println("Fix: phpvm install nginx@1.30")
			warnings++
		}

		if versions, err := installedVersions("mysql"); err == nil && len(versions) > 0 {
			fmt.Printf("ok %d MySQL version(s) installed\n", len(versions))
		} else {
			fmt.Println("warn no MySQL versions installed")
			fmt.Println("Fix: phpvm install mysql@8")
			warnings++
		}

		if hasVCRedist2022() {
			fmt.Println("ok Visual C++ Redistributable 2022 appears installed")
		} else {
			fmt.Println("warn Visual C++ Redistributable 2022 was not detected")
			fmt.Println("Fix: install https://aka.ms/vs/17/release/vc_redist.x64.exe")
			warnings++
		}

		if os.Getenv("APPDATA") == "" {
			fmt.Println("warn APPDATA is not set; phpvm will use ~/.phpvm")
			warnings++
		} else {
			fmt.Println("ok APPDATA is set")
		}

		fmt.Println()
		if errors > 0 {
			return fmt.Errorf("doctor found %d error(s)", errors)
		}
		if warnings > 0 {
			fmt.Printf("doctor found %d warning(s)\n", warnings)
			return nil
		}
		fmt.Println("All checks passed. phpvm is healthy.")
		return nil
	},
}

func writeProbe(dir string) error {
	path := filepath.Join(dir, ".write_test")
	if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
		return err
	}
	return os.Remove(path)
}

func hasVCRedist2022() bool {
	paths := []string{
		`HKLM:\SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`,
		`HKLM:\SOFTWARE\WOW6432Node\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`,
	}
	for _, key := range paths {
		cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", "if (Test-Path '"+key+"') { exit 0 } else { exit 1 }")
		if err := cmd.Run(); err == nil {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
