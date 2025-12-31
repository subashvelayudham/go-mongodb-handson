package config

import "os"

type Config struct {
	MongoURI               string
	MongoDatabase          string
	MongoAccountCollection string
	ApiPort                string
	CurrencyApiBaseUrl     string
}

func LoadConfig() *Config {
	cfg := &Config{
		MongoURI:               getEnv("MONGODB_URI"),
		MongoDatabase:          getEnv("MONGODB_DATABASE"),
		MongoAccountCollection: getEnv("MONGODB_ACCOUNT_COLLECTION"),
		ApiPort:                getEnv("API_PORT"),
		CurrencyApiBaseUrl:     getEnv("CURRENCY_API_BASE_URL"),
	}

	return cfg
}

func getEnv(key string) string {
	return os.Getenv(key)
}
