package main

import (
	"crypto/rand"
	"errors"
	"sync"
)

type Session struct {
	Login     string
	UserAgent string
}

type SessionID struct {
	ID string
}

type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

func NewSessionManager() *SessionManager {
	return &SessionManager{sessions: make(map[string]Session)}
}

// Правило net/rpc: экспортируемый метод, два аргумента (запрос и указатель
// на ответ), результат — только error.
func (m *SessionManager) Create(in Session, out *SessionID) error {
	id := SessionID{ID: rand.Text()}
	m.mu.Lock()
	m.sessions[id.ID] = in
	m.mu.Unlock()
	*out = id
	return nil
}

func (m *SessionManager) Check(in SessionID, out *Session) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[in.ID]
	if !ok {
		return errors.New("session not found")
	}
	*out = s
	return nil
}

func (m *SessionManager) Delete(in SessionID, out *bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, *out = m.sessions[in.ID]
	delete(m.sessions, in.ID)
	return nil
}
