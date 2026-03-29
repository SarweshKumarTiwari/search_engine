package crawler

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	pendingKey    = "crawler:queue:pending" // LIST  - urls to crawl
	visitedKey    = "crawler:visited"       // SET   - already crawled urls
	inProgressKey = "crawler:in_progress"   // SET   - currently being crawled
	lastRunKey    = "crawler:last_run"
)

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(addr, password string, db int) *RedisQueue {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal("redis connection failed:", err)
	}

	log.Println("redis connected")
	return &RedisQueue{client: client}
}

// Push adds a url to the pending queue only if not visited
func (r *RedisQueue) Push(ctx context.Context, url string) error {
	// SADD returns 0 if already exists, 1 if added
	// queueSize := config.Load().QueueSize
	added, err := r.client.SAdd(ctx, visitedKey, url).Result()
	if err != nil {
		return err
	}
	if added == 0 {
		return nil // already visited, skip
	}
	// length, err := r.client.LLen(ctx, pendingKey).Result()
	// if err != nil {
	// 	return err
	// }
	// if length > int64(queueSize) {
	// 	return nil // queue is full, skip adding more urls
	// }

	// push to pending list
	return r.client.LPush(ctx, pendingKey, url).Err()
}

// Pop pulls a url from the queue (blocks until one is available or ctx cancelled)
func (r *RedisQueue) Pop(ctx context.Context) (string, error) {
	// BRPOP blocks until an element is available
	result, err := r.client.BRPop(ctx, 2*time.Second, pendingKey).Result()
	if err != nil {
		return "", err
	}
	// result is [key, value]
	url := result[1]

	// mark as in-progress
	r.client.SAdd(ctx, inProgressKey, url)

	return url, nil
}

// MarkDone removes url from in-progress
func (r *RedisQueue) MarkDone(ctx context.Context, url string) {
	r.client.SRem(ctx, inProgressKey, url)
}

// MarkFailed puts url back to pending so it can be retried
func (r *RedisQueue) MarkFailed(ctx context.Context, url string) {
	r.client.SRem(ctx, inProgressKey, url)
	r.client.SRem(ctx, visitedKey, url) // remove from visited so it can be re-queued
	r.client.LPush(ctx, pendingKey, url)
	log.Println("url marked failed, re-queued:", url)
}

// Len returns number of pending urls
func (r *RedisQueue) Len(ctx context.Context) int64 {
	count, _ := r.client.LLen(ctx, pendingKey).Result()
	return count
}

// VisitedCount returns number of visited urls
func (r *RedisQueue) VisitedCount(ctx context.Context) int64 {
	count, _ := r.client.SCard(ctx, visitedKey).Result()
	return count
}

// RecoverInProgress moves any in-progress urls (from crashed session) back to pending
func (r *RedisQueue) RecoverInProgress(ctx context.Context) {
	urls, err := r.client.SMembers(ctx, inProgressKey).Result()
	if err != nil || len(urls) == 0 {
		return
	}
	log.Printf("recovering %d in-progress urls from last session", len(urls))
	for _, url := range urls {
		r.client.LPush(ctx, pendingKey, url)
	}
	r.client.Del(ctx, inProgressKey)
}

// SeedIfEmpty seeds the queue with entry points if pending queue is empty
func (r *RedisQueue) SeedIfEmpty(ctx context.Context, entryPoints []string) {
	count, _ := r.client.LLen(ctx, pendingKey).Result()
	if count == 0 {
		log.Printf("queue empty, seeding with %d entry points", len(entryPoints))
		// clear visited so we can re-crawl everything fresh
		r.client.Del(ctx, visitedKey)
		for _, entryPoint := range entryPoints {
			r.Push(ctx, entryPoint)
		}
	} else {
		log.Printf("resuming with %d pending urls", count)
	}
}

func ShouldRunToday(r *RedisQueue) bool {
	lastRun, err := r.client.Get(context.Background(), lastRunKey).Result()
	if err != nil {
		return true // key doesn't exist, so we haven't run today
	}
	// Check if the last run was today (you might want to adjust this logic based on your needs)
	return lastRun != time.Now().Format("2006-01-02")
}

func MarkRunToday(r *RedisQueue) {
	r.client.Set(context.Background(), lastRunKey, time.Now().Format("2006-01-02"), 24*time.Hour)
}
