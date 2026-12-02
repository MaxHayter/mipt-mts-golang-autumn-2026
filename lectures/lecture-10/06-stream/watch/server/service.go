package main

import (
	"context"
	"crypto/rand"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lecture10/06-stream/watch/session"
)

type authServer struct {
	session.UnimplementedAuthCheckerServer

	mu       sync.RWMutex
	sessions map[string]*session.Session
	watchers map[chan *session.SessionEvent]struct{}
}

func newAuthServer() *authServer {
	return &authServer{
		sessions: make(map[string]*session.Session),
		watchers: make(map[chan *session.SessionEvent]struct{}),
	}
}

func (s *authServer) Create(_ context.Context, in *session.Session) (*session.SessionID, error) {
	if in.GetLogin() == "" {
		return nil, status.Error(codes.InvalidArgument, "login is empty")
	}
	id := rand.Text()
	s.mu.Lock()
	s.sessions[id] = &session.Session{Login: in.GetLogin(), UserAgent: in.GetUserAgent()}
	s.mu.Unlock()
	s.publish(&session.SessionEvent{Kind: session.SessionEvent_KIND_CREATED, Id: id, Login: in.GetLogin()})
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
	sess, ok := s.sessions[in.GetId()]
	delete(s.sessions, in.GetId())
	s.mu.Unlock()
	if ok {
		s.publish(&session.SessionEvent{Kind: session.SessionEvent_KIND_DELETED, Id: in.GetId(), Login: sess.Login})
	}
	return &session.DeleteResponse{Deleted: ok}, nil
}

// Watch — server-stream: один запрос, дальше сервер шлёт события, пока
// клиент не отключится.
func (s *authServer) Watch(_ *session.WatchRequest, stream grpc.ServerStreamingServer[session.SessionEvent]) error {
	ch := make(chan *session.SessionEvent, 16)
	s.mu.Lock()
	s.watchers[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.watchers, ch)
		s.mu.Unlock()
	}()

	for {
		select {
		case ev := <-ch:
			if err := stream.Send(ev); err != nil {
				return err
			}
		case <-stream.Context().Done():
			return nil
		}
	}
}

func (s *authServer) publish(ev *session.SessionEvent) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.watchers {
		select {
		case ch <- ev:
		default: // медленный подписчик теряет события; нужна гарантия — шина из лекции 9
		}
	}
}
