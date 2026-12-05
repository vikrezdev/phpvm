package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/vikrezdev/phpvm/internal/paths"
)

type Registry struct {
	Schema    int                        `json:"schema"`
	UpdatedAt time.Time                  `json:"updated_at"`
	PHP       map[string]RuntimeVersions `json:"php"`
	Nginx     map[string]RuntimeVersions `json:"nginx,omitempty"`
	MySQL     map[string]RuntimeVersions `json:"mysql,omitempty"`
	Node      map[string]RuntimeVersions `json:"node,omitempty"`
}

type RuntimeVersions struct {
	Latest   string                  `json:"latest"`
	Versions map[string]ArchVariants `json:"versions"`
}

type ArchVariants struct {
	X64NTS *BuildInfo `json:"x64_nts,omitempty"`
	X64TS  *BuildInfo `json:"x64_ts,omitempty"`
	X86NTS *BuildInfo `json:"x86_nts,omitempty"`
}

type BuildInfo struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	MD5    string `json:"md5,omitempty"`
	Size   int64  `json:"size_bytes,omitempty"`
}

func Load() (*Registry, error) {
	data, err := os.ReadFile(paths.RegistryFile())
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, fmt.Errorf("cannot read registry: %w", err)
	}

	var r Registry
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("corrupt registry file: %w\nFix: phpvm update", err)
	}
	r.mergeDefaults(Default())
	return &r, nil
}

func (r *Registry) mergeDefaults(defaults *Registry) {
	if r.Schema == 0 {
		r.Schema = defaults.Schema
	}
	if r.UpdatedAt.IsZero() {
		r.UpdatedAt = defaults.UpdatedAt
	}
	if r.PHP == nil {
		r.PHP = defaults.PHP
	}
	if r.Nginx == nil {
		r.Nginx = defaults.Nginx
	}
	if r.MySQL == nil {
		r.MySQL = defaults.MySQL
	}
	if r.Node == nil {
		r.Node = defaults.Node
	}
}

func (r *Registry) Save() error {
	if err := os.MkdirAll(paths.Root(), 0755); err != nil {
		return fmt.Errorf("cannot create phpvm data directory: %w", err)
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(paths.RegistryFile(), data, 0644)
}

func (r *Registry) ResolvePHP(specifier string) (string, *BuildInfo, error) {
	return resolveRuntime("PHP", r.PHP, specifier)
}

func (r *Registry) ResolveNginx(specifier string) (string, *BuildInfo, error) {
	return resolveRuntime("Nginx", r.Nginx, specifier)
}

func (r *Registry) ResolveMySQL(specifier string) (string, *BuildInfo, error) {
	return resolveRuntime("MySQL", r.MySQL, specifier)
}

func resolveRuntime(name string, versions map[string]RuntimeVersions, specifier string) (string, *BuildInfo, error) {
	specifier = strings.TrimSpace(specifier)
	if specifier == "" {
		return "", nil, fmt.Errorf("%s version is required", name)
	}

	if minor, ok := versions[specifier]; ok {
		return buildForVersion(specifier, minor.Latest, minor)
	}

	parts := strings.Split(specifier, ".")
	if len(parts) == 3 {
		minorKey := parts[0] + "." + parts[1]
		if minor, ok := versions[minorKey]; ok {
			return buildForVersion(minorKey, specifier, minor)
		}
	}

	return "", nil, fmt.Errorf("%s %s is not available in the registry\nRun: phpvm list %s --available", name, specifier, strings.ToLower(name))
}

func (r *Registry) AvailablePHP() []string {
	return available(r.PHP)
}

func (r *Registry) AvailableNginx() []string {
	return available(r.Nginx)
}

func (r *Registry) AvailableMySQL() []string {
	return available(r.MySQL)
}

func available(runtime map[string]RuntimeVersions) []string {
	versions := make([]string, 0, len(runtime))
	for _, minor := range runtime {
		if minor.Latest != "" {
			versions = append(versions, minor.Latest)
		}
	}
	sortVersionsDesc(versions)
	return versions
}

func buildForVersion(minorKey, exact string, minor RuntimeVersions) (string, *BuildInfo, error) {
	variants, ok := minor.Versions[exact]
	if !ok {
		return "", nil, fmt.Errorf("registry error: PHP %s is not listed under %s", exact, minorKey)
	}
	if variants.X64NTS == nil {
		return "", nil, fmt.Errorf("no x64 NTS build available for PHP %s", exact)
	}
	return exact, variants.X64NTS, nil
}

func sortVersionsDesc(versions []string) {
	for i := 0; i < len(versions); i++ {
		for j := i + 1; j < len(versions); j++ {
			if compareVersionStrings(versions[j], versions[i]) > 0 {
				versions[i], versions[j] = versions[j], versions[i]
			}
		}
	}
}

func compareVersionStrings(a, b string) int {
	ap := splitInts(a)
	bp := splitInts(b)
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

func splitInts(version string) []int {
	parts := strings.Split(version, ".")
	out := make([]int, len(parts))
	for i, part := range parts {
		for _, r := range part {
			if r < '0' || r > '9' {
				break
			}
			out[i] = out[i]*10 + int(r-'0')
		}
	}
	return out
}
