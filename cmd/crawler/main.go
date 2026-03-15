package main

import (
	"app/internal/api"
	"app/internal/config"
	"app/internal/crawler"
	"app/internal/repositories"
	"log"
	"sync"
)

func main() {
	cfg := config.Load()
	queue := make(chan string, crawler.QueueSize)
	queue <- crawler.EntryPoint
	var wg sync.WaitGroup
	m := sync.Map{}
	for w := 0; w < 5; w++ {
		println("intiated workers")
		wg.Add(1)
		go crawler.InitiateCrawlerBot(queue, &wg, &m)
	}
	go func() {
		repositories.Init()
		r := api.Routes()
		log.Printf("🚀 Server running on http://localhost%s", cfg.Port)
		r.Run(cfg.Port)
	}()
	wg.Wait()
}
