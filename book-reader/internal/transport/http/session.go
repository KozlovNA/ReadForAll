package http

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

type SessionData struct {
	UserID   string
	Username string
}

type SessionManager struct {
	sessions map[string]SessionData
	mu       sync.RWMutex
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: make(map[string]SessionData)}
}

func (s *SessionManager) CreateSession(userID, username string) string {
	b := make([]byte, 16)
	rand.Read(b)
	token := hex.EncodeToString(b)

	s.mu.Lock()
	s.sessions[token] = SessionData{UserID: userID, Username: username}
	s.mu.Unlock()

	return token
}

func (s *SessionManager) GetUser(token string) (string, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, ok := s.sessions[token]
	return data.UserID, data.Username, ok
}

func (s *SessionManager) DeleteSession(token string) {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}
