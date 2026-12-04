package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func rootWithConfig(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, DirName)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ConfigFileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLoadConfigAcceptsEmptyObject(t *testing.T) {
	if _, err := LoadConfig(rootWithConfig(t, "{}\n")); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestLoadConfigIgnoresUnknownKeys(t *testing.T) {
	if _, err := LoadConfig(rootWithConfig(t, `{"future":{"a":1},"b":[2]}`)); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	root := t.TempDir()
	if _, err := LoadConfig(root); !errors.Is(err, ErrConfigMissing) {
		t.Errorf("got %v, want ErrConfigMissing", err)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	for name, content := range map[string]string{
		"array":    "[]",
		"string":   `"x"`,
		"null":     "null",
		"bad json": "{",
		"empty":    "",
		"trailing": "{} {}",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadConfig(rootWithConfig(t, content)); !errors.Is(err, ErrConfigInvalid) {
				t.Errorf("got %v, want ErrConfigInvalid", err)
			}
		})
	}
}
