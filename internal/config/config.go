package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Host           string
	Port           string
	AdsURL         string
	CRMURL         string
	SinkURL        string
	SinkSecret     string
	LogLevel       string
	HTTPTimeout    time.Duration
	MaxRetries     int
	RetryBackoff   time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Host:         getEnv("HOST", "0.0.0.0"),
		Port:         getEnv("PORT", "8080"),
		AdsURL:       getEnv("ADS_URL", "https://mocki.io/v1/9dcc2981-2bc8-465a-bce3-47767e1278e6"),
		CRMURL:       getEnv("CRM_URL", "https://mocki.io/v1/6a064f10-829d-432c-9f0d-24d5b8cb71c7"),
		SinkURL:      getEnv("SINK_URL", ""),
		SinkSecret:   getEnv("SINK_SECRET", ""),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		HTTPTimeout:  getDurationEnv("HTTP_TIMEOUT", 30*time.Second),
		MaxRetries:   getIntEnv("MAX_RETRIES", 3),
		RetryBackoff: getDurationEnv("RETRY_BACKOFF", 1*time.Second),
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
