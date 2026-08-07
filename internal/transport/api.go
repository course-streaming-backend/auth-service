package transport

import (
	"github.com/course-streaming-backend/auth-service/db"
	"github.com/course-streaming-backend/auth-service/internal/service"
	"github.com/danielgtaylor/huma/v2"
)

type Api struct {
	api huma.API
	svc *service.AuthService
}

func InitAPI(api huma.API, q db.Querier) *Api {
	a := &Api{
		api: api,
		svc: service.InitAuthService(q),
	}
	a.registerRoutes()
	return a
}
