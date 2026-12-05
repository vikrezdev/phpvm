package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/spf13/cobra"
)

var logsLines int

var logsCmd = &cobra.Command{
	Use:   "logs [service]",
	Short: "View background service log output",
	Long:  "View recent log lines for managed project services (e.g., web, mysql, nginx, php-cgi).",
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		m, err := manifest.Find(cwd)
		if err != nil {
			return err
		}

		logDir := paths.ProjectLogDir(m.ProjectRoot)
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			fmt.Println("No log directory found for this project.")
			return nil
		}

		if len(args) == 0 {
			return listOrShowAllLogs(logDir, logsLines)
		}

		service := strings.ToLower(args[0])
		logFile := resolveLogFile(logDir, service)
		if logFile == "" {
			return fmt.Errorf("unknown service or missing log file for '%s'\nAvailable log files in %s", service, logDir)
		}

		fmt.Printf("=== %s (%s) ===\n", service, logFile)
		return tailFile(logFile, logsLines)
	},
}

func init() {
	logsCmd.Flags().IntVarP(&logsLines, "lines", "n", 50, "Number of log lines to show")
	rootCmd.AddCommand(logsCmd)
}

func resolveLogFile(logDir, service string) string {
	mapping := map[string]string{
		"web":     "web.log",
		"mysql":   "mysql.log",
		"nginx":   "nginx-error.log",
		"php-cgi": "php-cgi.log",
	}
	if file, ok := mapping[service]; ok {
		path := filepath.Join(logDir, file)
		if _, err := os.Stat(path); err == nil {
			return path
		}
		// Fallback for nginx
		if service == "nginx" {
			startupPath := filepath.Join(logDir, "nginx-startup.log")
			if _, err := os.Stat(startupPath); err == nil {
				return startupPath
			}
		}
	}

	// Try direct filename matching
	direct := filepath.Join(logDir, service+".log")
	if _, err := os.Stat(direct); err == nil {
		return direct
	}
	return ""
}

func listOrShowAllLogs(logDir string, n int) error {
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return err
	}
	var logFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".log") {
			logFiles = append(logFiles, filepath.Join(logDir, entry.Name()))
		}
	}
	if len(logFiles) == 0 {
		fmt.Println("No log files found in", logDir)
		return nil
	}

	for i, file := range logFiles {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("=== %s ===\n", filepath.Base(file))
		if err := tailFile(file, n); err != nil {
			fmt.Printf("Error reading log file: %v\n", err)
		}
	}
	return nil
}

func tailFile(path string, n int) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	start := 0
	if len(lines) > n {
		start = len(lines) - n
	}
	for i := start; i < len(lines); i++ {
		fmt.Println(lines[i])
	}
	return nil
}
