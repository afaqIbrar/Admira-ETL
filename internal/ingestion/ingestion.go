package ingestion

import (
	"admira-etl/internal/config"
	"admira-etl/internal/models"
	"admira-etl/internal/storage"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

// Ingestor handles data ingestion from external APIs
type Ingestor struct {
	config  *config.Config
	storage storage.Storage
	client  *http.Client
}

// NewIngestor creates a new data ingestor
func NewIngestor(cfg *config.Config, store storage.Storage) *Ingestor {
	return &Ingestor{
		config:  cfg,
		storage: store,
		client: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
	}
}

// IngestData performs the ETL process for both Ads and CRM data
func (i *Ingestor) IngestData(since *time.Time) (*models.IngestionResponse, error) {
	// Fetch ads data
	adsData, err := i.fetchAdsData()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch ads data: %w", err)
	}

	// Fetch CRM data
	crmData, err := i.fetchCRMData()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch CRM data: %w", err)
	}

	// Process and store ads data
	processedAds, err := i.processAdsData(adsData, since)
	if err != nil {
		return nil, fmt.Errorf("failed to process ads data: %w", err)
	}

	// Process and store CRM data
	processedCRM, err := i.processCRMData(crmData, since)
	if err != nil {
		return nil, fmt.Errorf("failed to process CRM data: %w", err)
	}

	// Store processed data
	if err := i.storage.StoreAds(processedAds); err != nil {
		return nil, fmt.Errorf("failed to store ads data: %w", err)
	}

	if err := i.storage.StoreCRM(processedCRM); err != nil {
		return nil, fmt.Errorf("failed to store CRM data: %w", err)
	}

	return &models.IngestionResponse{
		Success:     true,
		Message:     "Data ingestion completed successfully",
		AdsRecords:  len(processedAds),
		CRMRecords:  len(processedCRM),
		ProcessedAt: time.Now(),
	}, nil
}

// fetchAdsData fetches ads data from the external API with retries
func (i *Ingestor) fetchAdsData() (*models.AdsData, error) {
	var adsData models.AdsData
	
	err := i.fetchWithRetry(i.config.AdsURL, &adsData)
	if err != nil {
		return nil, err
	}

	return &adsData, nil
}

// fetchCRMData fetches CRM data from the external API with retries
func (i *Ingestor) fetchCRMData() (*models.CRMData, error) {
	var crmData models.CRMData
	
	err := i.fetchWithRetry(i.config.CRMURL, &crmData)
	if err != nil {
		return nil, err
	}

	return &crmData, nil
}

// fetchWithRetry performs HTTP request with exponential backoff retry
func (i *Ingestor) fetchWithRetry(url string, target interface{}) error {
	var lastErr error
	
	for attempt := 0; attempt <= i.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoffDuration := time.Duration(math.Pow(2, float64(attempt-1))) * i.config.RetryBackoff
			time.Sleep(backoffDuration)
		}

		resp, err := i.client.Get(url)
		if err != nil {
			lastErr = fmt.Errorf("HTTP request failed: %w", err)
			continue
		}

		if resp.StatusCode >= 400 {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read response body: %w", err)
			continue
		}

		if err := json.Unmarshal(body, target); err != nil {
			lastErr = fmt.Errorf("failed to unmarshal JSON: %w", err)
			continue
		}

		return nil
	}

	return fmt.Errorf("max retries exceeded, last error: %w", lastErr)
}

// processAdsData processes raw ads data and applies transformations
func (i *Ingestor) processAdsData(adsData *models.AdsData, since *time.Time) ([]models.ProcessedAds, error) {
	var processed []models.ProcessedAds

	for _, perf := range adsData.External.Ads.Performance {
		// Parse and validate date
		date, err := time.Parse("2006-01-02", perf.Date)
		if err != nil {
			continue // Skip invalid dates
		}

		// Apply date filter if specified
		if since != nil && date.Before(*since) {
			continue
		}

		// Clean and normalize data
		processedAd := models.ProcessedAds{
			Date:         date,
			CampaignID:   i.normalizeString(perf.CampaignID),
			Channel:      i.normalizeString(perf.Channel),
			Clicks:       maxInt(0, perf.Clicks), // Ensure non-negative
			Impressions:  maxInt(0, perf.Impressions),
			Cost:         max(0, perf.Cost),
			UTMCampaign:  i.normalizeString(perf.UTMCampaign),
			UTMSource:    i.normalizeString(perf.UTMSource),
			UTMMedium:    i.normalizeString(perf.UTMMedium),
		}

		// Create composite UTM key for joining
		processedAd.UTMKey = i.createUTMKey(processedAd.UTMCampaign, processedAd.UTMSource, processedAd.UTMMedium)

		processed = append(processed, processedAd)
	}

	return processed, nil
}

// processCRMData processes raw CRM data and applies transformations
func (i *Ingestor) processCRMData(crmData *models.CRMData, since *time.Time) ([]models.ProcessedCRM, error) {
	var processed []models.ProcessedCRM

	for _, opp := range crmData.External.CRM.Opportunities {
		// Apply date filter if specified
		if since != nil && opp.CreatedAt.Time.Before(*since) {
			continue
		}

		// Clean and normalize data
		processedCRM := models.ProcessedCRM{
			OpportunityID: i.normalizeString(opp.OpportunityID),
			ContactEmail:  i.normalizeString(opp.ContactEmail),
			Stage:         i.normalizeString(opp.Stage),
			Amount:        max(0, opp.Amount), // Ensure non-negative
			CreatedAt:     opp.CreatedAt.Time,
			UTMCampaign:   i.normalizeString(opp.UTMCampaign),
			UTMSource:     i.normalizeString(opp.UTMSource),
			UTMMedium:     i.normalizeString(opp.UTMMedium),
		}

		// Create composite UTM key for joining
		processedCRM.UTMKey = i.createUTMKey(processedCRM.UTMCampaign, processedCRM.UTMSource, processedCRM.UTMMedium)

		processed = append(processed, processedCRM)
	}

	return processed, nil
}

// normalizeString cleans and normalizes string values
func (i *Ingestor) normalizeString(s string) string {
	// Trim whitespace and convert to lowercase for consistency
	normalized := strings.TrimSpace(strings.ToLower(s))
	
	// Handle empty strings
	if normalized == "" {
		return "unknown"
	}
	
	return normalized
}

// createUTMKey creates a composite key for UTM parameters
func (i *Ingestor) createUTMKey(campaign, source, medium string) string {
	return fmt.Sprintf("%s|%s|%s", campaign, source, medium)
}

// Helper function to get maximum of two values
func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// Helper function to get maximum of two int values
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
