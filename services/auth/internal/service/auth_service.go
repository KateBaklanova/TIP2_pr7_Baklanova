package service

import (
	"sync"
)

type AuthService struct {
	mu       sync.RWMutex
	sessions map[string]string // sessionID -> userID
}

func NewAuthService() *AuthService {
	return &AuthService{
		sessions: make(map[string]string),
	}
}

func (s *AuthService) CreateSession(sessionID, userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sessionID] = userID
}

func (s *AuthService) VerifySession(sessionID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	userID, ok := s.sessions[sessionID]
	return userID, ok
}

func (s *AuthService) VerifyToken(token string) (bool, string) {
	userID, ok := s.VerifySession(token)
	return ok, userID
}
