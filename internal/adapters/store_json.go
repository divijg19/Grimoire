package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"

	"github.com/divijg19/Grimoire/internal/engine"
	"github.com/divijg19/Grimoire/internal/ports"
)

// ErrSaveLocked is returned when another process already holds the save lock.
var ErrSaveLocked = errors.New("save file is locked by another process")

// JSONStore implements ports.Store using a JSON file.
type JSONStore struct {
	Path string

	lock *flock.Flock
}

// NewJSONStore creates a JSON-backed store at the given path.
func NewJSONStore(path string) *JSONStore {
	return &JSONStore{Path: path}
}

// Lock takes an exclusive process-lifetime lock next to the save file.
func (s *JSONStore) Lock() error {
	if s.lock == nil {
		s.lock = flock.New(s.Path + ".lock")
	}
	// Some platforms allow flock to open and lock a directory.
	if info, err := os.Stat(s.lock.Path()); err == nil && info.IsDir() {
		return fmt.Errorf("save lock path is a directory: %s", s.lock.Path())
	}
	locked, err := s.lock.TryLock()
	if err != nil {
		return err
	}
	if !locked {
		return ErrSaveLocked
	}
	return nil
}

// Unlock releases the save lock.
func (s *JSONStore) Unlock() error {
	if s.lock == nil {
		return nil
	}
	return s.lock.Unlock()
}

// Load loads the game state or returns DefaultState if missing.
// A corrupt save is backed up and returned alongside an error; an
// unreadable or newer-version save returns a nil state so the caller can
// refuse to start instead of overwriting it.
func (s *JSONStore) Load() (*engine.State, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		state := engine.DefaultState()
		return &state, nil
	}
	if err != nil {
		return nil, err
	}

	var state engine.State
	if err := json.Unmarshal(data, &state); err != nil {
		backup, backupErr := s.uniqueBackupPath()
		if backupErr != nil {
			return nil, fmt.Errorf("corrupt save and backup failed: %w", backupErr)
		}
		if renameErr := os.Rename(s.Path, backup); renameErr != nil {
			return nil, fmt.Errorf("corrupt save and backup failed: %w", err)
		}
		def := engine.DefaultState()
		return &def, fmt.Errorf("corrupt save backed up to %s: %w", filepath.Base(backup), err)
	}

	if state.Version > engine.SaveVersion {
		return nil, fmt.Errorf(
			"save %s uses schema v%d, this build supports v%d; refusing to overwrite it",
			s.Path, state.Version, engine.SaveVersion,
		)
	}
	// Older and unversioned saves are adopted into the current schema below.
	state.Version = engine.SaveVersion

	state.Normalize()
	return &state, nil
}

// Save writes the state atomically and durably.
func (s *JSONStore) Save(state *engine.State) error {
	state.Normalize()
	if state.Version > engine.SaveVersion {
		return fmt.Errorf("refusing to save schema v%d with a v%d build", state.Version, engine.SaveVersion)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(s.Path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}

	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil { //nolint:gosec // save files are intentionally user-readable
		_ = os.Remove(tmpName)
		return err
	}

	if err := replaceFile(tmpName, s.Path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	// Best effort: make the rename durable too.
	if d, err := os.Open(dir); err == nil { //nolint:gosec // path is the configured save directory
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// uniqueBackupPath returns a timestamped backup path that does not exist yet.
func (s *JSONStore) uniqueBackupPath() (string, error) {
	stamp := time.Now().UTC().Format("20060102_150405")
	base := s.Path + ".corrupt." + stamp
	candidate := base
	for i := 1; ; i++ {
		_, err := os.Lstat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
		candidate = fmt.Sprintf("%s.%d", base, i)
	}
}

var _ ports.Store = (*JSONStore)(nil)
var _ ports.Locker = (*JSONStore)(nil)
