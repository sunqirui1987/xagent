package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"sync"
)

// FileJSON is a Store backed by a JSON object map on disk (string keys and values).
// Writes replace the whole file on each Put (suitable for small state); not optimized for high churn.
type FileJSON struct {
	path string
	mu   sync.RWMutex
	m    map[string]string
}

// OpenFileJSON loads path into memory if it exists; a missing file starts empty.
func OpenFileJSON(path string) (*FileJSON, error) {
	f := &FileJSON{path: path, m: make(map[string]string)}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return f, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return f, nil
	}
	if err := json.Unmarshal(b, &f.m); err != nil {
		return nil, err
	}
	if f.m == nil {
		f.m = make(map[string]string)
	}
	return f, nil
}

// Put implements Store.
func (f *FileJSON) Put(ctx context.Context, key, value string) error {
	_ = ctx
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.m == nil {
		f.m = make(map[string]string)
	}
	f.m[key] = value
	return f.saveLocked()
}

// Get implements Store.
func (f *FileJSON) Get(ctx context.Context, key string) (string, bool) {
	_ = ctx
	if f == nil {
		return "", false
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	v, ok := f.m[key]
	return v, ok
}

func (f *FileJSON) saveLocked() error {
	b, err := json.MarshalIndent(f.m, "", "  ")
	if err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}
