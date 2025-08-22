package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/internal/storage"
)

type Handler struct {
	bqClient *storage.BigQueryClient
	logger   *logrus.Logger
}

func NewHandler(bqClient *storage.BigQueryClient) *Handler {
	return &Handler{
		bqClient: bqClient,
		logger:   logrus.New(),
	}
}

type PriceHistoryRequest struct {
	Symbol    string `form:"symbol" binding:"required"`
	Source    string `form:"source" binding:"required"`
	StartTime string `form:"start_time" binding:"required"`
	EndTime   string `form:"end_time" binding:"required"`
	Limit     int    `form:"limit"`
}

type PriceHistoryResponse struct {
	Symbol     string                        `json:"symbol"`
	Source     string                        `json:"source"`
	StartTime  string                        `json:"start_time"`
	EndTime    string                        `json:"end_time"`
	Count      int                           `json:"count"`
	PriceData  []*models.ProcessedPriceData  `json:"price_data"`
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

func (h *Handler) GetPriceHistory(c *gin.Context) {
	var req PriceHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Limit <= 0 {
		req.Limit = 1000
	}

	if req.Limit > 10000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit cannot exceed 10000"})
		return
	}

	startTime, err := time.Parse(time.RFC3339, req.StartTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_time format, use RFC3339"})
		return
	}

	endTime, err := time.Parse(time.RFC3339, req.EndTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_time format, use RFC3339"})
		return
	}

	if endTime.Before(startTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_time must be after start_time"})
		return
	}

	source := models.DataSource(req.Source)
	data, err := h.bqClient.QueryPriceHistory(c.Request.Context(), req.Symbol, source, req.StartTime, req.EndTime)
	if err != nil {
		h.logger.Errorf("Failed to query price history: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query price data"})
		return
	}

	if len(data) > req.Limit {
		data = data[:req.Limit]
	}

	response := &PriceHistoryResponse{
		Symbol:    req.Symbol,
		Source:    req.Source,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Count:     len(data),
		PriceData: data,
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetLatestPrices(c *gin.Context) {
	symbol := c.Query("symbol")
	source := c.Query("source")
	limit := c.DefaultQuery("limit", "10")

	limitInt, err := strconv.Atoi(limit)
	if err != nil || limitInt <= 0 {
		limitInt = 10
	}

	if limitInt > 100 {
		limitInt = 100
	}

	var whereClause string
	if symbol != "" {
		whereClause += " AND symbol = '" + symbol + "'"
	}
	if source != "" {
		whereClause += " AND source = '" + source + "'"
	}

	query := `
		SELECT id, symbol, price, volume, timestamp, source, asset_class, processed_at, partition_date
		FROM processed_price_data
		WHERE timestamp >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 1 HOUR)
		` + whereClause + `
		ORDER BY timestamp DESC
		LIMIT ` + strconv.Itoa(limitInt)

	iter, err := h.bqClient.QueryPriceData(c.Request.Context(), query)
	if err != nil {
		h.logger.Errorf("Failed to query latest prices: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query latest prices"})
		return
	}

	var results []*models.ProcessedPriceData
	for {
		var row models.ProcessedPriceData
		err := iter.Next(&row)
		if err == nil {
			results = append(results, &row)
		} else {
			break
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(results),
		"data":  results,
	})
}

func (h *Handler) GetSupportedAssets(c *gin.Context) {
	assets := map[string]interface{}{
		"crypto": map[string][]string{
			"binance":  {"BTCUSDT", "ETHUSDT", "ADAUSDT", "DOTUSDT", "LINKUSDT"},
			"coinbase": {"BTC-USD", "ETH-USD", "ADA-USD", "DOT-USD", "LINK-USD"},
			"kraken":   {"XXBTZUSD", "XETHZUSD", "ADAUSD", "DOTUSD", "LINKUSD"},
		},
		"stocks": map[string][]string{
			"alphavantage": {"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"},
		},
	}

	c.JSON(http.StatusOK, assets)
}

func (h *Handler) Health(c *gin.Context) {
	response := &HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0",
	}

	c.JSON(http.StatusOK, response)
}