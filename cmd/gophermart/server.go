package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/config"
	"github.com/SysoevAndrey/gophermart/internal/handler/auth"
	"github.com/SysoevAndrey/gophermart/internal/handler/balance"
	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/handler/orders"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/repository"
	"github.com/SysoevAndrey/gophermart/internal/service/hash"
	"github.com/SysoevAndrey/gophermart/internal/service/token"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func runServer(ctx context.Context, handler http.Handler) error {
	server := &http.Server{
		Addr:    config.Config.RunAddress,
		Handler: handler,
	}

	errorCh := make(chan error, 1)

	go func(errorCh chan<- error) {
		logger.Log.Info("server started", zap.String("address", config.Config.RunAddress))
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			logger.Log.Info("server was closed")
			return
		}
		if err != nil {
			errorCh <- err
			close(errorCh)
		}
	}(errorCh)

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errorCh:
		return err
	}
}

func newRouter(storage *repository.DBStorage) *gin.Engine {
	tokenManager := token.NewManager(config.Config.AuthKey)
	hasher := hash.Bcrypt{}

	authHandler := auth.NewHandler(storage, tokenManager, hasher)
	ordersHandler := orders.NewHandler(storage)
	balanceHandler := balance.NewHandler(storage)

	r := gin.New()

	r.Use(gin.Recovery(), middleware.Compress())

	public := r.Group("/api/user")

	public.POST("/register", authHandler.Register)
	public.POST("/login", authHandler.Login)

	private := r.Group("/api/user", middleware.Auth(tokenManager))

	private.GET("/orders", ordersHandler.GetOrders)
	private.POST("/orders", ordersHandler.CreateOrder)

	private.GET("/balance", balanceHandler.GetBalance)
	private.POST("/balance/withdraw", balanceHandler.Withdraw)
	private.GET("/withdrawals", balanceHandler.GetWithdrawals)

	return r
}
