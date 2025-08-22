package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type AssetClass string

const (
	AssetClassCrypto     AssetClass = "crypto"
	AssetClassStock      AssetClass = "stock"
	AssetClassCommodity  AssetClass = "commodity"
)

type DataSource string

const (
	DataSourceBinance    DataSource = "binance"
	DataSourceCoinbase   DataSource = "coinbase"
	DataSourceKraken     DataSource = "kraken"
	DataSourceAlphaVantage DataSource = "alphavantage"
)

type RawPriceData struct {
	ID          string          `json:"id" bigquery:"id"`
	Symbol      string          `json:"symbol" bigquery:"symbol"`
	Price       decimal.Decimal `json:"price" bigquery:"price"`
	Volume      decimal.Decimal `json:"volume,omitempty" bigquery:"volume"`
	Timestamp   time.Time       `json:"timestamp" bigquery:"timestamp"`
	Source      DataSource      `json:"source" bigquery:"source"`
	AssetClass  AssetClass      `json:"asset_class" bigquery:"asset_class"`
	RawData     string          `json:"raw_data" bigquery:"raw_data"`
	IngestedAt  time.Time       `json:"ingested_at" bigquery:"ingested_at"`
}

type ProcessedPriceData struct {
	ID         string          `json:"id" bigquery:"id"`
	Symbol     string          `json:"symbol" bigquery:"symbol"`
	Price      decimal.Decimal `json:"price" bigquery:"price"`
	Volume     decimal.Decimal `json:"volume,omitempty" bigquery:"volume"`
	Timestamp  time.Time       `json:"timestamp" bigquery:"timestamp"`
	Source     DataSource      `json:"source" bigquery:"source"`
	AssetClass AssetClass      `json:"asset_class" bigquery:"asset_class"`
	ProcessedAt time.Time      `json:"processed_at" bigquery:"processed_at"`
	
	// Partitioning fields for BigQuery
	PartitionDate string `json:"partition_date" bigquery:"partition_date"`
}

type PriceMessage struct {
	Data      RawPriceData `json:"data"`
	MessageID string       `json:"message_id"`
	PublishTime time.Time  `json:"publish_time"`
}

type BackfillRequest struct {
	Symbol     string     `json:"symbol"`
	Source     DataSource `json:"source"`
	AssetClass AssetClass `json:"asset_class"`
	StartTime  time.Time  `json:"start_time"`
	EndTime    time.Time  `json:"end_time"`
	RequestID  string     `json:"request_id"`
}