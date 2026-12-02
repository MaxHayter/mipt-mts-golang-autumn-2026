package main

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// logging — аналог HTTP-middleware: обернули handler, замерили
// время, записали метод и код ответа.
func logging(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := handler(ctx, req)
	log.Printf("%s code=%s %v request-id=%v", info.FullMethod, status.Code(err), time.Since(start).Round(time.Microsecond), md.Get("x-request-id"))
	return resp, err
}

// auth пропускает запрос дальше, только если в metadata правильный токен.
func auth(token string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		if got := md.Get("access-token"); len(got) != 1 || got[0] != token {
			return nil, status.Error(codes.Unauthenticated, "bad access-token")
		}
		return handler(ctx, req)
	}
}

// flaky роняет каждый второй запрос с Unavailable — чтобы увидеть retry клиента.
func flaky() grpc.UnaryServerInterceptor {
	var n atomic.Int64
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if n.Add(1)%2 == 1 {
			return nil, status.Error(codes.Unavailable, "flaky: try again")
		}
		return handler(ctx, req)
	}
}

// streamLogging — то же для стримов: у них своя сигнатура, обёртка над всем
// стримом, а не над одним сообщением.
func streamLogging(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, ss)
	log.Printf("%s stream code=%s %v", info.FullMethod, status.Code(err), time.Since(start).Round(time.Millisecond))
	return err
}
