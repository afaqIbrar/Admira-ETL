package transformer

import (
	"admira-etl/internal/models"
	"admira-etl/internal/storage"
	"fmt"
	"time"
)

// Transformer handles data transformation and metrics calculation
type Transformer struct {
	storage storage.Storage
}

// New creates a new transformer instance
func New(store storage.Storage) *Transformer {
	return &Transformer{
		storage: store,
	}
}

// CalculateMetrics calculates business metrics by joining ads and CRM data
func (t *Transformer) CalculateMetrics(filters storage.MetricsFilters) ([]models.Metrics, error) {
	// Get ads data with filters
	adsFilters := storage.AdsFilters{
		From:        filters.From,
		To:          filters.To,
		Channel:     filters.Channel,
		CampaignID:  filters.CampaignID,
		UTMCampaign: filters.UTMCampaign,
		UTMSource:   filters.UTMSource,
		UTMMedium:   filters.UTMMedium,
	}

	adsData, err := t.storage.GetAds(adsFilters)
	if err != nil {
		return nil, fmt.Errorf("failed to get ads data: %w", err)
	}

	// Get CRM data with filters
	crmFilters := storage.CRMFilters{
		From:        filters.From,
		To:          filters.To,
		UTMCampaign: filters.UTMCampaign,
		UTMSource:   filters.UTMSource,
		UTMMedium:   filters.UTMMedium,
	}

	crmData, err := t.storage.GetCRM(crmFilters)
	if err != nil {
		return nil, fmt.Errorf("failed to get CRM data: %w", err)
	}

	// Group data by date and UTM parameters for metrics calculation
	metricsMap := make(map[string]*models.Metrics)

	// Process ads data
	for _, ad := range adsData {
		key := t.createMetricsKey(ad.Date, ad.Channel, ad.CampaignID, ad.UTMCampaign, ad.UTMSource, ad.UTMMedium)
		
		if metrics, exists := metricsMap[key]; exists {
			metrics.TotalClicks += ad.Clicks
			metrics.TotalImpressions += ad.Impressions
			metrics.TotalCost += ad.Cost
		} else {
			metricsMap[key] = &models.Metrics{
				Channel:      ad.Channel,
				CampaignID:   ad.CampaignID,
				UTMCampaign:  ad.UTMCampaign,
				UTMSource:    ad.UTMSource,
				UTMMedium:    ad.UTMMedium,
				Date:         ad.Date,
				TotalClicks:  ad.Clicks,
				TotalImpressions: ad.Impressions,
				TotalCost:    ad.Cost,
			}
		}
	}

	// Process CRM data and join with ads metrics
	for _, crm := range crmData {
		key := t.createMetricsKey(crm.CreatedAt, "", "", crm.UTMCampaign, crm.UTMSource, crm.UTMMedium)
		
		// Try to find matching ads data by UTM parameters
		var matchingMetrics *models.Metrics
		for _, metrics := range metricsMap {
			if metrics.UTMCampaign == crm.UTMCampaign && 
			   metrics.UTMSource == crm.UTMSource && 
			   metrics.UTMMedium == crm.UTMMedium &&
			   metrics.Date.Truncate(24*time.Hour).Equal(crm.CreatedAt.Truncate(24*time.Hour)) {
				matchingMetrics = metrics
				break
			}
		}

		// If no matching ads data found, create new metrics entry
		if matchingMetrics == nil {
			key = t.createMetricsKey(crm.CreatedAt, "unknown", "", crm.UTMCampaign, crm.UTMSource, crm.UTMMedium)
			if metrics, exists := metricsMap[key]; exists {
				matchingMetrics = metrics
			} else {
				matchingMetrics = &models.Metrics{
					Channel:     "unknown",
					UTMCampaign: crm.UTMCampaign,
					UTMSource:   crm.UTMSource,
					UTMMedium:   crm.UTMMedium,
					Date:        crm.CreatedAt,
				}
				metricsMap[key] = matchingMetrics
			}
		}

		// Update CRM metrics
		switch crm.Stage {
		case "lead":
			matchingMetrics.TotalLeads++
		case "opportunity":
			matchingMetrics.TotalOpportunities++
		case "closed_won":
			matchingMetrics.TotalWon++
			matchingMetrics.TotalRevenue += crm.Amount
		}
	}

	// Calculate derived metrics
	var metrics []models.Metrics
	for _, m := range metricsMap {
		t.calculateDerivedMetrics(m)
		metrics = append(metrics, *m)
	}

	// Store calculated metrics
	if err := t.storage.StoreMetrics(metrics); err != nil {
		return nil, fmt.Errorf("failed to store metrics: %w", err)
	}

	return metrics, nil
}

// calculateDerivedMetrics calculates CPC, CPA, CVR, and ROAS
func (t *Transformer) calculateDerivedMetrics(m *models.Metrics) {
	// CPC (Cost Per Click)
	if m.TotalClicks > 0 {
		m.CPC = m.TotalCost / float64(m.TotalClicks)
	}

	// CPA (Cost Per Acquisition/Lead)
	if m.TotalLeads > 0 {
		m.CPA = m.TotalCost / float64(m.TotalLeads)
	}

	// CVR Lead to Opportunity
	if m.TotalLeads > 0 {
		m.CVRLeadToOpportunity = float64(m.TotalOpportunities) / float64(m.TotalLeads)
	}

	// CVR Opportunity to Won
	if m.TotalOpportunities > 0 {
		m.CVROpportunityToWon = float64(m.TotalWon) / float64(m.TotalOpportunities)
	}

	// ROAS (Return on Ad Spend)
	if m.TotalCost > 0 {
		m.ROAS = m.TotalRevenue / m.TotalCost
	}
}

// createMetricsKey creates a unique key for grouping metrics
func (t *Transformer) createMetricsKey(date time.Time, channel, campaignID, utmCampaign, utmSource, utmMedium string) string {
	dateStr := date.Truncate(24 * time.Hour).Format("2006-01-02")
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s", dateStr, channel, campaignID, utmCampaign, utmSource, utmMedium)
}

// GetMetrics retrieves calculated metrics with filters and pagination
func (t *Transformer) GetMetrics(filters storage.MetricsFilters) ([]models.Metrics, error) {
	return t.storage.GetMetrics(filters)
}

// ClearAllData clears all stored data (useful for testing)
func (t *Transformer) ClearAllData() error {
	if err := t.storage.ClearAds(); err != nil {
		return fmt.Errorf("failed to clear ads data: %w", err)
	}
	if err := t.storage.ClearCRM(); err != nil {
		return fmt.Errorf("failed to clear CRM data: %w", err)
	}
	if err := t.storage.ClearMetrics(); err != nil {
		return fmt.Errorf("failed to clear metrics data: %w", err)
	}
	return nil
}
