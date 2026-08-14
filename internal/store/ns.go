package store

import "sync"

type Store struct {
	mu   sync.Mutex
	data map[string]map[string]string
}

func New() *Store { return &Store{data: map[string]map[string]string{}} }


func (s *Store) Put(ns, key, val string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// BUG: 未确保 ns map 已初始化
	s.data[ns][key] = val
}


func (s *Store) Get(ns, key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.data[ns]
	if !ok {
		return "", false
	}
	v, ok := m[key]
	return v, ok
}
