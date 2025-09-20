# Admira ETL Service

A Go-based ETL service that extracts data from Ads and CRM sources, transforms and joins the data, and exposes business metrics through a REST API.

## 🎯 Overview

This service integrates ad channel data (clicks, cost, impressions) with CRM data (opportunities/sales) to provide marketing and revenue insights including CPC, CPA, conversion rates, and ROAS.

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (optional)

### Running with Docker Compose (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd admira-etl

# Start the service
docker-compose up -d

# Check if the service is running
curl http://localhost:8080/healthz
```

### Running Locally

```bash
# Install dependencies
go mod download

# Copy environment configuration
cp env.example .env

# Run the service
go run ./cmd/main.go
```

### Using Make Commands

```bash
# Build the application
make build

# Run tests
make test

# Run with Docker Compose
make docker-run

# Stop Docker services
make docker-stop

# View logs
make logs
```

## 📊 API Endpoints

### Health Checks

- `GET /healthz` - Health check endpoint
- `GET /readyz` - Readiness check endpoint

### Data Ingestion

- `POST /api/v1/ingest/run?since=YYYY-MM-DD` - Run ETL process
  - Optional `since` parameter to filter data from a specific date
  - Returns ingestion status and record counts

### Metrics Queries

- `GET /api/v1/metrics/channel?from=YYYY-MM-DD&to=YYYY-MM-DD&channel=google_ads` - Get channel metrics
- `GET /api/v1/metrics/funnel?from=YYYY-MM-DD&to=YYYY-MM-DD&utm_campaign=back_to_school` - Get funnel metrics

#### Query Parameters

- `from` - Start date (YYYY-MM-DD format)
- `to` - End date (YYYY-MM-DD format)
- `channel` - Filter by ad channel (e.g., google_ads, facebook_ads)
- `campaign_id` - Filter by campaign ID
- `utm_campaign` - Filter by UTM campaign
- `utm_source` - Filter by UTM source
- `utm_medium` - Filter by UTM medium
- `limit` - Number of results to return (pagination)
- `offset` - Number of results to skip (pagination)

### Data Export

- `POST /api/v1/export/run?date=YYYY-MM-DD` - Export metrics for a specific date
  - Exports data to configured sink URL with HMAC signature

## 📈 Business Metrics

The service calculates the following key business metrics:

- **CPC (Cost Per Click)**: `total_cost / total_clicks`
- **CPA (Cost Per Acquisition)**: `total_cost / total_leads`
- **CVR Lead to Opportunity**: `total_opportunities / total_leads`
- **CVR Opportunity to Won**: `total_won / total_opportunities`
- **ROAS (Return on Ad Spend)**: `total_revenue / total_cost`

## 🔧 Configuration

Configure the service using environment variables (see `env.example`):

```bash
# Server Configuration
PORT=8080
HOST=0.0.0.0

# Data Sources
ADS_URL=https://mocki.io/v1/9dcc2981-2bc8-465a-bce3-47767e1278e6
CRM_URL=https://mocki.io/v1/6a064f10-829d-432c-9f0d-24d5b8cb71c7

# Export Configuration (Optional)
SINK_URL=
SINK_SECRET=

# Logging
LOG_LEVEL=info

# Timeouts and Retries
HTTP_TIMEOUT=30s
MAX_RETRIES=3
RETRY_BACKOFF=1s
```

## 📝 Example Usage

### 1. Ingest Data

```bash
# Ingest all data
curl -X POST http://localhost:8080/api/v1/ingest/run

# Ingest data from a specific date
curl -X POST "http://localhost:8080/api/v1/ingest/run?since=2025-08-01"
```

### 2. Query Channel Metrics

```bash
# Get Google Ads metrics for August 2025
curl "http://localhost:8080/api/v1/metrics/channel?from=2025-08-01&to=2025-08-31&channel=google_ads"

# Get metrics with pagination
curl "http://localhost:8080/api/v1/metrics/channel?limit=10&offset=0"
```

### 3. Query Funnel Metrics

```bash
# Get funnel metrics for a specific campaign
curl "http://localhost:8080/api/v1/metrics/funnel?utm_campaign=back_to_school&from=2025-08-01&to=2025-08-31"
```

### 4. Export Data

```bash
# Export metrics for a specific date
curl -X POST "http://localhost:8080/api/v1/export/run?date=2025-08-01"
```

## 🧪 Testing

Run the test suite:

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific test package
go test ./internal/transformer/...
```

## 🏗️ Architecture

The service follows a clean architecture pattern with the following layers:

- **Models**: Data structures and DTOs
- **Storage**: In-memory storage interface (easily replaceable with database)
- **Ingestion**: Data fetching and processing from external APIs
- **Transformer**: Business logic for data transformation and metrics calculation
- **Server**: HTTP API layer with Gin framework

### Data Flow

1. **Extract**: Fetch data from Ads and CRM APIs
2. **Transform**: Clean, normalize, and join data by UTM parameters
3. **Load**: Store processed data in memory
4. **Calculate**: Compute business metrics
5. **Expose**: Serve metrics via REST API

## 🔒 Security Features

- Request correlation IDs for tracing
- Structured logging with request context
- HMAC signature for data export
- Input validation and sanitization
- Division by zero protection in metrics calculation

## 🚨 Error Handling

The service implements robust error handling:

- **Network Errors**: Retry with exponential backoff
- **Timeout Handling**: Configurable HTTP timeouts
- **Data Validation**: Skip invalid records with logging
- **Graceful Degradation**: Continue processing even if some data is invalid

## 📊 Monitoring

- Health check endpoints for load balancer integration
- Structured logging with correlation IDs
- Request/response logging with timing information
- Error tracking and reporting

## 🔄 Idempotency

The ingestion process is idempotent:

- Re-running ingestion with the same parameters won't create duplicates
- Data is replaced rather than appended
- Safe to retry failed ingestion operations

## 🐳 Docker

The service is containerized with:

- Multi-stage build for optimized image size
- Non-root user for security
- Health checks
- Proper signal handling

## 📚 Development

### Project Structure

```
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── models/                 # Data models and DTOs
│   ├── storage/                # Storage interface and implementation
│   ├── ingestion/              # Data ingestion logic
│   ├── transformer/            # Data transformation and metrics
│   └── server/                 # HTTP server and API handlers
├── Dockerfile                  # Container definition
├── docker-compose.yml          # Local development setup
├── Makefile                    # Build and development commands
└── README.md                   # This file
```

### Adding New Features

1. Define data models in `internal/models/`
2. Implement business logic in appropriate layer
3. Add API endpoints in `internal/server/`
4. Write comprehensive tests
5. Update documentation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Submit a pull request

## 📄 License

This project is licensed under the MIT License.
