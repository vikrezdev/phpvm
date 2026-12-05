package resolver

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/vikrezdev/phpvm/internal/manifest"
	"github.com/vikrezdev/phpvm/internal/paths"
)

// ResolvedRuntime holds concrete paths to all binaries for an environment.
type ResolvedRuntime struct {
	PHPVersion string
	PHPExe     string
	PHPCGIExe  string
	PHPExtDir  string
	PHPBinDir  string
	PHPIniPath string
}

// ErrPackNotInstalled is returned when a required pack is not on disk.
type ErrPackNotInstalled struct {
	Runtime string
	Version string
}

func (e *ErrPackNotInstalled) Error() string {
	return fmt.Sprintf("%s %s is not installed\nRun: phpvm install %s@%s", e.Runtime, e.Version, strings.ToLower(e.Runtime), e.Version)
}

func ResolvePHP(version string) (*ResolvedRuntime, error) {
	resolved, err := resolveVersion("php", version)
	if err != nil {
		return nil, err
	}

	binDir := paths.PHPBinDir(resolved)
	return &ResolvedRuntime{
		PHPVersion: resolved,
		PHPExe:     filepath.Join(binDir, "php.exe"),
		PHPCGIExe:  filepath.Join(binDir, "php-cgi.exe"),
		PHPExtDir:  paths.PHPExtDir(resolved),
		PHPBinDir:  binDir,
	}, nil
}

func ResolveFromManifest(m *manifest.Manifest) (*ResolvedRuntime, error) {
	return ResolvePHP(m.Runtime.PHP)
}

func InstalledVersions(runtime string) ([]string, error) {
	runtimeDir := filepath.Join(paths.RuntimesDir(), runtime)
	entries, err := os.ReadDir(runtimeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("cannot read %s runtimes: %w", runtime, err)
	}

	var versions []string
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}
	sortVersionsDesc(versions)
	return versions, nil
}

func resolveVersion(runtime, specifier string) (string, error) {
	versions, err := InstalledVersions(runtime)
	if err != nil {
		return "", err
	}

	if isExactVersion(specifier) {
		for _, version := range versions {
			if version == specifier {
				return version, nil
			}
		}
		return "", &ErrPackNotInstalled{Runtime: runtime, Version: specifier}
	}

	prefix := specifier + "."
	var candidates []string
	for _, version := range versions {
		if version == specifier || strings.HasPrefix(version, prefix) {
			candidates = append(candidates, version)
		}
	}
	if len(candidates) == 0 {
		return "", &ErrPackNotInstalled{Runtime: runtime, Version: specifier}
	}

	sortVersionsDesc(candidates)
	return candidates[0], nil
}

func isExactVersion(version string) bool {
	return len(strings.Split(version, ".")) == 3
}

func sortVersionsDesc(versions []string) {
	sort.Slice(versions, func(i, j int) bool {
		return compareVersions(versions[i], versions[j]) > 0
	})
}

func compareVersions(a, b string) int {
	ap := parseVersionParts(a)
	bp := parseVersionParts(b)
	for i := 0; i < len(ap) || i < len(bp); i++ {
		var av, bv int
		if i < len(ap) {
			av = ap[i]
		}
		if i < len(bp) {
			bv = bp[i]
		}
		if av > bv {
			return 1
		}
		if av < bv {
			return -1
		}
	}
	return 0
}

func parseVersionParts(version string) []int {
	parts := strings.Split(version, ".")
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		value, _ := strconv.Atoi(part)
		result = append(result, value)
	}
	return result
}
