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

	"github.com/StevanFreeborn/go-grind/internal/handlers"
	"github.com/StevanFreeborn/go-grind/internal/middleware"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handlers.HealthCheck)

	loggingMiddleware := middleware.Logging(os.Stdout)
	loggingMux := loggingMiddleware(mux)

	const addr = ":2000"

	server := &http.Server{
		Addr:    addr,
		Handler: loggingMux,
	}

	go func() {
		log.Printf("Server listening at http://localhost%s\n", addr)

		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}

		log.Println("Stopped serving new connections.")
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)

	defer shutdownRelease()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP shutdown error: %v", err)
	}

	log.Println("Graceful shutdown complete.")
}
