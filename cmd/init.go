package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a runtime.yml in the current directory",
	RunE:  runInit,
}

func init() {
	initCmd.Flags().String("php", "", "PHP version (default: 8.3)")
	initCmd.Flags().String("mysql", "", "MySQL version (optional)")
	initCmd.Flags().Bool("nginx", true, "Use Nginx as web server")
	initCmd.Flags().Bool("apache", false, "Use Apache as web server")
	initCmd.Flags().BoolP("yes", "y", false, "Skip interactive prompts")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(cwd, "runtime.yml")
	if _, err := os.Stat(manifestPath); err == nil {
		yes, _ := cmd.Flags().GetBool("yes")
		if !yes && !confirm("runtime.yml already exists. Overwrite? [y/N] ", false) {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	if detected := detectProjectType(cwd); detected != "" {
		fmt.Printf("Detected: %s\n\n", detected)
	}

	phpVersion := promptOrFlag(cmd, "php", "PHP version", "8.3")
	mysqlVersion := promptOrFlag(cmd, "mysql", "MySQL version (leave blank to skip)", "")
	serverEngine := "nginx"
	if apache, _ := cmd.Flags().GetBool("apache"); apache {
		serverEngine = "apache"
	}

	content := buildManifestContent(phpVersion, mysqlVersion, serverEngine, cwd)
	if err := os.WriteFile(manifestPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("cannot write runtime.yml: %w", err)
	}
	_ = paths.EnsureGitignore(cwd)

	fmt.Println("Created runtime.yml")
	fmt.Println("Next: run 'phpvm install' then 'phpvm up'")
	return nil
}

func buildManifestContent(php, mysql, server, projectDir string) string {
	name := filepath.Base(projectDir)
	domain := strings.ToLower(strings.ReplaceAll(name, "_", "-")) + ".local"
	lines := []string{
		"# runtime.yml - managed by phpvm",
		`phpvm: "1"`,
		"",
		"runtime:",
		fmt.Sprintf(`  php: "%s"`, php),
	}
	if mysql != "" {
		lines = append(lines,
			"",
			"database:",
			"  engine: mysql",
			fmt.Sprintf(`  version: "%s"`, mysql),
		)
	} else {
		lines = append(lines, "", "database:", "  engine: none")
	}
	lines = append(lines,
		"",
		"server:",
		fmt.Sprintf("  engine: %s", server),
		"  root: public",
		"",
		"project:",
		fmt.Sprintf("  name: %s", name),
		fmt.Sprintf("  domain: %s", domain),
	)
	return strings.Join(lines, "\n") + "\n"
}

func detectProjectType(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "composer.json"))
	if err != nil {
		if _, statErr := os.Stat(filepath.Join(dir, "index.php")); statErr == nil {
			return "PHP project"
		}
		return ""
	}
	content := string(data)
	switch {
	case strings.Contains(content, "laravel/framework"):
		if strings.Contains(content, `"^11`) {
			return "Laravel 11 project"
		}
		if strings.Contains(content, `"^10`) {
			return "Laravel 10 project"
		}
		return "Laravel project"
	case strings.Contains(content, "symfony/symfony"):
		return "Symfony project"
	case strings.Contains(strings.ToLower(content), "wordpress"):
		return "WordPress project"
	default:
		return "PHP project (composer.json found)"
	}
}

func promptOrFlag(cmd *cobra.Command, flag, label, defaultVal string) string {
	if cmd.Flags().Changed(flag) {
		val, _ := cmd.Flags().GetString(flag)
		return val
	}
	yes, _ := cmd.Flags().GetBool("yes")
	if yes {
		return defaultVal
	}
	if defaultVal == "" {
		fmt.Printf("%s: ", label)
	} else {
		fmt.Printf("%s [%s]: ", label, defaultVal)
	}
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return defaultVal
	}
	return answer
}

func confirm(prompt string, defaultYes bool) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer == "" {
		return defaultYes
	}
	return strings.HasPrefix(answer, "y")
}
