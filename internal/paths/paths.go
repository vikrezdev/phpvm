package paths

import (
	"os"
	"path/filepath"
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
