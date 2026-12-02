package main

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"lecture10/06-stream/watch/session"
)

func TestWatch(t *testing.T) {
	lis := bufconn.Listen(1 << 20)
	gs := grpc.NewServer()
	session.RegisterAuthCheckerServer(gs, newAuthServer())
	go gs.Serve(lis)
	t.Cleanup(gs.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	c := session.NewAuthCheckerClient(conn)
	ctx := t.Context()

	watch, err := c.Watch(ctx, &session.WatchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	// Подписка регистрируется на сервере асинхронно — ждём, пока она появится.
	time.Sleep(50 * time.Millisecond)

	id, err := c.Create(ctx, &session.Session{Login: "ivanov", UserAgent: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}

	for _, want := range []session.SessionEvent_Kind{session.SessionEvent_KIND_CREATED, session.SessionEvent_KIND_DELETED} {
		ev, err := watch.Recv()
		if err != nil || ev.GetKind() != want {
			t.Fatalf("Watch: %v, %v, want %v", ev, err, want)
		}
	}
}
