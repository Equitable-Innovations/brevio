// Package storage holds the file operations that the work tracking system needs:
// an all-or-nothing write of several files, and an exclusive lock file.
// It imports nothing from this repository.
package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Retry settings for the back-up rename. Each wait is twice the previous wait.
const (
	backUpRetries   = 5
	backUpFirstWait = 10 * time.Millisecond
)

// backupSuffix is added to the path of a target that a commit replaces or deletes.
const backupSuffix = ".bak"

// Op is one change in a commit. A write sets Data. A delete sets Delete.
// Path must be absolute.
type Op struct {
	Path   string
	Data   []byte
	Delete bool
}

// fileSystem holds the two calls that can fail in the back-up and place steps.
// Tests replace them to fail at a chosen call.
type fileSystem struct {
	rename func(oldPath, newPath string) error
	remove func(path string) error
}

// osFileSystem is the real file system.
var osFileSystem = fileSystem{rename: os.Rename, remove: os.Remove}

// Commit applies all ops, or none of them.
// Each write goes to a temporary file first. Each existing target moves to a
// backup. Then the temporary files move to the targets. If a step fails, Commit
// undoes the steps that it did, and the targets keep their old bytes.
func Commit(ops []Op) error {
	return commit(osFileSystem, ops)
}

func commit(fs fileSystem, ops []Op) error {
	temps, err := stage(fs, ops)
	if err != nil {
		return err
	}

	var backedUp []string // targets that now live at <path>.bak
	var placed []string   // targets that now hold new data

	if err := backUp(fs, ops, &backedUp); err != nil {
		return errors.Join(err, undo(fs, temps, placed, backedUp))
	}
	if err := place(fs, ops, temps, &placed); err != nil {
		return errors.Join(err, undo(fs, temps, placed, backedUp))
	}

	// A failed backup delete does not fail the commit. The new state is already
	// complete, and a left-over .bak file is harmless (guideline 26).
	for _, path := range backedUp {
		_ = fs.remove(path + backupSuffix)
	}
	return nil
}

// stage writes the data of each write op to a temporary file next to its target.
// It returns the temporary path of each write op, keyed by the index of the op.
// On error it deletes every temporary file that it made.
func stage(fs fileSystem, ops []Op) (map[int]string, error) {
	temps := make(map[int]string)
	for i, op := range ops {
		if op.Delete {
			continue
		}
		tmp, err := writeTemp(op)
		if err != nil {
			for _, t := range temps {
				_ = fs.remove(t)
			}
			return nil, err
		}
		temps[i] = tmp
	}
	return temps, nil
}

func writeTemp(op Op) (path string, err error) {
	f, err := os.CreateTemp(filepath.Dir(op.Path), "."+filepath.Base(op.Path)+".tmp-*")
	if err != nil {
		return "", fmt.Errorf("stage %s: %w", op.Path, err)
	}
	path = f.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(path)
		}
	}()
	if _, err = f.Write(op.Data); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("stage %s: %w", op.Path, err)
	}
	// Sync so that a crash after the rename cannot leave an empty file.
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return "", fmt.Errorf("stage %s: %w", op.Path, err)
	}
	if err = f.Close(); err != nil {
		return "", fmt.Errorf("stage %s: %w", op.Path, err)
	}
	return path, nil
}

// backUp renames each existing target to its backup name.
func backUp(fs fileSystem, ops []Op, backedUp *[]string) error {
	for _, op := range ops {
		if _, err := os.Lstat(op.Path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return fmt.Errorf("back up %s: %w", op.Path, err)
		}
		if err := renameWithRetry(fs, op.Path, op.Path+backupSuffix); err != nil {
			return fmt.Errorf("back up %s: %w", op.Path, err)
		}
		*backedUp = append(*backedUp, op.Path)
	}
	return nil
}

// place renames each temporary file to its target. A delete op needs no work
// here, because its backup step already moved the file away.
func place(fs fileSystem, ops []Op, temps map[int]string, placed *[]string) error {
	for i, op := range ops {
		tmp, ok := temps[i]
		if !ok {
			continue
		}
		if err := fs.rename(tmp, op.Path); err != nil {
			return fmt.Errorf("place %s: %w", op.Path, err)
		}
		*placed = append(*placed, op.Path)
	}
	return nil
}

// undo restores the old state in reverse order and removes unplaced temporary
// files. It returns the joined errors of the undo steps.
func undo(fs fileSystem, temps map[int]string, placed, backedUp []string) error {
	var errs []error
	placedSet := make(map[string]bool, len(placed))
	for i := len(placed) - 1; i >= 0; i-- {
		placedSet[placed[i]] = true
		if err := fs.remove(placed[i]); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(backedUp) - 1; i >= 0; i-- {
		if err := fs.rename(backedUp[i]+backupSuffix, backedUp[i]); err != nil {
			errs = append(errs, err)
		}
	}
	for _, tmp := range temps {
		// A placed temporary file no longer exists under this name.
		if err := fs.remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// renameWithRetry renames a file and waits briefly if the rename is refused. On Windows a
// reader that holds the file open (without delete sharing) causes a short "access denied"
// error, and a valid command must not fail for it. Any other error returns at once.
func renameWithRetry(fs fileSystem, oldPath, newPath string) error {
	wait := backUpFirstWait
	err := fs.rename(oldPath, newPath)
	for attempt := 0; attempt < backUpRetries && errors.Is(err, os.ErrPermission); attempt++ {
		time.Sleep(wait)
		wait *= 2
		err = fs.rename(oldPath, newPath)
	}
	return err
}
