package grpc

import (
	"context"
	"time"

	authv1 "github.com/course-streaming-backend/auth-service/gen/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) Health(ctx context.Context, _ *authv1.HealthRequest) (*authv1.HealthResponse, error) {
	resp := &authv1.HealthResponse{
		Status: "ok",
		DbOk:   true,
	}

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(pingCtx); err != nil {
		resp.Status = "degraded"
		resp.DbOk = false
	}

	return resp, nil
}

func (s *Server) Register(ctx context.Context, _ *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	return nil, status.Error(codes.Unimplemented, "register is not implemented yet")
}

func (s *Server) Login(ctx context.Context, _ *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	return nil, status.Error(codes.Unimplemented, "login is not implemented yet")
}
