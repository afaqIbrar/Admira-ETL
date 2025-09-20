package ingestion

import (
	"admira-etl/internal/config"
	"admira-etl/internal/models"
	"admira-etl/internal/storage"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStorage is a mock implementation of the Storage interface
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) StoreAds(ads []models.ProcessedAds) error {
	args := m.Called(ads)
	return args.Error(0)
}

func (m *MockStorage) GetAds(filters storage.AdsFilters) ([]models.ProcessedAds, error) {
	args := m.Called(filters)
	return args.Get(0).([]models.ProcessedAds), args.Error(1)
}

func (m *MockStorage) ClearAds() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockStorage) StoreCRM(crm []models.ProcessedCRM) error {
	args := m.Called(crm)
	return args.Error(0)
}

func (m *MockStorage) GetCRM(filters storage.CRMFilters) ([]models.ProcessedCRM, error) {
	args := m.Called(filters)
	return args.Get(0).([]models.ProcessedCRM), args.Error(1)
}

func (m *MockStorage) ClearCRM() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockStorage) StoreMetrics(metrics []models.Metrics) error {
	args := m.Called(metrics)
	return args.Error(0)
}

func (m *MockStorage) GetMetrics(filters storage.MetricsFilters) ([]models.Metrics, error) {
	args := m.Called(filters)
	return args.Get(0).([]models.Metrics), args.Error(1)
}

func (m *MockStorage) ClearMetrics() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockStorage) IsHealthy() bool {
	args := m.Called()
	return args.Bool(0)
}

func TestProcessAdsData(t *testing.T) {
	tests := []struct {
		name           string
		adsData        *models.AdsData
		since          *time.Time
		expectedCount  int
		expectedError  bool
	}{
		{
			name: "successful processing with valid data",
			adsData: &models.AdsData{
				External: struct {
					Ads struct {
						Performance []models.AdsPerformance `json:"performance"`
					} `json:"ads"`
				}{
					Ads: struct {
						Performance []models.AdsPerformance `json:"performance"`
					}{
						Performance: []models.AdsPerformance{
							{
								Date:         "2025-08-01",
								CampaignID:   "C-1001",
								Channel:      "google_ads",
								Clicks:       1200,
								Impressions:  45000,
								Cost:         350.75,
								UTMCampaign:  "back_to_school",
								UTMSource:    "google",
								UTMMedium:    "cpc",
							},
						},
					},
				},
			},
			since:         nil,
			expectedCount: 1,
			expectedError: false,
		},
		{
			name: "filtering by date",
			adsData: &models.AdsData{
				External: struct {
					Ads struct {
						Performance []models.AdsPerformance `json:"performance"`
					} `json:"ads"`
				}{
					Ads: struct {
						Performance []models.AdsPerformance `json:"performance"`
					}{
						Performance: []models.AdsPerformance{
							{
								Date:         "2025-08-01",
								CampaignID:   "C-1001",
								Channel:      "google_ads",
								Clicks:       1200,
								Impressions:  45000,
								Cost:         350.75,
								UTMCampaign:  "back_to_school",
								UTMSource:    "google",
								UTMMedium:    "cpc",
							},
							{
								Date:         "2025-07-01",
								CampaignID:   "C-1002",
								Channel:      "facebook_ads",
								Clicks:       800,
								Impressions:  30000,
								Cost:         250.50,
								UTMCampaign:  "summer_sale",
								UTMSource:    "facebook",
								UTMMedium:    "cpc",
							},
						},
					},
				},
			},
			since:         func() *time.Time { t := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC); return &t }(),
			expectedCount: 1,
			expectedError: false,
		},
		{
			name: "invalid date format",
			adsData: &models.AdsData{
				External: struct {
					Ads struct {
						Performance []models.AdsPerformance `json:"performance"`
					} `json:"ads"`
				}{
					Ads: struct {
						Performance []models.AdsPerformance `json:"performance"`
					}{
						Performance: []models.AdsPerformance{
							{
								Date:         "invalid-date",
								CampaignID:   "C-1001",
								Channel:      "google_ads",
								Clicks:       1200,
								Impressions:  45000,
								Cost:         350.75,
								UTMCampaign:  "back_to_school",
								UTMSource:    "google",
								UTMMedium:    "cpc",
							},
						},
					},
				},
			},
			since:         nil,
			expectedCount: 0,
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			ingestor := &Ingestor{config: cfg}

			processed, err := ingestor.processAdsData(tt.adsData, tt.since)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, processed, tt.expectedCount)
				
				if len(processed) > 0 {
					// Verify data normalization
					assert.Equal(t, "c-1001", processed[0].CampaignID)
					assert.Equal(t, "google_ads", processed[0].Channel)
					assert.Equal(t, "back_to_school", processed[0].UTMCampaign)
					assert.Equal(t, "google", processed[0].UTMSource)
					assert.Equal(t, "cpc", processed[0].UTMMedium)
					assert.Equal(t, "back_to_school|google|cpc", processed[0].UTMKey)
				}
			}
		})
	}
}

func TestProcessCRMData(t *testing.T) {
	tests := []struct {
		name           string
		crmData        *models.CRMData
		since          *time.Time
		expectedCount  int
		expectedError  bool
	}{
		{
			name: "successful processing with valid data",
			crmData: &models.CRMData{
				External: struct {
					CRM struct {
						Opportunities []models.CRMOpportunity `json:"opportunities"`
					} `json:"crm"`
				}{
					CRM: struct {
						Opportunities []models.CRMOpportunity `json:"opportunities"`
					}{
						Opportunities: []models.CRMOpportunity{
							{
								OpportunityID: "O-9001",
								ContactEmail:  "ana@example.com",
								Stage:         "closed_won",
								Amount:        5000.0,
								CreatedAt:     time.Date(2025, 8, 5, 10, 22, 0, 0, time.UTC),
								UTMCampaign:   "back_to_school",
								UTMSource:     "google",
								UTMMedium:     "cpc",
							},
						},
					},
				},
			},
			since:         nil,
			expectedCount: 1,
			expectedError: false,
		},
		{
			name: "filtering by date",
			crmData: &models.CRMData{
				External: struct {
					CRM struct {
						Opportunities []models.CRMOpportunity `json:"opportunities"`
					} `json:"crm"`
				}{
					CRM: struct {
						Opportunities []models.CRMOpportunity `json:"opportunities"`
					}{
						Opportunities: []models.CRMOpportunity{
							{
								OpportunityID: "O-9001",
								ContactEmail:  "ana@example.com",
								Stage:         "closed_won",
								Amount:        5000.0,
								CreatedAt:     time.Date(2025, 8, 5, 10, 22, 0, 0, time.UTC),
								UTMCampaign:   "back_to_school",
								UTMSource:     "google",
								UTMMedium:     "cpc",
							},
							{
								OpportunityID: "O-9002",
								ContactEmail:  "bob@example.com",
								Stage:         "lead",
								Amount:        0.0,
								CreatedAt:     time.Date(2025, 7, 1, 9, 15, 0, 0, time.UTC),
								UTMCampaign:   "summer_sale",
								UTMSource:     "facebook",
								UTMMedium:     "cpc",
							},
						},
					},
				},
			},
			since:         func() *time.Time { t := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC); return &t }(),
			expectedCount: 1,
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			ingestor := &Ingestor{config: cfg}

			processed, err := ingestor.processCRMData(tt.crmData, tt.since)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, processed, tt.expectedCount)
				
				if len(processed) > 0 {
					// Verify data normalization
					assert.Equal(t, "o-9001", processed[0].OpportunityID)
					assert.Equal(t, "ana@example.com", processed[0].ContactEmail)
					assert.Equal(t, "closed_won", processed[0].Stage)
					assert.Equal(t, "back_to_school", processed[0].UTMCampaign)
					assert.Equal(t, "google", processed[0].UTMSource)
					assert.Equal(t, "cpc", processed[0].UTMMedium)
					assert.Equal(t, "back_to_school|google|cpc", processed[0].UTMKey)
				}
			}
		})
	}
}

func TestNormalizeString(t *testing.T) {
	cfg := &config.Config{}
	ingestor := &Ingestor{config: cfg}

	tests := []struct {
		input    string
		expected string
	}{
		{"  Google Ads  ", "google ads"},
		{"", "unknown"},
		{"   ", "unknown"},
		{"Back_To_School", "back_to_school"},
		{"CPC", "cpc"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ingestor.normalizeString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCreateUTMKey(t *testing.T) {
	cfg := &config.Config{}
	ingestor := &Ingestor{config: cfg}

	key := ingestor.createUTMKey("back_to_school", "google", "cpc")
	expected := "back_to_school|google|cpc"
	assert.Equal(t, expected, key)
}
