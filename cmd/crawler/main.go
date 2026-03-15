package main

import (
	"context"
	"log"
	"sync"
	"time"

	"app/internal/api"
	"app/internal/config"
	"app/internal/crawler"
	"app/internal/repositories"
)

func main() {
	cfg := config.Load()

	go func() {
		repositories.Init()
		r := api.Routes()
		log.Printf("🚀 Server running on http://localhost%s", cfg.Port)
		r.Run(cfg.Port)
	}()

	// Scheduler: run crawler workers for 2 minutes once every 24 hours
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)

		queue := make(chan string, crawler.QueueSize)
		queue <- crawler.EntryPoint
		var wg sync.WaitGroup
		m := sync.Map{}

		workerCount := 5
		for w := 0; w < workerCount; w++ {
			wg.Add(1)
			go crawler.InitiateCrawlerBot(queue, &wg, &m, ctx)
		}

		// Wait until the 2-minute window ends
		<-ctx.Done()
		// allow workers to finish and then close the queue
		wg.Wait()
		cancel()
		close(queue)

		// Sleep until next run: 24h minus elapsed 2 minutes
		time.Sleep(24*time.Hour - 2*time.Minute)
	}
}
