package models

import (
	"fmt"
	"time"
)

// AdsData represents the structure of ads data from external API
type AdsData struct {
	External struct {
		Ads struct {
			Performance []AdsPerformance `json:"performance"`
		} `json:"ads"`
	} `json:"external"`
}

// AdsPerformance represents individual ad performance record
type AdsPerformance struct {
	Date         string  `json:"date"`
	CampaignID   string  `json:"campaign_id"`
	Channel      string  `json:"channel"`
	Clicks       int     `json:"clicks"`
	Impressions  int     `json:"impressions"`
	Cost         float64 `json:"cost"`
	UTMCampaign  string  `json:"utm_campaign"`
	UTMSource    string  `json:"utm_source"`
	UTMMedium    string  `json:"utm_medium"`
}

// CRMData represents the structure of CRM data from external API
type CRMData struct {
	External struct {
		CRM struct {
			Opportunities []CRMOpportunity `json:"opportunities"`
		} `json:"crm"`
	} `json:"external"`
}

// FlexibleTime is a custom time type that can parse multiple date formats
type FlexibleTime struct {
	time.Time
}

// UnmarshalJSON implements custom JSON unmarshaling for FlexibleTime
func (ft *FlexibleTime) UnmarshalJSON(data []byte) error {
	// Remove quotes
	s := string(data[1 : len(data)-1])
	
	// Try different date formats
	formats := []string{
		"2006-01-02T15:04:05Z07:00", // ISO format with timezone
		"2006-01-02T15:04:05Z",      // ISO format without timezone
		"2006-01-02 15:04:05",       // Space format
		"2006/01/02 15:04:05",       // Slash format
		"2006-01-02T15:04:05",       // ISO format without Z
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			ft.Time = t
			return nil
		}
	}
	
	// If all formats fail, return an error
	return fmt.Errorf("unable to parse time: %s", s)
}

// CRMOpportunity represents individual CRM opportunity record
type CRMOpportunity struct {
	OpportunityID string       `json:"opportunity_id"`
	ContactEmail  string       `json:"contact_email"`
	Stage         string       `json:"stage"`
	Amount        float64      `json:"amount"`
	CreatedAt     FlexibleTime `json:"created_at"`
	UTMCampaign   string       `json:"utm_campaign"`
	UTMSource     string       `json:"utm_source"`
	UTMMedium     string       `json:"utm_medium"`
}

// ProcessedAds represents cleaned and processed ads data
type ProcessedAds struct {
	Date         time.Time `json:"date"`
	CampaignID   string    `json:"campaign_id"`
	Channel      string    `json:"channel"`
	Clicks       int       `json:"clicks"`
	Impressions  int       `json:"impressions"`
	Cost         float64   `json:"cost"`
	UTMCampaign  string    `json:"utm_campaign"`
	UTMSource    string    `json:"utm_source"`
	UTMMedium    string    `json:"utm_medium"`
	UTMKey       string    `json:"utm_key"` // Composite key for joining
}

// ProcessedCRM represents cleaned and processed CRM data
type ProcessedCRM struct {
	OpportunityID string    `json:"opportunity_id"`
	ContactEmail  string    `json:"contact_email"`
	Stage         string    `json:"stage"`
	Amount        float64   `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
	UTMCampaign   string    `json:"utm_campaign"`
	UTMSource     string    `json:"utm_source"`
	UTMMedium     string    `json:"utm_medium"`
	UTMKey        string    `json:"utm_key"` // Composite key for joining
}

// Metrics represents calculated business metrics
type Metrics struct {
	Channel                string    `json:"channel"`
	CampaignID             string    `json:"campaign_id,omitempty"`
	UTMCampaign            string    `json:"utm_campaign,omitempty"`
	UTMSource              string    `json:"utm_source,omitempty"`
	UTMMedium              string    `json:"utm_medium,omitempty"`
	Date                   time.Time `json:"date"`
	TotalClicks            int       `json:"total_clicks"`
	TotalImpressions       int       `json:"total_impressions"`
	TotalCost              float64   `json:"total_cost"`
	TotalLeads             int       `json:"total_leads"`
	TotalOpportunities     int       `json:"total_opportunities"`
	TotalWon               int       `json:"total_won"`
	TotalRevenue           float64   `json:"total_revenue"`
	CPC                    float64   `json:"cpc"`                    // Cost per click
	CPA                    float64   `json:"cpa"`                    // Cost per acquisition (lead)
	CVRLeadToOpportunity   float64   `json:"cvr_lead_to_opportunity"` // Conversion rate lead -> opportunity
	CVROpportunityToWon    float64   `json:"cvr_opportunity_to_won"`  // Conversion rate opportunity -> won
	ROAS                   float64   `json:"roas"`                   // Return on ad spend
}

// IngestionRequest represents the request for data ingestion
type IngestionRequest struct {
	Since *time.Time `json:"since,omitempty"`
}

// IngestionResponse represents the response from data ingestion
type IngestionResponse struct {
	Success      bool      `json:"success"`
	Message      string    `json:"message"`
	AdsRecords   int       `json:"ads_records"`
	CRMRecords   int       `json:"crm_records"`
	ProcessedAt  time.Time `json:"processed_at"`
}

// MetricsRequest represents the request for metrics query
type MetricsRequest struct {
	From        *time.Time `json:"from,omitempty"`
	To          *time.Time `json:"to,omitempty"`
	Channel     string     `json:"channel,omitempty"`
	CampaignID  string     `json:"campaign_id,omitempty"`
	UTMCampaign string     `json:"utm_campaign,omitempty"`
	UTMSource   string     `json:"utm_source,omitempty"`
	UTMMedium   string     `json:"utm_medium,omitempty"`
	Limit       int        `json:"limit,omitempty"`
	Offset      int        `json:"offset,omitempty"`
}

// MetricsResponse represents the response from metrics query
type MetricsResponse struct {
	Metrics []Metrics `json:"metrics"`
	Total   int       `json:"total"`
	Limit   int       `json:"limit"`
	Offset  int       `json:"offset"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// ExportRequest represents the request for data export
type ExportRequest struct {
	Date time.Time `json:"date"`
}

// ExportResponse represents the response from data export
type ExportResponse struct {
	Success     bool      `json:"success"`
	Message     string    `json:"message"`
	ExportedAt  time.Time `json:"exported_at"`
	RecordsSent int       `json:"records_sent"`
}
