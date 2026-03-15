package config

type Config struct {
	Port        string
	ESHost      string
	Environment string
}

func Load() *Config {
	return &Config{
		Port:        ":8080",
		ESHost:      "http://localhost:9200",
		Environment: "development",
	}
}
