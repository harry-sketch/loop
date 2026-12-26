package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/harry-sketch/loop/internals/config"
	"github.com/harry-sketch/loop/internals/db"
	"github.com/harry-sketch/loop/internals/handlers"
	"github.com/harry-sketch/loop/internals/middleware"
)

func main() {

	config := config.MustLoad()

	db, dbErr := db.Connect(config.DATABASE_URL)

	if dbErr != nil {
		log.Fatalf("main.db.connect %v,", dbErr)
	}

	fmt.Println("Database Connected...")

	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})

	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	lh := handlers.NewListingHandler(db, logger)

	router := http.NewServeMux()

	router.HandleFunc("GET /healthz", handlers.Health)
	router.HandleFunc("GET /listings", lh.List)
	router.HandleFunc("DELETE /listings/{id}", lh.Delete)
	router.HandleFunc("POST /listings", lh.Create)

	fmt.Println("Starting API Server...")

	handler := middleware.RequestId(router)

	server := http.Server{
		Addr:         ":" + config.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	slog.Info("Server is running on", "port", config.Port)

	done := make(chan os.Signal, 1)

	signal.Notify(done, syscall.SIGTERM, os.Interrupt, syscall.SIGINT)

	go func() {
		if serverErr := server.ListenAndServe(); serverErr != nil {
			log.Fatalf("Failed in starting server %v", serverErr)
		}
	}()

	<-done

	ctx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancelFunc()

	if serverShutdownErr := server.Shutdown(ctx); serverShutdownErr != nil {
		log.Fatal("Error in shutdowing server")
	}

	slog.Info("Server shutdown gracefully")

}
