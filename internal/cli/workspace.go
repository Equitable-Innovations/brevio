package cli

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/Equitable-Innovations/brevio/internal/workspace"
)

const (
	notInitializedName    = "not_initialized"
	notInitializedMessage = "No " + workspace.DirName + "/ directory found. Run brevio init."
	invalidConfigName     = "invalid_config"
)

// loadWorkspace resolves the workspace root and loads its configuration.
// --root wins when given. Otherwise the nearest parent of the working
// directory that holds .brevio/ is the root.
func loadWorkspace(global *cobra.Command, env Env) (string, workspace.Config, error) {
	root, err := resolveRoot(global, env)
	if err != nil {
		return "", workspace.Config{}, err
	}
	config, err := workspace.LoadConfig(root)
	if err != nil {
		return "", workspace.Config{}, configError(err)
	}
	return root, config, nil
}

func resolveRoot(global *cobra.Command, env Env) (string, error) {
	if global.PersistentFlags().Changed(flagRoot) {
		root := flagValue(global, flagRoot)
		if info, err := os.Stat(filepath.Join(root, workspace.DirName)); err != nil || !info.IsDir() {
			return "", notInitialized()
		}
		return root, nil
	}
	root, err := workspace.FindRoot(env.WorkDir)
	if errors.Is(err, workspace.ErrNotFound) {
		return "", notInitialized()
	}
	if err != nil {
		return "", &ExitError{Code: ExitFailure, Name: unexpectedErrorName, Err: err}
	}
	return root, nil
}

func notInitialized() error {
	return &ExitError{Code: ExitUsage, Name: notInitializedName, Err: errors.New(notInitializedMessage)}
}

func configError(err error) error {
	if errors.Is(err, workspace.ErrConfigMissing) || errors.Is(err, workspace.ErrConfigInvalid) {
		return &ExitError{Code: ExitInvalidDocument, Name: invalidConfigName, Err: err}
	}
	return &ExitError{Code: ExitFailure, Name: unexpectedErrorName, Err: err}
}
