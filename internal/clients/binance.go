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

type BinanceClient struct {
	httpClient *http.Client
	baseURL    string
	logger     *logrus.Logger
}

func NewBinanceClient(cfg *config.Config) *BinanceClient {
	return &BinanceClient{
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		baseURL: cfg.BinanceAPIURL,
		logger:  logrus.New(),
	}
}

func (c *BinanceClient) GetPrice(ctx context.Context, symbol string) (*models.RawPriceData, error) {
	url := fmt.Sprintf("%s/ticker/price?symbol=%s", c.baseURL, symbol)
	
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

	var tickerResp models.BinanceTickerResponse
	if err := json.NewDecoder(resp.Body).Decode(&tickerResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	price, err := decimal.NewFromString(tickerResp.Price)
	if err != nil {
		return nil, fmt.Errorf("failed to parse price: %w", err)
	}

	var volume decimal.Decimal
	if tickerResp.Volume != "" {
		volume, err = decimal.NewFromString(tickerResp.Volume)
		if err != nil {
			c.logger.Warnf("Failed to parse volume for %s: %v", symbol, err)
		}
	}

	rawDataBytes, _ := json.Marshal(tickerResp)

	return &models.RawPriceData{
		ID:         uuid.New().String(),
		Symbol:     symbol,
		Price:      price,
		Volume:     volume,
		Timestamp:  time.Now().UTC(),
		Source:     models.DataSourceBinance,
		AssetClass: models.AssetClassCrypto,
		RawData:    string(rawDataBytes),
		IngestedAt: time.Now().UTC(),
	}, nil
}

func (c *BinanceClient) GetPrices(ctx context.Context, symbols []string) ([]*models.RawPriceData, error) {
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
	}

	if len(errors) > 0 && len(prices) == 0 {
		return nil, fmt.Errorf("failed to get any prices: %d errors", len(errors))
	}

	return prices, nil
}

func (c *BinanceClient) GetSupportedSymbols() []string {
	return []string{"BTCUSDT", "ETHUSDT", "ADAUSDT", "DOTUSDT", "LINKUSDT"}
}