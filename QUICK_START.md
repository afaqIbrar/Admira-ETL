# Quick Start Guide

## Prerequisites

Before running the Admira ETL service, ensure you have the following installed:

1. **Go 1.21 or higher**

   ```bash
   # Install Go (macOS with Homebrew)
   brew install go

   # Verify installation
   go version
   ```

2. **Docker and Docker Compose** (recommended)

   ```bash
   # Install Docker Desktop
   # Download from: https://www.docker.com/products/docker-desktop

   # Verify installation
   docker --version
   docker-compose --version
   ```

## Running the Service

### Option 1: Docker Compose (Recommended)

```bash
# Navigate to the project directory
cd "/Users/mac/Documents/github/Go ETL"

# Start the service
docker-compose up -d

# Check if the service is running
curl http://localhost:8080/healthz

# View logs
docker-compose logs -f

# Stop the service
docker-compose down
```

### Option 2: Local Go Installation

```bash
# Navigate to the project directory
cd "/Users/mac/Documents/github/Go ETL"

# Install dependencies
go mod download

# Copy environment configuration
cp env.example .env

# Run the service
go run ./cmd/main.go
```

## Testing the Service

Once the service is running, you can test it with the following commands:

### 1. Health Check

```bash
curl http://localhost:8080/healthz
```

### 2. Ingest Data

```bash
# Ingest all data
curl -X POST http://localhost:8080/api/v1/ingest/run

# Ingest data from a specific date
curl -X POST "http://localhost:8080/api/v1/ingest/run?since=2025-08-01"
```

### 3. Query Metrics

```bash
# Get channel metrics
curl "http://localhost:8080/api/v1/metrics/channel?from=2025-08-01&to=2025-08-31&channel=google_ads"

# Get funnel metrics
curl "http://localhost:8080/api/v1/metrics/funnel?utm_campaign=back_to_school&from=2025-08-01&to=2025-08-31"
```

### 4. Export Data

```bash
curl -X POST "http://localhost:8080/api/v1/export/run?date=2025-08-01"
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Troubleshooting

### Common Issues

1. **Port 8080 already in use**

   ```bash
   # Change the port in docker-compose.yml or .env file
   PORT=8081
   ```

2. **Docker build fails**

   ```bash
   # Clean Docker cache
   docker system prune -a

   # Rebuild
   docker-compose build --no-cache
   ```

3. **Go module issues**

   ```bash
   # Clean module cache
   go clean -modcache

   # Re-download dependencies
   go mod download
   ```

### Logs and Debugging

```bash
# View service logs
docker-compose logs -f admira-etl

# Check service status
docker-compose ps

# Access container shell
docker-compose exec admira-etl sh
```

## Next Steps

1. Review the [README.md](README.md) for detailed API documentation
2. Check [SYSTEM_DESIGN.md](SYSTEM_DESIGN.md) for architecture details
3. Explore the codebase in the `internal/` directory
4. Run the test suite to verify functionality
5. Customize configuration in the `.env` file

## Support

If you encounter any issues:

1. Check the logs for error messages
2. Verify all prerequisites are installed
3. Ensure the external APIs are accessible
4. Review the configuration settings
