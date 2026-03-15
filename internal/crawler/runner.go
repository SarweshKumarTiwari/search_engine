package crawler

import "sync"

func InitiateCrawlerBot(queue chan string, wg *sync.WaitGroup, m *sync.Map) {
	println("working")
	for url := range queue {
		if url != "" {
			println("crawling url:", url)
			newLinks := crawlerBot(url)
			for _, link := range newLinks {
				_, loaded := m.Load(link)
				if loaded {
					println(loaded, link, "already visited, skipping")
					continue
				}
				m.Store(link, true)
				select {
				case queue <- link:
				default:
					println("Queue is full, skipping link:", link)
				}
			}
		}
	}
	wg.Done()
	// close(queue)

}
