package clients

import (
	"context"
	"fmt"
	"pricepulse/internal/models"
)

type PriceClient interface {
	GetPrice(ctx context.Context, symbol string) (*models.RawPriceData, error)
	GetPrices(ctx context.Context, symbols []string) ([]*models.RawPriceData, error)
	GetSupportedSymbols() []string
}

type ClientManager struct {
	clients map[models.DataSource]PriceClient
}

func NewClientManager(
	binance *BinanceClient,
	coinbase *CoinbaseClient,
	kraken *KrakenClient,
	alphavantage *AlphaVantageClient,
) *ClientManager {
	return &ClientManager{
		clients: map[models.DataSource]PriceClient{
			models.DataSourceBinance:     binance,
			models.DataSourceCoinbase:    coinbase,
			models.DataSourceKraken:      kraken,
			models.DataSourceAlphaVantage: alphavantage,
		},
	}
}

func (cm *ClientManager) GetClient(source models.DataSource) (PriceClient, error) {
	client, exists := cm.clients[source]
	if !exists {
		return nil, fmt.Errorf("unsupported data source: %s", source)
	}
	return client, nil
}

func (cm *ClientManager) GetAllClients() map[models.DataSource]PriceClient {
	return cm.clients
}