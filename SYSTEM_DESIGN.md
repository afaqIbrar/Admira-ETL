# System Design Document

## Overview

This document outlines the system design decisions and architecture for the Admira ETL service, addressing scalability, reliability, and maintainability considerations.

## 1. Architecture Overview

### High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   External      │    │   Admira ETL    │    │   External      │
│   Ads API       │───▶│     Service     │◀───│   CRM API       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │   REST API      │
                       │   Consumers     │
                       └─────────────────┘
```

### Component Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Server Layer                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │   Health    │  │  Ingestion  │  │   Metrics   │         │
│  │   Checks    │  │   Handler   │  │   Handler   │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
├─────────────────────────────────────────────────────────────┤
│                    Business Logic Layer                     │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │  Ingestor   │  │ Transformer │  │  Exporter   │         │
│  │             │  │             │  │             │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
├─────────────────────────────────────────────────────────────┤
│                      Storage Layer                          │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐         │
│  │    Ads      │  │     CRM     │  │   Metrics   │         │
│  │   Storage   │  │   Storage   │  │   Storage   │         │
│  └─────────────┘  └─────────────┘  └─────────────┘         │
└─────────────────────────────────────────────────────────────┘
```

## 2. Design Decisions

### 2.1 Storage Strategy

**Decision**: In-memory storage for MVP
**Rationale**:

- Simplicity for initial implementation
- Fast access for metrics calculation
- Easy to replace with persistent storage later
- Suitable for small to medium datasets

**Future Considerations**:

- PostgreSQL for persistent storage
- Redis for caching frequently accessed metrics
- Data partitioning by date for large datasets

### 2.2 Data Processing Strategy

**Decision**: Synchronous ETL with in-memory processing
**Rationale**:

- Simpler error handling and debugging
- Immediate feedback on data quality issues
- Easier to implement idempotency
- Suitable for batch processing requirements

**Future Considerations**:

- Asynchronous processing with message queues (Kafka/RabbitMQ)
- Stream processing for real-time metrics
- Micro-batching for better throughput

### 2.3 API Design

**Decision**: RESTful API with query parameters for filtering
**Rationale**:

- Standard HTTP semantics
- Easy to test and debug
- Good caching support
- Familiar to API consumers

**Future Considerations**:

- GraphQL for more flexible queries
- gRPC for internal service communication
- WebSocket for real-time updates

### 2.4 Error Handling Strategy

**Decision**: Fail-fast with detailed error messages
**Rationale**:

- Easier debugging and monitoring
- Clear error boundaries
- Prevents data corruption
- Good user experience with meaningful errors

## 3. Scalability Considerations

### 3.1 Horizontal Scaling

**Current Limitations**:

- In-memory storage is not shared across instances
- No distributed processing capabilities

**Scaling Strategies**:

1. **Stateless Service**: Each instance can handle any request
2. **Load Balancer**: Distribute requests across multiple instances
3. **Shared Storage**: Replace in-memory with distributed storage
4. **Data Partitioning**: Split data by date or region

### 3.2 Performance Optimization

**Current Optimizations**:

- In-memory data access
- Efficient data structures for filtering
- Pagination for large result sets

**Future Optimizations**:

- Database indexing on frequently queried fields
- Caching layer for computed metrics
- Data pre-aggregation for common queries
- Connection pooling for external APIs

## 4. Reliability and Fault Tolerance

### 4.1 External API Resilience

**Current Implementation**:

- Retry mechanism with exponential backoff
- Configurable timeouts
- Graceful degradation on API failures

**Future Enhancements**:

- Circuit breaker pattern
- Bulkhead isolation
- Fallback data sources
- Health checks for external dependencies

### 4.2 Data Consistency

**Current Approach**:

- Idempotent ingestion operations
- Atomic data replacement
- Validation before storage

**Future Considerations**:

- Transaction support for complex operations
- Event sourcing for audit trails
- Data versioning for rollback capabilities

## 5. Security Considerations

### 5.1 Current Security Measures

- Request correlation IDs for tracing
- Input validation and sanitization
- HMAC signatures for data export
- Non-root container execution

### 5.2 Future Security Enhancements

- API authentication and authorization
- Rate limiting and DDoS protection
- Data encryption at rest and in transit
- Audit logging for compliance

## 6. Monitoring and Observability

### 6.1 Current Monitoring

- Health check endpoints
- Structured logging with correlation IDs
- Request/response timing
- Error tracking

### 6.2 Future Monitoring Enhancements

- Prometheus metrics integration
- Distributed tracing (Jaeger/Zipkin)
- Custom business metrics dashboards
- Alerting on SLA violations

## 7. Data Model Design

### 7.1 Data Normalization

**UTM Key Strategy**:

- Composite key: `campaign|source|medium`
- Enables efficient joining between ads and CRM data
- Handles missing UTM parameters gracefully

**Date Handling**:

- Consistent timezone handling (UTC)
- Date truncation for daily aggregation
- Flexible date filtering support

### 7.2 Metrics Calculation

**Division by Zero Protection**:

- All division operations check for zero denominators
- Returns 0.0 for undefined metrics
- Maintains data integrity

**Aggregation Strategy**:

- Group by date and UTM parameters
- Sum numeric values (cost, revenue, clicks)
- Count categorical values (leads, opportunities)

## 8. Deployment Architecture

### 8.1 Container Strategy

**Current Setup**:

- Single container deployment
- Docker Compose for local development
- Health checks for container orchestration

**Production Considerations**:

- Kubernetes deployment manifests
- ConfigMaps for environment configuration
- Secrets management for sensitive data
- Horizontal Pod Autoscaler (HPA)

### 8.2 Configuration Management

**Current Approach**:

- Environment variables
- Default values for optional settings
- Single configuration file

**Future Enhancements**:

- Configuration validation
- Hot reloading of configuration
- Feature flags for gradual rollouts

## 9. Testing Strategy

### 9.1 Current Testing

- Unit tests for business logic
- Mock-based testing for external dependencies
- Integration tests for API endpoints

### 9.2 Future Testing Enhancements

- End-to-end testing with test data
- Performance testing with load generators
- Chaos engineering for resilience testing
- Contract testing for API compatibility

## 10. Migration and Evolution

### 10.1 Data Migration Strategy

**Current State**: In-memory storage
**Migration Path**:

1. Add database storage alongside in-memory
2. Implement data synchronization
3. Gradually migrate queries to database
4. Remove in-memory storage

### 10.2 API Versioning

**Current Approach**: Single API version
**Future Strategy**:

- Semantic versioning for API changes
- Backward compatibility maintenance
- Deprecation notices for old versions
- Migration guides for consumers

## 11. Performance Characteristics

### 11.1 Expected Performance

**Data Ingestion**:

- ~1000 records/second for typical data sizes
- Memory usage scales linearly with data size
- Processing time increases with data complexity

**Metrics Calculation**:

- Sub-second response for typical queries
- Memory-efficient aggregation algorithms
- Pagination support for large result sets

### 11.2 Performance Bottlenecks

**Current Limitations**:

- Single-threaded processing
- In-memory storage size limits
- External API rate limits

**Optimization Opportunities**:

- Parallel processing for independent operations
- Streaming processing for large datasets
- Caching for frequently accessed data

## 12. Conclusion

The current system design prioritizes simplicity and correctness over advanced features. This approach allows for rapid development and iteration while maintaining a solid foundation for future enhancements. The modular architecture and clear separation of concerns make it easy to evolve the system as requirements change and scale demands increase.

Key strengths of the current design:

- Clean architecture with clear boundaries
- Comprehensive error handling and logging
- Idempotent operations for reliability
- Extensible storage and processing layers

Areas for future enhancement:

- Persistent storage for production use
- Asynchronous processing for better throughput
- Advanced monitoring and alerting
- Enhanced security and compliance features
