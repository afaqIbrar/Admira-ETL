package transformer

import (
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

func TestCalculateMetrics(t *testing.T) {
	tests := []struct {
		name           string
		adsData        []models.ProcessedAds
		crmData        []models.ProcessedCRM
		expectedMetrics []models.Metrics
		expectedError  bool
	}{
		{
			name: "successful metrics calculation with matching UTM parameters",
			adsData: []models.ProcessedAds{
				{
					Date:         time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
					CampaignID:   "C-1001",
					Channel:      "google_ads",
					Clicks:       1200,
					Impressions:  45000,
					Cost:         350.75,
					UTMCampaign:  "back_to_school",
					UTMSource:    "google",
					UTMMedium:    "cpc",
					UTMKey:       "back_to_school|google|cpc",
				},
			},
			crmData: []models.ProcessedCRM{
				{
					OpportunityID: "O-9001",
					ContactEmail:  "ana@example.com",
					Stage:         "lead",
					Amount:        0,
					CreatedAt:     time.Date(2025, 8, 1, 10, 22, 0, 0, time.UTC),
					UTMCampaign:   "back_to_school",
					UTMSource:     "google",
					UTMMedium:     "cpc",
					UTMKey:        "back_to_school|google|cpc",
				},
				{
					OpportunityID: "O-9002",
					ContactEmail:  "bob@example.com",
					Stage:         "closed_won",
					Amount:        5000.0,
					CreatedAt:     time.Date(2025, 8, 1, 14, 30, 0, 0, time.UTC),
					UTMCampaign:   "back_to_school",
					UTMSource:     "google",
					UTMMedium:     "cpc",
					UTMKey:        "back_to_school|google|cpc",
				},
			},
			expectedMetrics: []models.Metrics{
				{
					Channel:                "google_ads",
					CampaignID:             "C-1001",
					UTMCampaign:            "back_to_school",
					UTMSource:              "google",
					UTMMedium:              "cpc",
					Date:                   time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
					TotalClicks:            1200,
					TotalImpressions:       45000,
					TotalCost:              350.75,
					TotalLeads:             1,
					TotalOpportunities:     0,
					TotalWon:               1,
					TotalRevenue:           5000.0,
					CPC:                    0.2922916666666667, // 350.75 / 1200
					CPA:                    350.75,             // 350.75 / 1
					CVRLeadToOpportunity:   0.0,                // 0 / 1
					CVROpportunityToWon:    0.0,                // 0 / 0 (division by zero protection)
					ROAS:                   14.26,              // 5000.0 / 350.75
				},
			},
			expectedError: false,
		},
		{
			name: "metrics calculation with no matching UTM parameters",
			adsData: []models.ProcessedAds{
				{
					Date:         time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
					CampaignID:   "C-1001",
					Channel:      "google_ads",
					Clicks:       1000,
					Impressions:  40000,
					Cost:         300.0,
					UTMCampaign:  "summer_sale",
					UTMSource:    "google",
					UTMMedium:    "cpc",
					UTMKey:       "summer_sale|google|cpc",
				},
			},
			crmData: []models.ProcessedCRM{
				{
					OpportunityID: "O-9001",
					ContactEmail:  "ana@example.com",
					Stage:         "lead",
					Amount:        0,
					CreatedAt:     time.Date(2025, 8, 1, 10, 22, 0, 0, time.UTC),
					UTMCampaign:   "back_to_school",
					UTMSource:     "google",
					UTMMedium:     "cpc",
					UTMKey:        "back_to_school|google|cpc",
				},
			},
			expectedMetrics: []models.Metrics{
				{
					Channel:                "google_ads",
					CampaignID:             "C-1001",
					UTMCampaign:            "summer_sale",
					UTMSource:              "google",
					UTMMedium:              "cpc",
					Date:                   time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
					TotalClicks:            1000,
					TotalImpressions:       40000,
					TotalCost:              300.0,
					TotalLeads:             0,
					TotalOpportunities:     0,
					TotalWon:               0,
					TotalRevenue:           0.0,
					CPC:                    0.3,  // 300.0 / 1000
					CPA:                    0.0,  // 300.0 / 0 (division by zero protection)
					CVRLeadToOpportunity:   0.0,  // 0 / 0 (division by zero protection)
					CVROpportunityToWon:    0.0,  // 0 / 0 (division by zero protection)
					ROAS:                   0.0,  // 0.0 / 300.0
				},
				{
					Channel:                "unknown",
					UTMCampaign:            "back_to_school",
					UTMSource:              "google",
					UTMMedium:              "cpc",
					Date:                   time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC),
					TotalClicks:            0,
					TotalImpressions:       0,
					TotalCost:              0.0,
					TotalLeads:             1,
					TotalOpportunities:     0,
					TotalWon:               0,
					TotalRevenue:           0.0,
					CPC:                    0.0,
					CPA:                    0.0,
					CVRLeadToOpportunity:   0.0,
					CVROpportunityToWon:    0.0,
					ROAS:                   0.0,
				},
			},
			expectedError: false,
		},
		{
			name: "empty data sets",
			adsData: []models.ProcessedAds{},
			crmData: []models.ProcessedCRM{},
			expectedMetrics: []models.Metrics{},
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock storage
			mockStorage := new(MockStorage)
			
			// Set up mock expectations
			mockStorage.On("GetAds", mock.AnythingOfType("storage.AdsFilters")).Return(tt.adsData, nil)
			mockStorage.On("GetCRM", mock.AnythingOfType("storage.CRMFilters")).Return(tt.crmData, nil)
			mockStorage.On("StoreMetrics", mock.AnythingOfType("[]models.Metrics")).Return(nil)

			// Create transformer
			transformer := New(mockStorage)

			// Execute
			filters := storage.MetricsFilters{}
			metrics, err := transformer.CalculateMetrics(filters)

			// Assert
			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, metrics, len(tt.expectedMetrics))
				
				// Compare metrics (allowing for floating point precision)
				for i, expected := range tt.expectedMetrics {
					assert.Equal(t, expected.Channel, metrics[i].Channel)
					assert.Equal(t, expected.CampaignID, metrics[i].CampaignID)
					assert.Equal(t, expected.UTMCampaign, metrics[i].UTMCampaign)
					assert.Equal(t, expected.UTMSource, metrics[i].UTMSource)
					assert.Equal(t, expected.UTMMedium, metrics[i].UTMMedium)
					assert.Equal(t, expected.Date, metrics[i].Date)
					assert.Equal(t, expected.TotalClicks, metrics[i].TotalClicks)
					assert.Equal(t, expected.TotalImpressions, metrics[i].TotalImpressions)
					assert.Equal(t, expected.TotalCost, metrics[i].TotalCost)
					assert.Equal(t, expected.TotalLeads, metrics[i].TotalLeads)
					assert.Equal(t, expected.TotalOpportunities, metrics[i].TotalOpportunities)
					assert.Equal(t, expected.TotalWon, metrics[i].TotalWon)
					assert.Equal(t, expected.TotalRevenue, metrics[i].TotalRevenue)
					assert.InDelta(t, expected.CPC, metrics[i].CPC, 0.01)
					assert.InDelta(t, expected.CPA, metrics[i].CPA, 0.01)
					assert.InDelta(t, expected.CVRLeadToOpportunity, metrics[i].CVRLeadToOpportunity, 0.01)
					assert.InDelta(t, expected.CVROpportunityToWon, metrics[i].CVROpportunityToWon, 0.01)
					assert.InDelta(t, expected.ROAS, metrics[i].ROAS, 0.01)
				}
			}

			// Verify mock expectations
			mockStorage.AssertExpectations(t)
		})
	}
}

func TestCalculateDerivedMetrics(t *testing.T) {
	tests := []struct {
		name     string
		input    *models.Metrics
		expected *models.Metrics
	}{
		{
			name: "normal case with all metrics",
			input: &models.Metrics{
				TotalClicks:        1000,
				TotalCost:          300.0,
				TotalLeads:         10,
				TotalOpportunities: 5,
				TotalWon:           2,
				TotalRevenue:       1000.0,
			},
			expected: &models.Metrics{
				TotalClicks:        1000,
				TotalCost:          300.0,
				TotalLeads:         10,
				TotalOpportunities: 5,
				TotalWon:           2,
				TotalRevenue:       1000.0,
				CPC:                0.3,  // 300.0 / 1000
				CPA:                30.0, // 300.0 / 10
				CVRLeadToOpportunity: 0.5,  // 5 / 10
				CVROpportunityToWon:  0.4,  // 2 / 5
				ROAS:                3.33, // 1000.0 / 300.0
			},
		},
		{
			name: "division by zero protection",
			input: &models.Metrics{
				TotalClicks:        0,
				TotalCost:          100.0,
				TotalLeads:         0,
				TotalOpportunities: 0,
				TotalWon:           0,
				TotalRevenue:       0.0,
			},
			expected: &models.Metrics{
				TotalClicks:        0,
				TotalCost:          100.0,
				TotalLeads:         0,
				TotalOpportunities: 0,
				TotalWon:           0,
				TotalRevenue:       0.0,
				CPC:                0.0, // 0 / 0 = 0
				CPA:                0.0, // 100.0 / 0 = 0
				CVRLeadToOpportunity: 0.0, // 0 / 0 = 0
				CVROpportunityToWon:  0.0, // 0 / 0 = 0
				ROAS:                0.0, // 0.0 / 100.0 = 0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformer := &Transformer{}
			transformer.calculateDerivedMetrics(tt.input)

			assert.InDelta(t, tt.expected.CPC, tt.input.CPC, 0.01)
			assert.InDelta(t, tt.expected.CPA, tt.input.CPA, 0.01)
			assert.InDelta(t, tt.expected.CVRLeadToOpportunity, tt.input.CVRLeadToOpportunity, 0.01)
			assert.InDelta(t, tt.expected.CVROpportunityToWon, tt.input.CVROpportunityToWon, 0.01)
			assert.InDelta(t, tt.expected.ROAS, tt.input.ROAS, 0.01)
		})
	}
}

func TestCreateMetricsKey(t *testing.T) {
	transformer := &Transformer{}
	
	date := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)
	key := transformer.createMetricsKey(date, "google_ads", "C-1001", "summer_sale", "google", "cpc")
	
	expected := "2025-08-01|google_ads|C-1001|summer_sale|google|cpc"
	assert.Equal(t, expected, key)
}

func TestClearAllData(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("ClearAds").Return(nil)
	mockStorage.On("ClearCRM").Return(nil)
	mockStorage.On("ClearMetrics").Return(nil)

	transformer := New(mockStorage)
	err := transformer.ClearAllData()

	assert.NoError(t, err)
	mockStorage.AssertExpectations(t)
}
