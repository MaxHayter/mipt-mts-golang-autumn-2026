package main

import (
	"context"
	"crypto/rand"
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lecture10/07-interceptors/session"
)

type authServer struct {
	session.UnimplementedAuthCheckerServer

	mu       sync.RWMutex
	sessions map[string]*session.Session
}

func newAuthServer() *authServer {
	return &authServer{sessions: make(map[string]*session.Session)}
}

func (s *authServer) Create(_ context.Context, in *session.Session) (*session.SessionID, error) {
	if in.GetLogin() == "" {
		return nil, status.Error(codes.InvalidArgument, "login is empty")
	}
	id := rand.Text()
	s.mu.Lock()
	s.sessions[id] = &session.Session{Login: in.GetLogin(), UserAgent: in.GetUserAgent()}
	s.mu.Unlock()
	return &session.SessionID{Id: id}, nil
}

func (s *authServer) Check(_ context.Context, in *session.SessionID) (*session.Session, error) {
	s.mu.RLock()
	sess, ok := s.sessions[in.GetId()]
	s.mu.RUnlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "session %q not found", in.GetId())
	}
	return sess, nil
}

func (s *authServer) Delete(_ context.Context, in *session.SessionID) (*session.DeleteResponse, error) {
	s.mu.Lock()
	_, ok := s.sessions[in.GetId()]
	delete(s.sessions, in.GetId())
	s.mu.Unlock()
	return &session.DeleteResponse{Deleted: ok}, nil
}
