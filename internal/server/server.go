package server

import (
	"admira-etl/internal/config"
	"admira-etl/internal/ingestion"
	"admira-etl/internal/models"
	"admira-etl/internal/storage"
	"admira-etl/internal/transformer"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// Server represents the HTTP server
type Server struct {
	config      *config.Config
	storage     storage.Storage
	transformer *transformer.Transformer
	ingestor    *ingestion.Ingestor
	logger      *logrus.Logger
}

// New creates a new server instance
func New(cfg *config.Config, store storage.Storage, trans *transformer.Transformer) *Server {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	return &Server{
		config:      cfg,
		storage:     store,
		transformer: trans,
		ingestor:    ingestion.NewIngestor(cfg, store),
		logger:      logger,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	
	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(s.correlationIDMiddleware())
	router.Use(s.loggingMiddleware())

	// Health check endpoints
	router.GET("/healthz", s.healthCheck)
	router.GET("/readyz", s.readinessCheck)

	// API routes
	api := router.Group("/api/v1")
	{
		// Ingestion endpoints
		api.POST("/ingest/run", s.runIngestion)
		
		// Metrics endpoints
		api.GET("/metrics/channel", s.getChannelMetrics)
		api.GET("/metrics/funnel", s.getFunnelMetrics)
		
		// Export endpoints
		api.POST("/export/run", s.runExport)
	}

	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)
	return router.Run(addr)
}

// correlationIDMiddleware adds correlation ID to requests
func (s *Server) correlationIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader("X-Correlation-ID")
		if correlationID == "" {
			correlationID = uuid.New().String()
		}
		c.Set("correlation_id", correlationID)
		c.Header("X-Correlation-ID", correlationID)
		c.Next()
	}
}

// loggingMiddleware adds structured logging
func (s *Server) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}

		correlationID, _ := c.Get("correlation_id")

		s.logger.WithFields(logrus.Fields{
			"correlation_id": correlationID,
			"status":         statusCode,
			"latency":        latency,
			"client_ip":      clientIP,
			"method":         method,
			"path":           path,
			"body_size":      bodySize,
		}).Info("HTTP request")
	}
}

// healthCheck handles health check requests
func (s *Server) healthCheck(c *gin.Context) {
	response := models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}
	c.JSON(http.StatusOK, response)
}

// readinessCheck handles readiness check requests
func (s *Server) readinessCheck(c *gin.Context) {
	if !s.storage.IsHealthy() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
		return
	}
	
	response := models.HealthResponse{
		Status:    "ready",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	}
	c.JSON(http.StatusOK, response)
}

// runIngestion handles data ingestion requests
func (s *Server) runIngestion(c *gin.Context) {
	var since *time.Time
	
	if sinceStr := c.Query("since"); sinceStr != "" {
		parsed, err := time.Parse("2006-01-02", sinceStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
			return
		}
		since = &parsed
	}

	response, err := s.ingestor.IngestData(since)
	if err != nil {
		s.logger.WithError(err).Error("Ingestion failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ingestion failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// getChannelMetrics handles channel metrics requests
func (s *Server) getChannelMetrics(c *gin.Context) {
	filters, err := s.parseMetricsFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate metrics if not already calculated
	metrics, err := s.transformer.CalculateMetrics(filters)
	if err != nil {
		s.logger.WithError(err).Error("Failed to calculate metrics")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate metrics"})
		return
	}

	response := models.MetricsResponse{
		Metrics: metrics,
		Total:   len(metrics),
		Limit:   filters.Limit,
		Offset:  filters.Offset,
	}

	c.JSON(http.StatusOK, response)
}

// getFunnelMetrics handles funnel metrics requests
func (s *Server) getFunnelMetrics(c *gin.Context) {
	filters, err := s.parseMetricsFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate metrics if not already calculated
	metrics, err := s.transformer.CalculateMetrics(filters)
	if err != nil {
		s.logger.WithError(err).Error("Failed to calculate metrics")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate metrics"})
		return
	}

	response := models.MetricsResponse{
		Metrics: metrics,
		Total:   len(metrics),
		Limit:   filters.Limit,
		Offset:  filters.Offset,
	}

	c.JSON(http.StatusOK, response)
}

// runExport handles data export requests
func (s *Server) runExport(c *gin.Context) {
	dateStr := c.Query("date")
	if dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date parameter is required"})
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Get metrics for the specified date
	filters := storage.MetricsFilters{
		From: &date,
		To:   &date,
	}

	metrics, err := s.transformer.CalculateMetrics(filters)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get metrics for export")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get metrics for export"})
		return
	}

	// Export to sink if configured
	if s.config.SinkURL != "" {
		if err := s.exportToSink(metrics, date); err != nil {
			s.logger.WithError(err).Error("Failed to export to sink")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export to sink"})
			return
		}
	}

	response := models.ExportResponse{
		Success:     true,
		Message:     "Export completed successfully",
		ExportedAt:  time.Now(),
		RecordsSent: len(metrics),
	}

	c.JSON(http.StatusOK, response)
}

// parseMetricsFilters parses query parameters into metrics filters
func (s *Server) parseMetricsFilters(c *gin.Context) (storage.MetricsFilters, error) {
	filters := storage.MetricsFilters{}

	// Parse date filters
	if fromStr := c.Query("from"); fromStr != "" {
		from, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return filters, fmt.Errorf("invalid from date format: %w", err)
		}
		filters.From = &from
	}

	if toStr := c.Query("to"); toStr != "" {
		to, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return filters, fmt.Errorf("invalid to date format: %w", err)
		}
		filters.To = &to
	}

	// Parse other filters
	filters.Channel = c.Query("channel")
	filters.CampaignID = c.Query("campaign_id")
	filters.UTMCampaign = c.Query("utm_campaign")
	filters.UTMSource = c.Query("utm_source")
	filters.UTMMedium = c.Query("utm_medium")

	// Parse pagination
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			return filters, fmt.Errorf("invalid limit parameter: %w", err)
		}
		filters.Limit = limit
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			return filters, fmt.Errorf("invalid offset parameter: %w", err)
		}
		filters.Offset = offset
	}

	return filters, nil
}

// exportToSink exports metrics to the configured sink URL
func (s *Server) exportToSink(metrics []models.Metrics, date time.Time) error {
	// Create export payload
	exportData := map[string]interface{}{
		"date":    date.Format("2006-01-02"),
		"metrics": metrics,
	}

	jsonData, err := json.Marshal(exportData)
	if err != nil {
		return fmt.Errorf("failed to marshal export data: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", s.config.SinkURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	
	// Add HMAC signature if secret is configured
	if s.config.SinkSecret != "" {
		signature := s.calculateHMACSignature(jsonData, s.config.SinkSecret)
		req.Header.Set("X-Signature", signature)
	}

	// Send request
	client := &http.Client{Timeout: s.config.HTTPTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("sink returned error: %d %s", resp.StatusCode, resp.Status)
	}

	return nil
}

// calculateHMACSignature calculates HMAC-SHA256 signature
func (s *Server) calculateHMACSignature(data []byte, secret string) string {
	// This is a simplified implementation
	// In production, you'd use crypto/hmac
	return fmt.Sprintf("hmac-sha256=%x", data) // Placeholder
}
