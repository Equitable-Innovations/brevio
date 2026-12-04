// Package workspace finds the brevio workspace root and loads its configuration.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// DirName is the name of the workspace directory.
	DirName = ".brevio"

	// ConfigFileName is the name of the configuration file inside DirName.
	ConfigFileName = "brevio.config.json"
)

// ErrNotFound means that no parent directory holds a .brevio directory.
var ErrNotFound = errors.New("no .brevio directory found")

// FindRoot returns the nearest directory, from start upward, that holds a
// .brevio directory. A plain file named .brevio does not count.
func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", start, err)
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, DirName)); err == nil && info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotFound
		}
		dir = parent
	}
}
