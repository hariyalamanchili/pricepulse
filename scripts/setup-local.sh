#!/bin/bash

set -e

echo "Setting up local development environment for PricePulse..."

echo "Installing dependencies..."
go mod tidy

echo "Creating .env file..."
cat > .env << 'EOF'
# GCP Configuration
GCP_PROJECT_ID=pricepulse-dev
PUBSUB_TOPIC_ID=price-data
BIGQUERY_DATASET=price_data
GCS_BUCKET=pricepulse-raw-data

# API Configuration
BINANCE_API_URL=https://api.binance.com/api/v3
COINBASE_API_URL=https://api.exchange.coinbase.com
KRAKEN_API_URL=https://api.kraken.com/0/public
ALPHAVANTAGE_API_KEY=your_alphavantage_api_key_here
ALPHAVANTAGE_API_URL=https://www.alphavantage.co/query

# Rate Limiting
RATE_LIMIT_PER_SECOND=10
REQUEST_TIMEOUT=30s

# Processing Configuration
BATCH_SIZE=100
PROCESSING_TIMEOUT=5m
RETRY_ATTEMPTS=3
BACKOFF_MULTIPLIER=2.0

# Server Configuration
SERVER_PORT=8080
LOG_LEVEL=info
ENVIRONMENT=development

# Monitoring
ENABLE_METRICS=true
METRICS_PORT=9090
EOF

echo "Building applications..."
go build -o bin/ingestion ./cmd/ingestion
go build -o bin/api ./cmd/api
go build -o bin/backfill ./cmd/backfill
go build -o bin/dataflow ./cmd/dataflow
go build -o bin/pricepulse ./cmd/pricepulse

echo "Local setup complete!"
echo ""
echo "To start the services locally:"
echo "1. Set up your GCP credentials: gcloud auth application-default login"
echo "2. Update the .env file with your project ID and API keys"
echo "3. Run the ingestion service: ./bin/ingestion"
echo "4. Run the API service: ./bin/api"
echo ""
echo "API endpoints will be available at: http://localhost:8080"