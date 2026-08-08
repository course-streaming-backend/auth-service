package grpc

import (
	"github.com/course-streaming-backend/auth-service/gen/auth/v1"
	"github.com/course-streaming-backend/auth-service/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Server implements the auth.v1.AuthService gRPC contract
type Server struct {
	authv1.UnimplementedAuthServiceServer
	svc  *service.AuthService
	pool *pgxpool.Pool
}

func NewServer(svc *service.AuthService, pool *pgxpool.Pool) *Server {
	return &Server{
		svc:  svc,
		pool: pool,
	}
}
