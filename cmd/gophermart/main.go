package main

import (
	"context"
	"errors"
	"log"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/SysoevAndrey/gophermart/internal/accrual"
	"github.com/SysoevAndrey/gophermart/internal/config"
	"github.com/SysoevAndrey/gophermart/internal/config/db"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/repository"
)

func main() {
	if err := config.ParseFlags(); err != nil {
		log.Fatal(err)
	}

	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := logger.Initialize(config.Config.LogLevel); err != nil {
		return err
	}

	var wg sync.WaitGroup

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conn, err := db.New(rootCtx)
	if err != nil {
		return err
	}

	storage := repository.NewDBStorage(conn)

	client := accrual.NewClient(config.Config.AccrualSystemAddress, time.Second)
	poller := accrual.NewPoller(client, storage)

	wg.Go(func() {
		poller.Run(rootCtx)
	})

	router := newRouter(storage)
	serverErr := runServer(rootCtx, router)
	err = errors.Join(err, serverErr)

	stop()
	wg.Wait()

	dbErr := conn.Close()
	err = errors.Join(err, dbErr)

	return err
}
