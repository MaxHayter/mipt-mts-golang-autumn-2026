package main

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"lecture10/05-grpc/session"
)

func dial(t *testing.T, srv *authServer) session.AuthCheckerClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	gs := grpc.NewServer()
	session.RegisterAuthCheckerServer(gs, srv)
	go gs.Serve(lis)
	t.Cleanup(gs.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return session.NewAuthCheckerClient(conn)
}

func TestLifecycle(t *testing.T) {
	c := dial(t, newAuthServer(0))
	ctx := t.Context()

	id, err := c.Create(ctx, &session.Session{Login: "ivanov", UserAgent: "test"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.Check(ctx, id)
	if err != nil || got.GetLogin() != "ivanov" {
		t.Fatalf("Check = %v, %v", got, err)
	}
	if _, err := c.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Check(ctx, id); status.Code(err) != codes.NotFound {
		t.Fatalf("Check после Delete: %v, want NotFound", err)
	}
	if _, err := c.Create(ctx, &session.Session{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Create без логина: %v, want InvalidArgument", err)
	}
}

func TestDeadline(t *testing.T) {
	c := dial(t, newAuthServer(time.Second))
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := c.Check(ctx, &session.SessionID{Id: "x"})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("клиент ждал %v — дедлайн не сработал", time.Since(start))
	}
}
