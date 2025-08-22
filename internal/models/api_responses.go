package models

import (
	"github.com/shopspring/decimal"
)

type BinanceTickerResponse struct {
	Symbol string          `json:"symbol"`
	Price  string          `json:"price"`
	Volume string          `json:"volume,omitempty"`
}

type CoinbaseTickerResponse struct {
	ProductID string          `json:"product_id"`
	Price     string          `json:"price"`
	Volume    string          `json:"volume_24h,omitempty"`
	Time      string          `json:"time"`
}

type KrakenTickerResponse struct {
	Error  []string                       `json:"error"`
	Result map[string]KrakenTickerData    `json:"result"`
}

type KrakenTickerData struct {
	Ask    []string `json:"a"`
	Bid    []string `json:"b"`
	Last   []string `json:"c"`
	Volume []string `json:"v"`
	High   []string `json:"h"`
	Low    []string `json:"l"`
	Open   string   `json:"o"`
}

type AlphaVantageResponse struct {
	GlobalQuote AlphaVantageQuote `json:"Global Quote"`
	Note        string            `json:"Note,omitempty"`
	Information string            `json:"Information,omitempty"`
}

type AlphaVantageQuote struct {
	Symbol           string `json:"01. symbol"`
	Open             string `json:"02. open"`
	High             string `json:"03. high"`
	Low              string `json:"04. low"`
	Price            string `json:"05. price"`
	Volume           string `json:"06. volume"`
	LatestTradingDay string `json:"07. latest trading day"`
	PreviousClose    string `json:"08. previous close"`
	Change           string `json:"09. change"`
	ChangePercent    string `json:"10. change percent"`
}

type APIError struct {
	Source  DataSource `json:"source"`
	Symbol  string     `json:"symbol"`
	Error   string     `json:"error"`
	Code    int        `json:"code,omitempty"`
	Retryable bool     `json:"retryable"`
}