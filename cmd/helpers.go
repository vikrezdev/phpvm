package cmd

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Vikrez22/phpvm/internal/ini"
	"github.com/Vikrez22/phpvm/internal/injector"
	"github.com/Vikrez22/phpvm/internal/manifest"
	"github.com/Vikrez22/phpvm/internal/paths"
	"github.com/Vikrez22/phpvm/internal/resolver"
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
		ProjectID:  projectHash(m.ProjectRoot),
	}, nil
}

func projectHash(projectRoot string) string {
	abs, err := filepath.Abs(projectRoot)
	if err != nil {
		abs = projectRoot
	}
	h := md5.Sum([]byte(filepath.ToSlash(abs)))
	return fmt.Sprintf("%x", h[:6])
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
