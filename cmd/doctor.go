package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/internal/resolver"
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

func init() {
	rootCmd.AddCommand(doctorCmd)
}
