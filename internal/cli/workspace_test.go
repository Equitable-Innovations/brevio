package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func workspaceDir(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".brevio")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, "brevio.config.json"), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func loadFrom(t *testing.T, workDir string, args ...string) (string, error) {
	t.Helper()
	root := NewRootCommand(Env{WorkDir: workDir})
	if err := root.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	got, _, err := loadWorkspace(root, Env{WorkDir: workDir})
	return got, err
}

func wantExit(t *testing.T, err error, code int, name string) {
	t.Helper()
	var exitErr *ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("want ExitError, got %v", err)
	}
	if exitErr.Code != code || exitErr.Name != name {
		t.Errorf("got code %d name %q, want %d %q", exitErr.Code, exitErr.Name, code, name)
	}
}

func TestLoadWorkspaceRootFlagWins(t *testing.T) {
	flagRoot := workspaceDir(t, "{}")
	other := workspaceDir(t, "{}")
	got, err := loadFrom(t, other, "--root", flagRoot)
	if err != nil || got != flagRoot {
		t.Errorf("got %q, %v; want %q", got, err, flagRoot)
	}
}

func TestLoadWorkspaceDiscoversFromSubdirectory(t *testing.T) {
	root := workspaceDir(t, "{}")
	sub := filepath.Join(root, "x", "y")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := loadFrom(t, sub)
	if err != nil || got != root {
		t.Errorf("got %q, %v; want %q", got, err, root)
	}
}

func TestLoadWorkspaceNotInitialized(t *testing.T) {
	_, err := loadFrom(t, t.TempDir())
	wantExit(t, err, ExitUsage, "not_initialized")
	if err.Error() != "No .brevio/ directory found. Run brevio init." {
		t.Errorf("message %q", err.Error())
	}
}

func TestLoadWorkspaceRootFlagWithoutBrevio(t *testing.T) {
	_, err := loadFrom(t, t.TempDir(), "--root", t.TempDir())
	wantExit(t, err, ExitUsage, "not_initialized")
}

func TestLoadWorkspaceInvalidConfig(t *testing.T) {
	// An empty config argument makes workspaceDir write no file: a missing file.
	for _, config := range []string{"[]", "{", ""} {
		_, err := loadFrom(t, workspaceDir(t, config))
		wantExit(t, err, ExitInvalidDocument, "invalid_config")
	}
}
