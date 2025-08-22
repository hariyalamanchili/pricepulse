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

type KrakenClient struct {
	httpClient *http.Client
	baseURL    string
	logger     *logrus.Logger
}

func NewKrakenClient(cfg *config.Config) *KrakenClient {
	return &KrakenClient{
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
		baseURL: cfg.KrakenAPIURL,
		logger:  logrus.New(),
	}
}

func (c *KrakenClient) GetPrice(ctx context.Context, symbol string) (*models.RawPriceData, error) {
	krakenSymbol := c.symbolToKrakenPair(symbol)
	url := fmt.Sprintf("%s/Ticker?pair=%s", c.baseURL, krakenSymbol)
	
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

	var tickerResp models.KrakenTickerResponse
	if err := json.NewDecoder(resp.Body).Decode(&tickerResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(tickerResp.Error) > 0 {
		return nil, fmt.Errorf("API error: %s", strings.Join(tickerResp.Error, ", "))
	}

	if len(tickerResp.Result) == 0 {
		return nil, fmt.Errorf("no data returned for symbol %s", symbol)
	}

	var tickerData models.KrakenTickerData
	for _, data := range tickerResp.Result {
		tickerData = data
		break
	}

	if len(tickerData.Last) == 0 {
		return nil, fmt.Errorf("no price data available for %s", symbol)
	}

	price, err := decimal.NewFromString(tickerData.Last[0])
	if err != nil {
		return nil, fmt.Errorf("failed to parse price: %w", err)
	}

	var volume decimal.Decimal
	if len(tickerData.Volume) > 0 {
		volume, err = decimal.NewFromString(tickerData.Volume[1])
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
		Source:     models.DataSourceKraken,
		AssetClass: models.AssetClassCrypto,
		RawData:    string(rawDataBytes),
		IngestedAt: time.Now().UTC(),
	}, nil
}

func (c *KrakenClient) GetPrices(ctx context.Context, symbols []string) ([]*models.RawPriceData, error) {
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

func (c *KrakenClient) GetSupportedSymbols() []string {
	return []string{"XXBTZUSD", "XETHZUSD", "ADAUSD", "DOTUSD", "LINKUSD"}
}

func (c *KrakenClient) symbolToKrakenPair(symbol string) string {
	symbolMap := map[string]string{
		"BTCUSDT": "XXBTZUSD",
		"ETHUSDT": "XETHZUSD",
		"ADAUSDT": "ADAUSD",
		"DOTUSDT": "DOTUSD",
		"LINKUSDT": "LINKUSD",
		"BTC-USD": "XXBTZUSD",
		"ETH-USD": "XETHZUSD",
		"ADA-USD": "ADAUSD",
		"DOT-USD": "DOTUSD",
		"LINK-USD": "LINKUSD",
	}
	
	if krakenPair, exists := symbolMap[symbol]; exists {
		return krakenPair
	}
	
	return symbol
}