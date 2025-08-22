# PricePulse

A scalable, real-time price tracking system for crypto, stocks, and commodities built on Google Cloud Platform.

## Architecture

PricePulse is designed as a cloud-native data pipeline with the following components:

- **Ingestion**: Cloud Run services that poll external APIs (Binance, Coinbase, Kraken, Alpha Vantage)
- **Message Queue**: Google Pub/Sub for reliable message delivery
- **Processing**: Apache Beam/Dataflow for data transformation and validation
- **Storage**: BigQuery (processed data) and Google Cloud Storage (raw data lake)
- **Serving**: REST API built with Go and Gin for data access

## Features

- Multi-source data ingestion from major exchanges and APIs
- Real-time processing with deduplication and validation
- Scalable storage with partitioned BigQuery tables
- RESTful API for price history and latest price queries
- Backfill capabilities for historical data recovery
- Comprehensive monitoring and logging

## Supported Data Sources

### Cryptocurrency
- **Binance**: BTCUSDT, ETHUSDT, ADAUSDT, DOTUSDT, LINKUSDT
- **Coinbase**: BTC-USD, ETH-USD, ADA-USD, DOT-USD, LINK-USD
- **Kraken**: XXBTZUSD, XETHZUSD, ADAUSD, DOTUSD, LINKUSD

### Stocks
- **Alpha Vantage**: AAPL, GOOGL, MSFT, TSLA, AMZN

## Quick Start

### Prerequisites

- Go 1.21+
- Google Cloud SDK
- Docker (for deployment)
- GCP Project with APIs enabled:
  - Pub/Sub API
  - BigQuery API
  - Cloud Storage API
  - Cloud Run API
  - Dataflow API

### Local Development

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd pricepulse
   ```

2. Set up the local environment:
   ```bash
   ./scripts/setup-local.sh
   ```

3. Configure your GCP credentials:
   ```bash
   gcloud auth application-default login
   ```

4. Update the `.env` file with your project ID and API keys

5. Start the services:
   ```bash
   # Terminal 1: Start ingestion service
   ./bin/ingestion

   # Terminal 2: Start API service
   ./bin/api
   ```

### Cloud Deployment

1. Ensure you have the necessary GCP permissions and Docker is configured for GCR

2. Deploy to Google Cloud Platform:
   ```bash
   ./scripts/deploy.sh YOUR_PROJECT_ID us-central1
   ```

## API Endpoints

### Health Check
```
GET /health
GET /api/v1/health
```

### Price History
```
GET /api/v1/prices/history?symbol=BTCUSDT&source=binance&start_time=2024-01-01T00:00:00Z&end_time=2024-01-02T00:00:00Z&limit=1000
```

### Latest Prices
```
GET /api/v1/prices/latest?symbol=BTCUSDT&source=binance&limit=10
```

### Supported Assets
```
GET /api/v1/assets/supported
```

## Backfill

To backfill historical data:

```bash
./bin/backfill -symbol=BTCUSDT -source=binance -start=2024-01-01T00:00:00Z -end=2024-01-02T00:00:00Z
```

## Configuration

Configuration is managed through environment variables. See the `.env` file for all available options.

Key configuration variables:
- `GCP_PROJECT_ID`: Your Google Cloud Project ID
- `PUBSUB_TOPIC_ID`: Pub/Sub topic for price data
- `BIGQUERY_DATASET`: BigQuery dataset name
- `ALPHAVANTAGE_API_KEY`: Alpha Vantage API key for stock data
- `RATE_LIMIT_PER_SECOND`: API request rate limit
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## Data Flow

1. **Ingestion Services** poll external APIs at configured intervals
2. **Raw data** is published to Pub/Sub with metadata
3. **Dataflow pipeline** consumes messages, validates, and deduplicates data
4. **Processed data** is stored in BigQuery for analytics
5. **Raw data** is archived to GCS for audit trails
6. **API service** provides access to processed data

## Monitoring

- Cloud Logging for application logs
- Cloud Monitoring for metrics and alerts
- BigQuery for data quality monitoring
- Pub/Sub metrics for message processing

## Development

### Project Structure

```
pricepulse/
├── cmd/                    # Application entry points
│   ├── api/               # REST API server
│   ├── ingestion/         # Data ingestion service
│   ├── dataflow/          # Dataflow processing pipeline
│   ├── backfill/          # Historical data backfill tool
│   └── pricepulse/        # Main CLI application
├── internal/              # Internal packages
│   ├── api/               # API handlers and routes
│   ├── clients/           # External API clients
│   ├── models/            # Data models
│   ├── processing/        # Data processing logic
│   ├── pubsub/            # Pub/Sub publisher/subscriber
│   └── storage/           # Storage clients (BigQuery, GCS)
├── pkg/                   # Public packages
│   ├── config/            # Configuration management
│   └── utils/             # Utility functions
├── deployments/           # Deployment configurations
│   ├── docker/            # Docker files
│   └── gcp/               # GCP resource definitions
└── scripts/               # Deployment and setup scripts
```

### Building

```bash
# Build all applications
go build ./...

# Build specific application
go build -o bin/api ./cmd/api
```

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## License

[Add your license information here]