package worker

import (
	"context"
	"log"
	"time"

	"github.com/balnuroraztai/assignment2/internal/server"
)

func Run(ctx context.Context, s *server.Server, done chan<- struct{}) {
	defer close(done)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			stats := s.Stats()

			log.Printf(
				"Requests: %d | Keys: %d",
				stats.Requests,
				stats.Keys,
			)

		case <-ctx.Done():
			log.Println("Worker stopped")
			return
		}
	}
}
