package main

import (
	"context"
	"log"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/accrual"
	"github.com/SysoevAndrey/gophermart/internal/config"
	"github.com/SysoevAndrey/gophermart/internal/config/db"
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

	ctx := context.Background()

	db, err := db.New(ctx)
	if err != nil {
		return err
	}

	storage := repository.NewDBStorage(db)

	router := newRouter(storage)

	client := accrual.NewClient(config.Config.AccrualSystemAddress, time.Second)
	poller := accrual.NewPoller(client, storage)

	go poller.Run(ctx)

	logger.Log.Info("server started", zap.String("address", config.Config.RunAddress))
	return router.Run(config.Config.RunAddress)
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
