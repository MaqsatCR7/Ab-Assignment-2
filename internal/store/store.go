package store

import "sync"

// Store is a generic, thread-safe in-memory key-value store
type Store[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

// NewStore creates and initializes a new empty Store
func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{
		data: make(map[K]V),
	}
}

// Set adds or updates a key-value pair Uses Lock because it mutates the map
func (s *Store[K, V]) Set(k K, v V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
}

// Get retrieves a value by key Uses RLock because it only reads
func (s *Store[K, V]) Get(k K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[k]
	return v, ok
}

// Delete removes a key-value pair and reports whether the key existed
func (s *Store[K, V]) Delete(k K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[k]; !ok {
		return false
	}
	delete(s.data, k)
	return true
}

// Snapshot returns a copy of the internal map so callers cannot mutate it directly
func (s *Store[K, V]) Snapshot() map[K]V {
	s.mu.RLock()
	defer s.mu.RUnlock()
	copyMap := make(map[K]V, len(s.data))
	for k, v := range s.data {
		copyMap[k] = v
	}
	return copyMap
}
