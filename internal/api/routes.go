package api

import (
	"github.com/gin-gonic/gin"
	"pricepulse/internal/storage"
)

func SetupRoutes(router *gin.Engine, bqClient *storage.BigQueryClient) {
	handler := NewHandler(bqClient)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handler.Health)
		
		v1.GET("/prices/history", handler.GetPriceHistory)
		v1.GET("/prices/latest", handler.GetLatestPrices)
		
		v1.GET("/assets/supported", handler.GetSupportedAssets)
	}

	router.GET("/health", handler.Health)
}