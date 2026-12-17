package main

import (
	"log"
	"net/http"

	"github.com/SysoevAndrey/gophermart/internal/config"
	"github.com/SysoevAndrey/gophermart/internal/config/db"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	if err := config.ParseFlags(); err != nil {
		log.Fatal(err)
	}

	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	if err := logger.Initialize(config.Config.LogLevel); err != nil {
		return err
	}

	_, err := db.NewDB()
	if err != nil {
		return err
	}

	router := newRouter()

	logger.Log.Info("server started", zap.String("address", config.Config.RunAddress))
	return router.Run(config.Config.RunAddress)
}

func newRouter() *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())

	r.POST("/ping", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "pong")
	})

	return r
}
