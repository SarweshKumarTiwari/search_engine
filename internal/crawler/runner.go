package crawler

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/redis/go-redis/v9"
)

func InitiateCrawlerBot(ctx context.Context, rq *RedisQueue, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			log.Println("worker recovered from panic:", r)
		}
	}()

	log.Println("worker started")

	for {
		// check context before popping
		if ctx.Err() != nil {
			log.Println("context done, worker exiting")
			return
		}

		url, err := rq.Pop(ctx)
		if err != nil {
			if errors.Is(err, redis.Nil) {
				// BRPOP timed out (no urls in queue), loop and check ctx again
				continue
			}
			if ctx.Err() != nil {
				// context cancelled during pop, clean exit
				return
			}
			log.Println("pop error:", err)
			continue
		}

		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Println("panic while crawling:", url, "error:", r)
					rq.MarkFailed(ctx, url)
				}
			}()

			log.Println("crawling:", url)
			newLinks := crawlerBot(url)

			if newLinks == nil {
				rq.MarkFailed(ctx, url)
				return
			}

			// push discovered links to redis queue
			for _, link := range newLinks {
				if err := rq.Push(ctx, link); err != nil {
					log.Println("failed to push link:", link, err)
				}
			}

			rq.MarkDone(ctx, url)
			log.Printf("done: %s | pending: %d | visited: %d",
				url, rq.Len(ctx), rq.VisitedCount(ctx))
		}()
	}
}
