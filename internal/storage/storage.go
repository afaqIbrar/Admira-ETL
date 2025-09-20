package storage

import (
	"admira-etl/internal/models"
	"sync"
	"time"
)

// Storage interface defines the contract for data storage
type Storage interface {
	// Ads data operations
	StoreAds(ads []models.ProcessedAds) error
	GetAds(filters AdsFilters) ([]models.ProcessedAds, error)
	ClearAds() error

	// CRM data operations
	StoreCRM(crm []models.ProcessedCRM) error
	GetCRM(filters CRMFilters) ([]models.ProcessedCRM, error)
	ClearCRM() error

	// Metrics operations
	StoreMetrics(metrics []models.Metrics) error
	GetMetrics(filters MetricsFilters) ([]models.Metrics, error)
	ClearMetrics() error

	// Health check
	IsHealthy() bool
}

// AdsFilters represents filters for ads data queries
type AdsFilters struct {
	From        *time.Time
	To          *time.Time
	Channel     string
	CampaignID  string
	UTMCampaign string
	UTMSource   string
	UTMMedium   string
}

// CRMFilters represents filters for CRM data queries
type CRMFilters struct {
	From        *time.Time
	To          *time.Time
	Stage       string
	UTMCampaign string
	UTMSource   string
	UTMMedium   string
}

// MetricsFilters represents filters for metrics queries
type MetricsFilters struct {
	From        *time.Time
	To          *time.Time
	Channel     string
	CampaignID  string
	UTMCampaign string
	UTMSource   string
	UTMMedium   string
	Limit       int
	Offset      int
}

// MemoryStorage implements in-memory storage for the ETL service
type MemoryStorage struct {
	ads     []models.ProcessedAds
	crm     []models.ProcessedCRM
	metrics []models.Metrics
	mutex   sync.RWMutex
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		ads:     make([]models.ProcessedAds, 0),
		crm:     make([]models.ProcessedCRM, 0),
		metrics: make([]models.Metrics, 0),
	}
}

// StoreAds stores processed ads data
func (s *MemoryStorage) StoreAds(ads []models.ProcessedAds) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	// For idempotency, we'll replace all data instead of appending
	// In a real system, you might want to implement upsert logic
	s.ads = make([]models.ProcessedAds, len(ads))
	copy(s.ads, ads)
	
	return nil
}

// GetAds retrieves ads data with filters
func (s *MemoryStorage) GetAds(filters AdsFilters) ([]models.ProcessedAds, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	var result []models.ProcessedAds
	
	for _, ad := range s.ads {
		if s.matchesAdsFilters(ad, filters) {
			result = append(result, ad)
		}
	}
	
	return result, nil
}

// ClearAds clears all ads data
func (s *MemoryStorage) ClearAds() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.ads = make([]models.ProcessedAds, 0)
	return nil
}

// StoreCRM stores processed CRM data
func (s *MemoryStorage) StoreCRM(crm []models.ProcessedCRM) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.crm = make([]models.ProcessedCRM, len(crm))
	copy(s.crm, crm)
	
	return nil
}

// GetCRM retrieves CRM data with filters
func (s *MemoryStorage) GetCRM(filters CRMFilters) ([]models.ProcessedCRM, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	var result []models.ProcessedCRM
	
	for _, record := range s.crm {
		if s.matchesCRMFilters(record, filters) {
			result = append(result, record)
		}
	}
	
	return result, nil
}

// ClearCRM clears all CRM data
func (s *MemoryStorage) ClearCRM() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.crm = make([]models.ProcessedCRM, 0)
	return nil
}

// StoreMetrics stores calculated metrics
func (s *MemoryStorage) StoreMetrics(metrics []models.Metrics) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.metrics = make([]models.Metrics, len(metrics))
	copy(s.metrics, metrics)
	
	return nil
}

// GetMetrics retrieves metrics with filters and pagination
func (s *MemoryStorage) GetMetrics(filters MetricsFilters) ([]models.Metrics, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	var result []models.Metrics
	
	for _, metric := range s.metrics {
		if s.matchesMetricsFilters(metric, filters) {
			result = append(result, metric)
		}
	}
	
	// Apply pagination
	if filters.Limit > 0 {
		start := filters.Offset
		end := start + filters.Limit
		
		if start >= len(result) {
			return []models.Metrics{}, nil
		}
		
		if end > len(result) {
			end = len(result)
		}
		
		result = result[start:end]
	}
	
	return result, nil
}

// ClearMetrics clears all metrics data
func (s *MemoryStorage) ClearMetrics() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	s.metrics = make([]models.Metrics, 0)
	return nil
}

// IsHealthy checks if the storage is healthy
func (s *MemoryStorage) IsHealthy() bool {
	return true // In-memory storage is always healthy
}

// matchesAdsFilters checks if an ads record matches the given filters
func (s *MemoryStorage) matchesAdsFilters(ad models.ProcessedAds, filters AdsFilters) bool {
	if filters.From != nil && ad.Date.Before(*filters.From) {
		return false
	}
	if filters.To != nil && ad.Date.After(*filters.To) {
		return false
	}
	if filters.Channel != "" && ad.Channel != filters.Channel {
		return false
	}
	if filters.CampaignID != "" && ad.CampaignID != filters.CampaignID {
		return false
	}
	if filters.UTMCampaign != "" && ad.UTMCampaign != filters.UTMCampaign {
		return false
	}
	if filters.UTMSource != "" && ad.UTMSource != filters.UTMSource {
		return false
	}
	if filters.UTMMedium != "" && ad.UTMMedium != filters.UTMMedium {
		return false
	}
	return true
}

// matchesCRMFilters checks if a CRM record matches the given filters
func (s *MemoryStorage) matchesCRMFilters(crm models.ProcessedCRM, filters CRMFilters) bool {
	if filters.From != nil && crm.CreatedAt.Before(*filters.From) {
		return false
	}
	if filters.To != nil && crm.CreatedAt.After(*filters.To) {
		return false
	}
	if filters.Stage != "" && crm.Stage != filters.Stage {
		return false
	}
	if filters.UTMCampaign != "" && crm.UTMCampaign != filters.UTMCampaign {
		return false
	}
	if filters.UTMSource != "" && crm.UTMSource != filters.UTMSource {
		return false
	}
	if filters.UTMMedium != "" && crm.UTMMedium != filters.UTMMedium {
		return false
	}
	return true
}

// matchesMetricsFilters checks if a metrics record matches the given filters
func (s *MemoryStorage) matchesMetricsFilters(metric models.Metrics, filters MetricsFilters) bool {
	if filters.From != nil && metric.Date.Before(*filters.From) {
		return false
	}
	if filters.To != nil && metric.Date.After(*filters.To) {
		return false
	}
	if filters.Channel != "" && metric.Channel != filters.Channel {
		return false
	}
	if filters.CampaignID != "" && metric.CampaignID != filters.CampaignID {
		return false
	}
	if filters.UTMCampaign != "" && metric.UTMCampaign != filters.UTMCampaign {
		return false
	}
	if filters.UTMSource != "" && metric.UTMSource != filters.UTMSource {
		return false
	}
	if filters.UTMMedium != "" && metric.UTMMedium != filters.UTMMedium {
		return false
	}
	return true
}
