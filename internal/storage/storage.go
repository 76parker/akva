package storage

import "sync"

type Storage struct {
	store sync.Map
}

func New() *Storage {
	return &Storage{}
}

func (s *Storage) Get(key []byte) (value []byte, found bool) {
	v, found := s.store.Load(string(key))
	if !found {
		return nil, false
	}
	return v.([]byte), true
}

// Set takes ownership of value. Stored values and values returned by Get must not be modified.
func (s *Storage) Set(key, value []byte) {
	s.store.Store(string(key), value)
}

func (s *Storage) Delete(keys ...[]byte) (deletedKeys int) {
	for _, key := range keys {
		if _, ok := s.store.LoadAndDelete(string(key)); ok {
			deletedKeys++
		}
	}
	return deletedKeys
}

func (s *Storage) Exists(keys ...[]byte) (existingKeys int) {
	for _, key := range keys {
		if _, ok := s.store.Load(string(key)); ok {
			existingKeys++
		}
	}
	return existingKeys
}
