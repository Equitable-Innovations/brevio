package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"
)

// Defaults for a LockPolicy field that is zero.
const (
	defaultLockRetries   = 3
	defaultLockFirstWait = 100 * time.Millisecond
)

// ErrLocked means that another process holds the lock file.
var ErrLocked = errors.New("lock is held by another process")

// Release deletes the lock file.
type Release func() error

// LockPolicy sets how long Lock waits. A zero field gets the default.
// Each wait is twice the previous wait: 100, 200, and 400 ms by default.
type LockPolicy struct {
	Retries   int
	FirstWait time.Duration
	// sleep is replaced in tests so that they run fast and record the waits.
	sleep func(time.Duration)
}

// lockInfo is the one JSON line in a lock file. It helps a person find the owner.
type lockInfo struct {
	PID     int    `json:"pid"`
	Started string `json:"started"`
}

// Lock creates the lock file exclusively. If the file exists, Lock waits and
// tries again. After the last retry it returns an error that wraps ErrLocked.
func Lock(path string, policy LockPolicy) (Release, error) {
	if policy.Retries == 0 {
		policy.Retries = defaultLockRetries
	}
	if policy.FirstWait == 0 {
		policy.FirstWait = defaultLockFirstWait
	}
	if policy.sleep == nil {
		policy.sleep = time.Sleep
	}

	wait := policy.FirstWait
	for attempt := 0; ; attempt++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return release(f, path)
		}
		if !isLockBusy(err) {
			return nil, fmt.Errorf("lock %s: %w", path, err)
		}
		if attempt >= policy.Retries {
			return nil, fmt.Errorf("lock %s: %w", path, ErrLocked)
		}
		policy.sleep(wait)
		wait *= 2
	}
}

// release writes the owner data into the new lock file and returns its Release.
func release(f *os.File, path string) (Release, error) {
	line, err := json.Marshal(lockInfo{PID: os.Getpid(), Started: time.Now().Format(time.RFC3339)})
	if err == nil {
		_, err = f.Write(append(line, '\n'))
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		// Do not leave a lock that the caller cannot release.
		_ = os.Remove(path)
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return func() error { return os.Remove(path) }, nil
}

// LockAge returns the age of the lock file from its modification time.
// The bool is false if no lock file exists. LockAge never deletes the file.
func LockAge(path string, now time.Time) (time.Duration, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	return now.Sub(info.ModTime()), true
}

// isLockBusy tells whether an open error means that another process holds the lock.
// On Windows, opening a lock file that another process is deleting returns "access denied"
// and not "exists", so that error is a normal hand-off and Lock must wait for it too.
func isLockBusy(err error) bool {
	if errors.Is(err, os.ErrExist) {
		return true
	}
	return runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission)
}
