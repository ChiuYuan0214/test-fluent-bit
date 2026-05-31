package tool

import (
	"log"
	"os"
	"time"
)

func DurationFromEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("invalid %s=%q, fallback to %s", key, value, fallback)
		return fallback
	}

	return duration
}
