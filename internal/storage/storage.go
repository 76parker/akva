package storage

import "sync"

type Storage struct {
	mu    sync.RWMutex
	store map[string][]byte
}

func New() *Storage {
	return &Storage{store: make(map[string][]byte, 1024)}
}

func (s *Storage) Get(key []byte) (value []byte, found bool) {
	s.mu.RLock()
	v, found := s.store[string(key)]
	s.mu.RUnlock()
	return v, found
}

// Set takes ownership of value. Stored values and values returned by Get must not be modified.
func (s *Storage) Set(key, value []byte) {
	s.mu.Lock()
	s.store[string(key)] = value
	s.mu.Unlock()
}

func (s *Storage) Delete(keys ...[]byte) (deletedKeys int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range keys {
		key := string(key)
		if _, ok := s.store[key]; ok {
			delete(s.store, key)
			deletedKeys++
		}
	}
	return deletedKeys
}

func (s *Storage) Exists(keys ...[]byte) (existingKeys int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, key := range keys {
		if _, ok := s.store[string(key)]; ok {
			existingKeys++
		}
	}
	return existingKeys
}
