package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	ESHost             string
	Environment        string
	RedisHost          string
	RedisPort          string
	RedisPassword      string
	RedisDB            int
	EntryPoints        []string
	BotName            string
	MaxCrawlDepth      int
	MaxPagesToCrawl    int
	QueueSize          int
	MapSize            int
	MaximumWordsInPage int
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func toInt(s string, defaultVal int) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return num
}

func parseCommaSeparated(s string) []string {
	if s == "" {
		return []string{}
	}
	result := []string{}
	for _, item := range strings.Split(s, ",") {
		trimmed := strings.TrimSpace(item)
		println(trimmed)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}
	port := getEnv("PORT", "8080")
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}
	return &Config{
		Port:               port,
		ESHost:             getEnv("ES_HOST", "http://localhost:55002"),
		Environment:        getEnv("ENVIRONMENT", "development"),
		RedisHost:          getEnv("REDIS_HOST", "localhost"),
		RedisPort:          getEnv("REDIS_PORT", "6385"),
		RedisPassword:      getEnv("REDIS_PASSWORD", ""),
		RedisDB:            toInt(getEnv("REDIS_DB", "0"), 0),
		EntryPoints:        parseCommaSeparated(getEnv("ENTRY_POINTS", "")),
		BotName:            getEnv("BOT_NAME", "MyBot"),
		MaxCrawlDepth:      toInt(getEnv("MAX_CRAWL_DEPTH", "50"), 50),
		MaxPagesToCrawl:    toInt(getEnv("MAX_PAGES_TO_CRAWL", "500"), 500),
		QueueSize:          toInt(getEnv("QUEUE_SIZE", "50000"), 50000),
		MapSize:            toInt(getEnv("MAP_SIZE", "50000"), 50000),
		MaximumWordsInPage: toInt(getEnv("MAXIMUM_WORDS_IN_PAGE", "300"), 300),
	}
}
