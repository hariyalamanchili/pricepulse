package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"pricepulse/internal/models"
	"pricepulse/pkg/config"

	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
	"github.com/google/uuid"
)

type AlphaVantageClient struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	logger     *logrus.Logger
}

func NewAlphaVantageClient(cfg *config.Config) *AlphaVantageClient {
	return &AlphaVantageClient{
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		baseURL: cfg.AlphaVantageAPIURL,
		apiKey:  cfg.AlphaVantageAPIKey,
		logger:  logrus.New(),
	}
}

func (c *AlphaVantageClient) GetPrice(ctx context.Context, symbol string) (*models.RawPriceData, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("Alpha Vantage API key not configured")
	}

	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", c.baseURL, symbol, c.apiKey)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var apiResp models.AlphaVantageResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Note != "" {
		return nil, fmt.Errorf("API rate limit exceeded: %s", apiResp.Note)
	}

	if apiResp.Information != "" {
		return nil, fmt.Errorf("API information: %s", apiResp.Information)
	}

	quote := apiResp.GlobalQuote
	if quote.Symbol == "" {
		return nil, fmt.Errorf("no data returned for symbol %s", symbol)
	}

	price, err := decimal.NewFromString(quote.Price)
	if err != nil {
		return nil, fmt.Errorf("failed to parse price: %w", err)
	}

	var volume decimal.Decimal
	if quote.Volume != "" {
		volume, err = decimal.NewFromString(quote.Volume)
		if err != nil {
			c.logger.Warnf("Failed to parse volume for %s: %v", symbol, err)
		}
	}

	timestamp := time.Now().UTC()
	if quote.LatestTradingDay != "" {
		if parsedTime, err := time.Parse("2006-01-02", quote.LatestTradingDay); err == nil {
			timestamp = parsedTime.UTC()
		}
	}

	rawDataBytes, _ := json.Marshal(apiResp)

	return &models.RawPriceData{
		ID:         uuid.New().String(),
		Symbol:     symbol,
		Price:      price,
		Volume:     volume,
		Timestamp:  timestamp,
		Source:     models.DataSourceAlphaVantage,
		AssetClass: models.AssetClassStock,
		RawData:    string(rawDataBytes),
		IngestedAt: time.Now().UTC(),
	}, nil
}

func (c *AlphaVantageClient) GetPrices(ctx context.Context, symbols []string) ([]*models.RawPriceData, error) {
	var prices []*models.RawPriceData
	var errors []error

	for _, symbol := range symbols {
		price, err := c.GetPrice(ctx, symbol)
		if err != nil {
			c.logger.Errorf("Failed to get price for %s: %v", symbol, err)
			errors = append(errors, err)
			continue
		}
		prices = append(prices, price)
		
		time.Sleep(200 * time.Millisecond)
	}

	if len(errors) > 0 && len(prices) == 0 {
		return nil, fmt.Errorf("failed to get any prices: %d errors", len(errors))
	}

	return prices, nil
}

func (c *AlphaVantageClient) GetSupportedSymbols() []string {
	return []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"}
}