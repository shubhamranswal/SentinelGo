package policy

import (
	"encoding/json"
	"os"
	"sync"
)

type RateLimit struct {
	Requests   int `json:"requests"`
	PerSeconds int `json:"per_seconds"`
}

type RolePolicy struct {
	Actions   []string   `json:"actions"`
	RateLimit *RateLimit `json:"rate_limit,omitempty"`
}

type Policy struct {
	Roles map[string]RolePolicy `json:"roles"`
}

type Store struct {
	mu   sync.RWMutex
	data Policy
}

func Load(path string) (*Store, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var p Policy
	if err := json.Unmarshal(bytes, &p); err != nil {
		return nil, err
	}

	return &Store{data: p}, nil
}

func (s *Store) GetRole(role string) (RolePolicy, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.data.Roles[role]
	return r, ok
}
