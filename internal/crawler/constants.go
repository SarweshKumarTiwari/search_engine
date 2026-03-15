package crawler

import "strings"

const (
	EntryPoint         = "https://go.dev"
	BotName            = "MyBot"
	MaxCrawlDepth      = 10
	MaxPagesToCrawl    = 1000
	QueueSize          = 10
	MapSize            = 10000
	MaximumWordsInPage = 500
)

var permissionForUserAgents = []string{"*", BotName}

func isAllowed(url string) bool {
	for _, path := range permissionForUserAgents {
		if strings.Contains(url, path) {
			return true
		}
	}
	return false
}
