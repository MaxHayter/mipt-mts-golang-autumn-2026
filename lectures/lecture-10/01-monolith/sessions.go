package main

import (
	"crypto/rand"
	"sync"
)

type Session struct {
	Login     string
	UserAgent string
}

type SessionID struct {
	ID string
}

type Manager struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

func NewManager() *Manager {
	return &Manager{sessions: make(map[string]Session)}
}

func (m *Manager) Create(s Session) SessionID {
	id := SessionID{ID: rand.Text()}
	m.mu.Lock()
	m.sessions[id.ID] = s
	m.mu.Unlock()
	return id
}

func (m *Manager) Check(id SessionID) (Session, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[id.ID]
	return s, ok
}

func (m *Manager) Delete(id SessionID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.sessions[id.ID]
	delete(m.sessions, id.ID)
	return ok
}
