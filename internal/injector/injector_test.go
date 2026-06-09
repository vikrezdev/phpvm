package injector

import (
	"strings"
	"testing"
)

func TestBuildEnvPrependsPHPBinAndSetsMarkers(t *testing.T) {
	t.Setenv("PATH", `C:\Windows\System32`)

	env := BuildEnv(Runtime{
		PHPBinDir:  `C:\phpvm\php\8.3\bin`,
		PHPIniPath: `C:\project\.phpvm\php.ini`,
		PHPVersion: "8.3.31",
		ProjectID:  "abc123",
	})

	if got := envValue(env, "PATH"); !strings.HasPrefix(got, `C:\phpvm\php\8.3\bin;`) {
		t.Fatalf("PATH = %q", got)
	}
	if got := envValue(env, "PHPVM_ACTIVE"); got != "1" {
		t.Fatalf("PHPVM_ACTIVE = %q, want 1", got)
	}
	if got := envValue(env, "PHP_INI_SCAN_DIR"); got != "" {
		t.Fatalf("PHP_INI_SCAN_DIR = %q, want empty", got)
	}
	if got := envValue(env, "PHPRC"); got != `C:\project\.phpvm` {
		t.Fatalf("PHPRC = %q", got)
	}
}

func envValue(env []string, key string) string {
	prefix := strings.ToUpper(key) + "="
	for _, item := range env {
		if strings.HasPrefix(strings.ToUpper(item), prefix) {
			return strings.SplitN(item, "=", 2)[1]
		}
	}
	return ""
}
