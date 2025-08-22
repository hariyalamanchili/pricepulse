package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pricepulse/internal/models"
	"pricepulse/pkg/config"

	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
	"github.com/google/uuid"
)

type CoinbaseClient struct {
	httpClient *http.Client
	baseURL    string
	logger     *logrus.Logger
}

func NewCoinbaseClient(cfg *config.Config) *CoinbaseClient {
	return &CoinbaseClient{
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		baseURL: cfg.CoinbaseAPIURL,
		logger:  logrus.New(),
	}
}

func (c *CoinbaseClient) GetPrice(ctx context.Context, symbol string) (*models.RawPriceData, error) {
	productID := c.symbolToProductID(symbol)
	url := fmt.Sprintf("%s/products/%s/ticker", c.baseURL, productID)
	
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

	var tickerResp models.CoinbaseTickerResponse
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

	timestamp := time.Now().UTC()
	if tickerResp.Time != "" {
		if parsedTime, err := time.Parse(time.RFC3339, tickerResp.Time); err == nil {
			timestamp = parsedTime.UTC()
		}
	}

	rawDataBytes, _ := json.Marshal(tickerResp)

	return &models.RawPriceData{
		ID:         uuid.New().String(),
		Symbol:     symbol,
		Price:      price,
		Volume:     volume,
		Timestamp:  timestamp,
		Source:     models.DataSourceCoinbase,
		AssetClass: models.AssetClassCrypto,
		RawData:    string(rawDataBytes),
		IngestedAt: time.Now().UTC(),
	}, nil
}

func (c *CoinbaseClient) GetPrices(ctx context.Context, symbols []string) ([]*models.RawPriceData, error) {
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

func (c *CoinbaseClient) GetSupportedSymbols() []string {
	return []string{"BTC-USD", "ETH-USD", "ADA-USD", "DOT-USD", "LINK-USD"}
}

func (c *CoinbaseClient) symbolToProductID(symbol string) string {
	if strings.Contains(symbol, "-") {
		return symbol
	}
	
	symbolMap := map[string]string{
		"BTCUSDT": "BTC-USD",
		"ETHUSDT": "ETH-USD",
		"ADAUSDT": "ADA-USD",
		"DOTUSDT": "DOT-USD",
		"LINKUSDT": "LINK-USD",
	}
	
	if productID, exists := symbolMap[symbol]; exists {
		return productID
	}
	
	return symbol
}