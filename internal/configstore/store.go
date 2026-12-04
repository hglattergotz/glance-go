// Package configstore reads and writes data/config.json.
// Writes are atomic and serialized. A partial write cannot land,
// and two overlapping updates cannot drop each other's keys.
package configstore

import (
	"bytes"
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

// Open prepares the store. A missing or empty config file is written from example
// when that file exists, otherwise from the embedded seed. Either way, a module
// that is not an object is filled from the seed. An existing module object is kept.
func Open(path, example string) *Store {
	return &Store{path: path, example: example}
}

// Path returns the config file path.
func (s *Store) Path() string { return s.path }

// Get returns the cached config. A missing file is seeded before the cache is filled.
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
// A missing or empty file is written first. A config that is not JSON is an error.
func (s *Store) Load() (*jsonx.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

func (s *Store) read() (*jsonx.Node, error) {
	data, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return s.create()
	}
	n, err := jsonx.Parse(data)
	if err != nil {
		return nil, err
	}
	if n.IsObject() && fillMissingModules(n) {
		if werr := s.writeLocked(n); werr != nil {
			return nil, werr
		}
	}
	return n, nil
}

// create writes the first config. The example file wins when it is present,
// and the embedded seed supplies any module the example does not have.
func (s *Store) create() (*jsonx.Node, error) {
	var n *jsonx.Node
	if s.example != "" {
		ex, err := os.ReadFile(s.example)
		if err == nil && len(bytes.TrimSpace(ex)) > 0 {
			n, err = jsonx.Parse(ex)
			if err != nil {
				return nil, err
			}
		}
	}
	if n == nil || !n.IsObject() {
		n = seedDocument()
	}
	fillMissingModules(n)
	if err := s.writeLocked(n); err != nil {
		return nil, err
	}
	return n, nil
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
