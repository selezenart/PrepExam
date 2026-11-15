package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	stateFile = "state.json"
	lockFile  = "state.lock"

	// stateVersion is the shape of state.json this build writes. A file
	// without a version is from before versions existed and has the same
	// shape as version 1.
	stateVersion = 1
)

// ErrLocked means another running copy of the application holds the state.
var ErrLocked = errors.New("exam02 is already running in another terminal; close it first, so the two do not overwrite each other's progress")

// Stats is what is remembered about one exercise.
type Stats struct {
	Attempts   int       `json:"attempts"`
	Passes     int       `json:"passes"`
	LastStatus string    `json:"last_status"`
	LastAt     time.Time `json:"last_at"`

	// Unsure is the candidate's own flag for an exercise to come back to. It
	// is independent of the record: a pass does not clear it, since a lucky
	// pass still leaves someone unsure, and only they can say otherwise.
	Unsure bool `json:"unsure,omitempty"`
}

// Failures is how many attempts did not pass.
func (s Stats) Failures() int { return s.Attempts - s.Passes }

// State is the persisted progress. ExamJSON carries an in-progress exam as
// opaque JSON so that store does not depend on the session package and the
// two can change independently.
type State struct {
	Version   int               `json:"version"`
	Exercises map[string]*Stats `json:"exercises"`
	Exam      json.RawMessage   `json:"exam,omitempty"`

	// Workspace is the directory rendu/ was created in last time, so a launch
	// from a different directory can be pointed out rather than silently
	// starting a second, empty rendu/.
	Workspace string `json:"workspace,omitempty"`

	// Recovered is set by Load when state.json could not be parsed. It names
	// where the unreadable file was moved, so the user can be told. It is
	// never saved.
	Recovered string `json:"-"`
}

// Dir returns the per-user directory holding config and state.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locating the user config directory: %w", err)
	}
	dir := filepath.Join(base, "exam02")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", dir, err)
	}
	return dir, nil
}

// Load reads the saved state from dir. A missing file gives empty state.
//
// A file that does not parse also gives empty state, so a damaged file never
// stops the application from starting; it is first moved aside to
// state.json.corrupt-<time>, so the next Save cannot destroy it, and
// State.Recovered says where it went. A file that cannot be read at all, or
// that a newer version of the application wrote, is an error: starting
// fresh would overwrite it on the next Save.
func Load(dir string) (*State, error) {
	path := filepath.Join(dir, stateFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return newState(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading saved progress: %w", err)
	}
	s := newState()
	if err := json.Unmarshal(raw, s); err != nil {
		backup := fmt.Sprintf("%s.corrupt-%s", path, time.Now().Format("20060102-150405"))
		if err := os.Rename(path, backup); err != nil {
			return nil, fmt.Errorf("saved progress in %s is damaged and could not be moved aside: %w", path, err)
		}
		s = newState()
		s.Recovered = backup
		return s, nil
	}
	if s.Version > stateVersion {
		return nil, fmt.Errorf("saved progress in %s was written by a newer version of exam02 (format %d, this build reads up to %d); update exam02", path, s.Version, stateVersion)
	}
	s.Version = stateVersion
	if s.Exercises == nil {
		s.Exercises = map[string]*Stats{}
	}
	return s, nil
}

func newState() *State {
	return &State{Version: stateVersion, Exercises: map[string]*Stats{}}
}

// Lock takes an exclusive lock on the state in dir for as long as this
// process runs, or returns ErrLocked when another process holds it. Each
// running copy keeps the whole state in memory and writes all of it back, so
// two at once would silently undo each other's progress. The lock is released
// by calling the returned function, or by the process exiting.
func Lock(dir string) (release func(), err error) {
	f, err := os.OpenFile(filepath.Join(dir, lockFile), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("opening lock file: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("locking state: %w", err)
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// Save writes the state to dir atomically: a crash partway through must not
// leave a truncated file where the next Load would find it. The data is
// flushed to disk before the rename, so a power cut cannot leave an empty
// file in its place either.
func (s *State) Save(dir string) error {
	s.Version = stateVersion
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding state: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("creating a temporary file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename has succeeded

	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		return fmt.Errorf("writing state: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("flushing state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing state: %w", err)
	}
	if err := os.Rename(tmpName, filepath.Join(dir, stateFile)); err != nil {
		return fmt.Errorf("replacing state: %w", err)
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync() // makes the rename durable; best effort
		d.Close()
	}
	return nil
}

// Record notes one grading attempt.
func (s *State) Record(exercise, status string, passed bool) {
	st, ok := s.Exercises[exercise]
	if !ok {
		st = &Stats{}
		s.Exercises[exercise] = st
	}
	st.Attempts++
	if passed {
		st.Passes++
	}
	st.LastStatus = status
	st.LastAt = time.Now()
}

// Weakest picks the exercise from pool most worth practising: the one never
// attempted, else the one with the most failures, ties going to whichever was
// attempted longest ago. Returns "" for an empty pool.
func (s *State) Weakest(pool []string) string {
	var best string
	var bestFailures int
	var bestAt time.Time

	for _, name := range pool {
		st, seen := s.Exercises[name]
		if !seen || st.Attempts == 0 {
			return name
		}
		failures := st.Failures()
		if best == "" || failures > bestFailures ||
			(failures == bestFailures && st.LastAt.Before(bestAt)) {
			best, bestFailures, bestAt = name, failures, st.LastAt
		}
	}
	return best
}

// ToggleUnsure flips the unsure mark on exercise and returns the new value.
// Marking needs no attempt first: someone can be unsure of an exercise they
// have only read.
func (s *State) ToggleUnsure(exercise string) bool {
	st, ok := s.Exercises[exercise]
	if !ok {
		st = &Stats{}
		s.Exercises[exercise] = st
	}
	st.Unsure = !st.Unsure
	return st.Unsure
}

// IsUnsure reports whether exercise is marked unsure.
func (s *State) IsUnsure(exercise string) bool {
	st, ok := s.Exercises[exercise]
	return ok && st.Unsure
}

// OldestUnsure picks the marked exercise from pool that has waited longest
// for another try: one never attempted, else the one attempted longest ago.
// Returns "" when nothing in pool is marked.
func (s *State) OldestUnsure(pool []string) string {
	var best string
	var bestAt time.Time

	for _, name := range pool {
		st, ok := s.Exercises[name]
		if !ok || !st.Unsure {
			continue
		}
		if st.Attempts == 0 {
			return name
		}
		if best == "" || st.LastAt.Before(bestAt) {
			best, bestAt = name, st.LastAt
		}
	}
	return best
}
