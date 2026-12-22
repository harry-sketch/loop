package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	router := http.NewServeMux()

	router.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"All OK"}`))
	})

	server := http.Server{
		Addr:    ":6969",
		Handler: router,
	}

	slog.Info("Server is running")

	done := make(chan os.Signal, 1)

	signal.Notify(done, syscall.SIGTERM, os.Interrupt, syscall.SIGABRT, syscall.SIGINT)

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
