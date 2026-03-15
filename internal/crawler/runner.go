package crawler

import (
	"context"
	"sync"
)

func InitiateCrawlerBot(queue chan string, wg *sync.WaitGroup, m *sync.Map, ctx context.Context) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case url, ok := <-queue:
			if !ok {
				return
			}
			if url != "" {
				newLinks := crawlerBot(url)
				for _, link := range newLinks {
					_, loaded := m.Load(link)
					if loaded {
						continue
					}
					m.Store(link, true)
					select {
					case queue <- link:
					default:
					}
				}
			}
		}
	}
}
