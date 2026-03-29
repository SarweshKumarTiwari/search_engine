package main

import (
	"app/internal/api"
	"app/internal/config"
	"app/internal/crawler"
	"app/internal/repositories"
	"context"
	"log"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

var rq *crawler.RedisQueue

func main() {
	cfg := config.Load()
	crawler.SetBotName(cfg.BotName)

	// init redis queue once
	redisAddr := cfg.RedisHost + ":" + cfg.RedisPort
	rq = crawler.NewRedisQueue(redisAddr, cfg.RedisPassword, cfg.RedisDB)

	// start server once, runs forever
	go func() {
		repositories.Init()
		r := api.Routes()
		log.Printf("🚀 Server running on http://localhost%s", cfg.Port)
		r.Run(cfg.Port)
	}()

	// run immediately on startup
	runCrawlers(rq, cfg.EntryPoints)

	// then run every day at midnight
	c := cron.New()
	c.AddFunc("0 0 * * *", func() {
		runCrawlers(rq, cfg.EntryPoints)
	})
	c.Start()

	// keep main alive
	select {}
}

func runCrawlers(rq *crawler.RedisQueue, entryPoints []string) {
	if !crawler.ShouldRunToday(rq) {
		log.Println("Skipping crawl session - already run today")
		return
	}
	crawler.MarkRunToday(rq)
	log.Println("--- crawl session starting ---")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// recover any urls that were in-progress when last session crashed
	rq.RecoverInProgress(ctx)

	// seed queue if empty, otherwise resume from where we left off
	rq.SeedIfEmpty(ctx, entryPoints)

	log.Printf("pending urls: %d | visited: %d", rq.Len(ctx), rq.VisitedCount(ctx))

	var wg sync.WaitGroup
	for w := 0; w < 5; w++ {
		wg.Add(1)
		go crawler.InitiateCrawlerBot(ctx, rq, &wg)
	}

	wg.Wait()

	log.Printf("--- crawl session done | pending: %d | visited: %d ---",
		rq.Len(ctx), rq.VisitedCount(ctx))
}
