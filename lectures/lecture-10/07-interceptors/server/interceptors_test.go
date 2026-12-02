package main

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuth(t *testing.T) {
	info := &grpc.UnaryServerInfo{FullMethod: "/session.v1.AuthChecker/Check"}
	called := false
	handler := func(context.Context, any) (any, error) { called = true; return "ok", nil }
	interceptor := auth("secret")

	for _, tc := range []struct {
		name  string
		md    metadata.MD
		want  codes.Code
		reach bool
	}{
		{"без токена", nil, codes.Unauthenticated, false},
		{"чужой токен", metadata.Pairs("access-token", "wrong"), codes.Unauthenticated, false},
		{"верный токен", metadata.Pairs("access-token", "secret"), codes.OK, true},
	} {
		called = false
		ctx := metadata.NewIncomingContext(context.Background(), tc.md)
		_, err := interceptor(ctx, nil, info, handler)
		if status.Code(err) != tc.want || called != tc.reach {
			t.Errorf("%s: code=%s handler=%v, want %s handler=%v", tc.name, status.Code(err), called, tc.want, tc.reach)
		}
	}
}
