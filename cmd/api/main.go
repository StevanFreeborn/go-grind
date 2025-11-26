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
	"github.com/StevanFreeborn/go-grind/internal/models/coffee"
	"github.com/StevanFreeborn/go-grind/internal/persistence/store"
)

func main() {
	mux := http.NewServeMux()

	store := store.NewMemoryStore[coffee.Coffee]()
	coffeeHandler := handlers.NewCoffeeHandler(store)

	mux.HandleFunc("GET /health", handlers.HealthCheck)
	mux.HandleFunc("POST /coffees", coffeeHandler.Create)
	mux.HandleFunc("GET /coffees", coffeeHandler.GetAll)
	mux.HandleFunc("GET /coffees/{id}", coffeeHandler.Get)
	mux.HandleFunc("PUT /coffees/{id}", coffeeHandler.Replace)
	mux.HandleFunc("DELETE /coffees/{id}", coffeeHandler.Remove)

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
