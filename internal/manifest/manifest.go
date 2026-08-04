package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Manifest represents a parsed runtime.yml file.
type Manifest struct {
	PhpvmSchema string            `yaml:"phpvm"`
	Runtime     RuntimeSection    `yaml:"runtime"`
	Database    *DBSection        `yaml:"database,omitempty"`
	Extensions  []string          `yaml:"extensions,omitempty"`
	Server      *ServerSection    `yaml:"server,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Project     *ProjectSection   `yaml:"project,omitempty"`

	FilePath    string `yaml:"-"`
	ProjectRoot string `yaml:"-"`
}

type RuntimeSection struct {
	PHP      string `yaml:"php"`
	Node     string `yaml:"node,omitempty"`
	Composer string `yaml:"composer,omitempty"`
}

type DBSection struct {
	Engine  string `yaml:"engine"`
	Version string `yaml:"version"`
	Port    int    `yaml:"port,omitempty"`
}

type ServerSection struct {
	Engine string `yaml:"engine,omitempty"`
	Port   int    `yaml:"port,omitempty"`
	Root   string `yaml:"root,omitempty"`
}

type ProjectSection struct {
	Name   string `yaml:"name,omitempty"`
	Domain string `yaml:"domain,omitempty"`
}

// Find walks up from startDir looking for runtime.yml.
func Find(startDir string) (*Manifest, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve start directory: %w", err)
	}

	for {
		candidate := filepath.Join(dir, "runtime.yml")
		if _, err := os.Stat(candidate); err == nil {
			return ParseFile(candidate)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("no runtime.yml found in %s or any parent directory\nRun: phpvm init", startDir)
		}
		dir = parent
	}
}

// ParseFile reads and validates a manifest from a specific path.
func ParseFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read runtime.yml: %w", err)
	}

	if err := validateQuotedVersions(data); err != nil {
		return nil, err
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("invalid runtime.yml syntax: %w", err)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve runtime.yml path: %w", err)
	}
	m.FilePath = absPath
	m.ProjectRoot = filepath.Dir(absPath)

	if err := m.Validate(); err != nil {
		return nil, err
	}

	return &m, nil
}

func (m *Manifest) Validate() error {
	if m.PhpvmSchema == "" {
		return fmt.Errorf("runtime.yml is missing required field 'phpvm'\nAdd: phpvm: \"1\"")
	}

	if m.Runtime.PHP == "" {
		return fmt.Errorf("runtime.yml is missing required field 'runtime.php'\nExample: php: \"8.3\"")
	}

	if !isValidVersionString(m.Runtime.PHP) {
		return fmt.Errorf("runtime.php must be a quoted version string\nUse: php: \"8.3\" not php: %s", m.Runtime.PHP)
	}

	if m.Runtime.Node != "" && !isValidVersionString(m.Runtime.Node) {
		return fmt.Errorf("runtime.node must be a quoted version string")
	}

	if m.Runtime.Composer != "" && !isValidVersionString(m.Runtime.Composer) {
		return fmt.Errorf("runtime.composer must be a quoted version string")
	}

	if m.Database != nil {
		switch m.Database.Engine {
		case "", "mysql", "mariadb", "sqlite", "none":
		default:
			return fmt.Errorf("database.engine must be one of: mysql, mariadb, sqlite, none")
		}

		if (m.Database.Engine == "mysql" || m.Database.Engine == "mariadb") && m.Database.Version == "" {
			return fmt.Errorf("database.version is required when database.engine is '%s'", m.Database.Engine)
		}
	}

	if m.Server != nil {
		switch m.Server.Engine {
		case "", "nginx", "apache", "builtin", "none":
		default:
			return fmt.Errorf("server.engine must be one of: nginx, apache, builtin, none")
		}

		if m.Server.Port != 0 && (m.Server.Port < 1024 || m.Server.Port > 65535) {
			return fmt.Errorf("server.port must be between 1024 and 65535")
		}
	}

	return nil
}

func isValidVersionString(v string) bool {
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

func validateQuotedVersions(data []byte) error {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("invalid runtime.yml syntax: %w", err)
	}
	if len(root.Content) == 0 {
		return nil
	}

	runtime := mappingValue(root.Content[0], "runtime")
	if runtime == nil {
		return nil
	}

	for _, key := range []string{"php", "node", "composer"} {
		node := mappingValue(runtime, key)
		if node != nil && node.Kind == yaml.ScalarNode && node.Tag != "!!str" {
			return fmt.Errorf("runtime.%s must be a quoted string. Use %s: \"8.3\" not %s: %s", key, key, key, node.Value)
		}
	}
	return nil
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}
