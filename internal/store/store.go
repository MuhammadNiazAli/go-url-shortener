// Package store provides a thread-safe in-memory store for short URLs,
// with optional persistence to a JSON file on disk.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

// ErrNotFound is returned when a short code does not exist in the store.
var ErrNotFound = errors.New("store: short code not found")

// ErrCodeTaken is returned when trying to create a code that already exists.
var ErrCodeTaken = errors.New("store: short code already in use")

// Record represents a single shortened URL entry.
type Record struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	Clicks    int64     `json:"clicks"`
}

// Store is a thread-safe in-memory URL store, optionally backed by a JSON
// file for persistence across restarts.
type Store struct {
	mu       sync.RWMutex
	records  map[string]*Record
	filePath string
}

// New creates a Store. If filePath is non-empty, the store loads existing
// data from it on startup and persists on every write.
func New(filePath string) (*Store, error) {
	s := &Store{
		records:  make(map[string]*Record),
		filePath: filePath,
	}
	if filePath != "" {
		if err := s.load(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Create adds a new record for the given code/url pair.
func (s *Store) Create(code, url string) (*Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.records[code]; exists {
		return nil, ErrCodeTaken
	}

	rec := &Record{
		Code:      code,
		URL:       url,
		CreatedAt: time.Now().UTC(),
	}
	s.records[code] = rec

	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	return rec, nil
}

// Get returns the record for a code without incrementing the click count.
func (s *Store) Get(code string) (*Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.records[code]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *rec
	return &cp, nil
}

// Resolve returns the target URL for a code and increments its click count.
// This is the path used when a short link is actually visited.
func (s *Store) Resolve(code string) (*Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.records[code]
	if !ok {
		return nil, ErrNotFound
	}
	rec.Clicks++

	if err := s.persistLocked(); err != nil {
		return nil, err
	}
	cp := *rec
	return &cp, nil
}

// All returns a snapshot of every record, useful for a simple admin listing.
func (s *Store) All() []*Record {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Record, 0, len(s.records))
	for _, rec := range s.records {
		cp := *rec
		out = append(out, &cp)
	}
	return out
}

// persistLocked writes the current state to disk. Caller must hold s.mu.
func (s *Store) persistLocked() error {
	if s.filePath == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.records, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

// load reads existing state from disk, if the file exists.
func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, &s.records)
}
