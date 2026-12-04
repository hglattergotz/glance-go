// Package configstore reads and writes data/config.json.
// Writes are atomic and serialized. A partial write cannot land,
// and two overlapping updates cannot drop each other's keys.
package configstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/hglattergotz/glance-go/internal/jsonx"
)

// Store is the config file for one data directory.
type Store struct {
	mu       sync.Mutex
	path     string
	example  string
	cached   *jsonx.Node
	hasCache bool
}

// Open prepares the store. example is copied in only when the config file is missing.
func Open(path, example string) *Store {
	return &Store{path: path, example: example}
}

// Path returns the config file path.
func (s *Store) Path() string { return s.path }

// Get returns the cached config. A missing file is {} so the UI can still load.
// When an example file is present and the config is missing, it is seeded first.
func (s *Store) Get() *jsonx.Node {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hasCache {
		return s.cached.Clone()
	}
	n, err := s.read()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.cached = jsonx.Object()
			s.hasCache = true
			return s.cached.Clone()
		}
		s.cached = jsonx.Object()
		s.hasCache = true
		return s.cached.Clone()
	}
	s.cached = n
	s.hasCache = true
	return n.Clone()
}

// Load reads the file and does not fill the cache.
// A missing file with no example is an error, matching the Node loadConfig throw.
func (s *Store) Load() (*jsonx.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) read() (*jsonx.Node, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && s.example != "" {
			ex, exErr := os.ReadFile(s.example)
			if exErr == nil {
				if mkErr := os.MkdirAll(filepath.Dir(s.path), 0o755); mkErr != nil {
					return nil, mkErr
				}
				if werr := writeAtomic(s.path, ex); werr != nil {
					return nil, werr
				}
				return jsonx.Parse(ex)
			}
		}
		return nil, err
	}
	return jsonx.Parse(data)
}

// Write replaces the file and clears the cache.
func (s *Store) Write(n *jsonx.Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeLocked(n)
}

func (s *Store) writeLocked(n *jsonx.Node) error {
	if n == nil {
		n = jsonx.Object()
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if err := writeAtomic(s.path, n.MarshalIndent()); err != nil {
		return err
	}
	s.hasCache = false
	s.cached = nil
	return nil
}

// Update loads the current file, applies fn, and writes the result.
// The lock covers the whole read-modify-write.
func (s *Store) Update(fn func(current *jsonx.Node) (*jsonx.Node, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.read()
	if err != nil {
		return err
	}
	next, err := fn(cur)
	if err != nil {
		return err
	}
	return s.writeLocked(next)
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("config: rename: %w", err)
	}
	ok = true
	return nil
}
