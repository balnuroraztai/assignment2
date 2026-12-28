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

	"github.com/balnuroraztai/assignment2/internal/server"
	"github.com/balnuroraztai/assignment2/internal/store"
	"github.com/balnuroraztai/assignment2/internal/worker"
)

func main() {
	data := store.NewStore[string, string]()
	s := server.NewServer(data)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	done := make(chan struct{})

	go worker.Run(ctx, s, done)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: s.Routes(),
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Println("Server started on port 8080")
		serverErr <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Println("Server error:", err)
		}
	}

	stop()

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Println("Shutdown error:", err)
		if err := httpServer.Close(); err != nil {
			log.Println("Close error:", err)
		}
	}

	<-done

	log.Println("Server stopped gracefully")
}
