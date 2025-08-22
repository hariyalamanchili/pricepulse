package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type Config struct {
	// GCP Configuration
	ProjectID        string
	PubSubTopicID    string
	BigQueryDataset  string
	GCSBucket        string
	
	// API Configuration
	BinanceAPIURL      string
	CoinbaseAPIURL     string
	KrakenAPIURL       string
	AlphaVantageAPIKey string
	AlphaVantageAPIURL string
	
	// Rate Limiting
	RateLimitPerSecond int
	RequestTimeout     time.Duration
	
	// Processing Configuration
	BatchSize           int
	ProcessingTimeout   time.Duration
	RetryAttempts       int
	BackoffMultiplier   float64
	
	// Server Configuration
	ServerPort   string
	LogLevel     string
	Environment  string
	
	// Monitoring
	EnableMetrics bool
	MetricsPort   string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using environment variables")
	}

	config := &Config{
		ProjectID:          getEnv("GCP_PROJECT_ID", "pricepulse-dev"),
		PubSubTopicID:      getEnv("PUBSUB_TOPIC_ID", "price-data"),
		BigQueryDataset:    getEnv("BIGQUERY_DATASET", "price_data"),
		GCSBucket:          getEnv("GCS_BUCKET", "pricepulse-raw-data"),
		
		BinanceAPIURL:      getEnv("BINANCE_API_URL", "https://api.binance.com/api/v3"),
		CoinbaseAPIURL:     getEnv("COINBASE_API_URL", "https://api.exchange.coinbase.com"),
		KrakenAPIURL:       getEnv("KRAKEN_API_URL", "https://api.kraken.com/0/public"),
		AlphaVantageAPIKey: getEnv("ALPHAVANTAGE_API_KEY", ""),
		AlphaVantageAPIURL: getEnv("ALPHAVANTAGE_API_URL", "https://www.alphavantage.co/query"),
		
		RateLimitPerSecond: getEnvAsInt("RATE_LIMIT_PER_SECOND", 10),
		RequestTimeout:     getEnvAsDuration("REQUEST_TIMEOUT", "30s"),
		
		BatchSize:           getEnvAsInt("BATCH_SIZE", 100),
		ProcessingTimeout:   getEnvAsDuration("PROCESSING_TIMEOUT", "5m"),
		RetryAttempts:       getEnvAsInt("RETRY_ATTEMPTS", 3),
		BackoffMultiplier:   getEnvAsFloat("BACKOFF_MULTIPLIER", 2.0),
		
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
		Environment:  getEnv("ENVIRONMENT", "development"),
		
		EnableMetrics: getEnvAsBool("ENABLE_METRICS", true),
		MetricsPort:   getEnv("METRICS_PORT", "9090"),
	}

	return config, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return fallback
}

func getEnvAsFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return fallback
}

func getEnvAsDuration(key, fallback string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	duration, _ := time.ParseDuration(fallback)
	return duration
}