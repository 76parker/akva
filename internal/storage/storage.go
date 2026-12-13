package storage

type Storage struct {
	store map[string][]byte
}

func New() *Storage {
	return &Storage{store: make(map[string][]byte, 1024)}
}

func (s *Storage) Get(key []byte) (value []byte, found bool) {
	v, found := s.store[string(key)]
	return v, found
}

func (s *Storage) Set(key, value []byte) {
	s.store[string(key)] = value
}

func (s *Storage) Delete(keys ...[]byte) (deletedKeys int) {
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
	for _, key := range keys {
		if _, ok := s.store[string(key)]; ok {
			existingKeys++
		}
	}
	return existingKeys
}
