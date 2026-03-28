package store

import "sync"

type Profile struct {
	Name      string
	CSRFToken string
}

type ProfileStore struct {
	mu       sync.RWMutex
	profiles map[string]*Profile
}

func NewProfileStore() *ProfileStore {
	return &ProfileStore{
		profiles: make(map[string]*Profile),
	}
}

func (s *ProfileStore) Get(sessionID string) (*Profile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.profiles[sessionID]
	return p, ok
}

func (s *ProfileStore) Save(sessionID string, profile *Profile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.profiles[sessionID] = profile
}

func (s *ProfileStore) UpdateName(sessionID, name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.profiles[sessionID]
	if !ok {
		return false
	}
	p.Name = name
	return true
}
