package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Store menyimpan daftar link yang sudah pernah dilaporkan (dedupe).
type Store struct {
	Seen map[string]time.Time `json:"seen"`
}

func Load(path string) (*Store, error) {
	s := &Store{Seen: make(map[string]time.Time)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if s.Seen == nil {
		s.Seen = make(map[string]time.Time)
	}
	return s, nil
}

func (s *Store) HasSeen(link string) bool {
	_, ok := s.Seen[link]
	return ok
}

func (s *Store) Mark(link string) {
	s.Seen[link] = time.Now().UTC()
}

func (s *Store) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
