package service

import "github.com/course-streaming-backend/auth-service/db"

type AuthService struct {
	query db.Querier
}

func InitAuthService(q db.Querier) *AuthService {
	return &AuthService{query: q}
}
