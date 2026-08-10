package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// Root returns the phpvm data directory.
// Windows: %APPDATA%\phpvm
func Root() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".phpvm")
	}
	return filepath.Join(appData, "phpvm")
}

func RuntimesDir() string {
	return filepath.Join(Root(), "runtimes")
}

func RuntimeDir(runtime, version string) string {
	return filepath.Join(RuntimesDir(), runtime, version)
}

func PHPDir(version string) string {
	return RuntimeDir("php", version)
}

func PHPBinDir(version string) string {
	return filepath.Join(PHPDir(version), "bin")
}

func PHPExe(version string) string {
	return filepath.Join(PHPBinDir(version), "php.exe")
}

func PHPExtDir(version string) string {
	return filepath.Join(PHPDir(version), "ext")
}

func PackJSON(runtime, version string) string {
	return filepath.Join(RuntimesDir(), runtime, version, "pack.json")
}

func StateDir() string {
	return filepath.Join(Root(), "state")
}

func ServiceDir(service, version string) string {
	return filepath.Join(Root(), "services", service, version)
}

func ServicesDir(service string) string {
	return filepath.Join(Root(), "services", service)
}

func ServiceBin(service, version, binary string) string {
	return filepath.Join(ServiceDir(service, version), "bin", binary)
}

func NginxExe(version string) string {
	return filepath.Join(ServiceDir("nginx", version), "nginx.exe")
}

func MySQLdExe(version string) string {
	return ServiceBin("mysql", version, "mysqld.exe")
}

func RegistryFile() string {
	return filepath.Join(Root(), "registry.json")
}

func GlobalConfig() string {
	return filepath.Join(Root(), "config.json")
}

// ProjectStateDir returns the .phpvm directory inside a project.
func ProjectStateDir(projectRoot string) string {
	return filepath.Join(projectRoot, ".phpvm")
}

// ProjectStateFile returns path to the project's state.json.
func ProjectStateFile(projectRoot string) string {
	return filepath.Join(ProjectStateDir(projectRoot), "state.json")
}

// ProjectIniFile returns path to the generated php.ini for a project.
func ProjectIniFile(projectRoot string) string {
	return filepath.Join(ProjectStateDir(projectRoot), "php.ini")
}

func ProjectLogDir(projectRoot string) string {
	return filepath.Join(ProjectStateDir(projectRoot), "logs")
}

func ProjectMySQLDir(projectRoot string) string {
	return filepath.Join(ProjectStateDir(projectRoot), "mysql")
}

func ProjectMySQLDataDir(projectRoot string) string {
	return filepath.Join(ProjectMySQLDir(projectRoot), "data")
}

// EnsureGitignore guarantees that .phpvm/ is included in the project's .gitignore file.
func EnsureGitignore(projectRoot string) error {
	gitignorePath := filepath.Join(projectRoot, ".gitignore")
	content, err := os.ReadFile(gitignorePath)
	if err == nil {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == ".phpvm" || trimmed == ".phpvm/" {
				return nil
			}
		}
		f, err := os.OpenFile(gitignorePath, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString("\n# phpvm runtime state & database data\n.phpvm/\n")
		return err
	}
	if os.IsNotExist(err) {
		return os.WriteFile(gitignorePath, []byte("# phpvm runtime state & database data\n.phpvm/\n"), 0644)
	}
	return err
}
