package cmd

import (
	"os"
	"path/filepath"

	"github.com/vikrezdev/phpvm/internal/ini"
	"github.com/vikrezdev/phpvm/internal/injector"
	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
	"github.com/vikrezdev/phpvm/internal/resolver"
	"github.com/vikrezdev/phpvm/internal/state"
)

func prepareRuntime() (*manifest.Manifest, injector.Runtime, error) {
	m, rt, err := prepareResolvedRuntime()
	if err != nil {
		return nil, injector.Runtime{}, err
	}
	return m, injector.Runtime{
		PHPBinDir:  rt.PHPBinDir,
		PHPIniPath: rt.PHPIniPath,
		PHPVersion: rt.PHPVersion,
		ProjectID:  state.HashProject(m.ProjectRoot),
	}, nil
}

func prepareResolvedRuntime() (*manifest.Manifest, *resolver.ResolvedRuntime, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, nil, err
	}
	m, err := manifest.Find(cwd)
	if err != nil {
		return nil, nil, err
	}
	rt, err := resolver.ResolveFromManifest(m)
	if err != nil {
		return nil, nil, err
	}
	iniPath, err := ini.Generate(m.ProjectRoot, m, rt)
	if err != nil {
		return nil, nil, err
	}
	rt.PHPIniPath = iniPath

	return m, rt, nil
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
