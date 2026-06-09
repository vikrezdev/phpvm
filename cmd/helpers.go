package cmd

import (
	"os"
	"path/filepath"

	"github.com/Vikrez22/phpvm/internal/ini"
	"github.com/Vikrez22/phpvm/internal/injector"
	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/internal/resolver"
	"github.com/Vikrez22/phpvm/internal/state"
)

func prepareRuntime() (*manifest.Manifest, injector.Runtime, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, injector.Runtime{}, err
	}
	m, err := manifest.Find(cwd)
	if err != nil {
		return nil, injector.Runtime{}, err
	}
	rt, err := resolver.ResolveFromManifest(m)
	if err != nil {
		return nil, injector.Runtime{}, err
	}
	iniPath, err := ini.Generate(m.ProjectRoot, m, rt)
	if err != nil {
		return nil, injector.Runtime{}, err
	}
	rt.PHPIniPath = iniPath

	return m, injector.Runtime{
		PHPBinDir:  rt.PHPBinDir,
		PHPIniPath: rt.PHPIniPath,
		PHPVersion: rt.PHPVersion,
		ProjectID:  state.HashProject(m.ProjectRoot),
	}, nil
}

func projectDisplayName(m *manifest.Manifest) string {
	if m.Project != nil && m.Project.Name != "" {
		return m.Project.Name
	}
	return filepath.Base(m.ProjectRoot)
}

func ensureProjectStateDir(projectRoot string) error {
	return os.MkdirAll(paths.ProjectStateDir(projectRoot), 0755)
}

func markActive(projectRoot, phpVersion string) error {
	ps, err := state.Load(projectRoot)
	if err != nil {
		return err
	}
	ps.MarkActivePHP(phpVersion)
	return ps.Save()
}
