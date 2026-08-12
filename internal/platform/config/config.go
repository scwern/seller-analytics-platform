package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	PostgresDSN   string
	KafkaBrokers  []string
	HTTPAddr      string
	ConsumerGroup string
}

func Load(addrEnv string) (Config, error) {
	c := Config{
		PostgresDSN:   env("POSTGRES_DSN", "postgres://app:app@localhost:5432/seller_platform?sslmode=disable"),
		KafkaBrokers:  strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		HTTPAddr:      env(addrEnv, ":8080"),
		ConsumerGroup: env("ANALYTICS_CONSUMER_GROUP", "analytics-service-v1"),
	}
	if c.PostgresDSN == "" || len(c.KafkaBrokers) == 0 {
		return Config{}, fmt.Errorf("required configuration is empty")
	}
	return c, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
