package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var (
	// ErrConfigMissing means that .brevio/brevio.config.json does not exist.
	ErrConfigMissing = errors.New("configuration file is missing")

	// ErrConfigInvalid means that the configuration file is not a JSON object.
	ErrConfigInvalid = errors.New("configuration file is not a JSON object")
)

// Config holds the settings of a workspace. It has no fields yet: later work
// items add them.
type Config struct{}

// LoadConfig reads .brevio/brevio.config.json in root. Any JSON object is
// valid, and unknown keys are ignored.
func LoadConfig(root string) (Config, error) {
	path := filepath.Join(root, DirName, ConfigFileName)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("%w: %s", ErrConfigMissing, path)
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		return Config{}, fmt.Errorf("%w: %s", ErrConfigInvalid, path)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return Config{}, fmt.Errorf("%w: %s", ErrConfigInvalid, path)
	}
	return Config{}, nil
}
