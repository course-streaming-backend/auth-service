package main

import (
	"context"
	"log"
	"net"
	"time"

	"github.com/course-streaming-backend/auth-service/db"
	authv1 "github.com/course-streaming-backend/auth-service/gen/auth/v1"
	"github.com/course-streaming-backend/auth-service/internal/grpc"
	"github.com/course-streaming-backend/auth-service/internal/service"
	grpcpb "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type app struct {
	addr string
}

func (a *app) run() {
	listener, err := net.Listen("tcp", a.addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", a.addr, err)
	}

	pg := db.InitDB()
	querier := db.New(pg)
	svc := service.InitAuthService(querier)

	server := grpcpb.NewServer()

	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(server, healthSrv)
	authv1.RegisterAuthServiceServer(server, grpc.NewServer(svc, pg))

	go grpc.MonitorHealth(context.Background(), pg, healthSrv, 15*time.Second)

	log.Printf("auth service listening on %s", a.addr)
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
