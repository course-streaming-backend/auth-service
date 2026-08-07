package main

import (
	"log"

	"github.com/course-streaming-backend/auth-service/db"
	"github.com/course-streaming-backend/auth-service/internal/transport"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

type app struct {
	Api  *transport.Api
	addr string
}

func (a *app) mount(engine *gin.Engine) {
	config := huma.DefaultConfig(
		"Course streaming backend - auth service",
		"1.0.0",
	)
	humaApi := humagin.New(engine, config)
	pg := db.InitDB()
	querier := db.New(pg)
	api := transport.InitAPI(humaApi, querier)
	a.Api = api
}

func (a *app) run() {
	engine := gin.Default()
	a.mount(engine)

	if err := engine.Run(a.addr); err != nil {
		log.Fatal(err)
	}
}
