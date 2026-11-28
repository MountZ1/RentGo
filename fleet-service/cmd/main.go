package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fleet-service/internal/database"
	"fleet-service/internal/server"
)

func main() {
	config, err := database.ConfigFromEnv()
	if err != nil {
		log.Fatalf("load database config: %v", err)
	}
	db, err := database.OpenMySQL(config)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("unwrap sql.DB: %v", err)
	}
	defer sqlDB.Close()

	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8081"
	}
	httpServer := &http.Server{
		Addr:              address,
		Handler:           server.New(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("fleet service listening on %s", address)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("run fleet service: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("shutdown fleet service: %v", err)
	}
}
