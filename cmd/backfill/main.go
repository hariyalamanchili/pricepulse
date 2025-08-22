package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"pricepulse/internal/clients"
	"pricepulse/internal/models"
	"pricepulse/internal/pubsub"
	"pricepulse/pkg/config"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

func main() {
	var (
		symbol    = flag.String("symbol", "", "Symbol to backfill (required)")
		source    = flag.String("source", "", "Data source (binance, coinbase, kraken, alphavantage)")
		startTime = flag.String("start", "", "Start time (RFC3339 format)")
		endTime   = flag.String("end", "", "End time (RFC3339 format)")
		dryRun    = flag.Bool("dry-run", false, "Dry run mode - don't publish messages")
	)
	flag.Parse()

	if *symbol == "" || *source == "" || *startTime == "" || *endTime == "" {
		fmt.Println("Usage: backfill -symbol=BTCUSDT -source=binance -start=2024-01-01T00:00:00Z -end=2024-01-02T00:00:00Z")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load configuration: %v", err)
	}

	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	ctx := context.Background()

	start, err := time.Parse(time.RFC3339, *startTime)
	if err != nil {
		logrus.Fatalf("Invalid start time format: %v", err)
	}

	end, err := time.Parse(time.RFC3339, *endTime)
	if err != nil {
		logrus.Fatalf("Invalid end time format: %v", err)
	}

	dataSource := models.DataSource(strings.ToLower(*source))
	
	var assetClass models.AssetClass
	switch dataSource {
	case models.DataSourceBinance, models.DataSourceCoinbase, models.DataSourceKraken:
		assetClass = models.AssetClassCrypto
	case models.DataSourceAlphaVantage:
		assetClass = models.AssetClassStock
	default:
		logrus.Fatalf("Unsupported data source: %s", *source)
	}

	if !*dryRun {
		publisher, err := pubsub.NewPublisher(ctx, cfg)
		if err != nil {
			logrus.Fatalf("Failed to create publisher: %v", err)
		}
		defer publisher.Close()

		backfillRequest := &models.BackfillRequest{
			Symbol:     *symbol,
			Source:     dataSource,
			AssetClass: assetClass,
			StartTime:  start,
			EndTime:    end,
			RequestID:  uuid.New().String(),
		}

		if err := publisher.PublishBackfillRequest(ctx, backfillRequest); err != nil {
			logrus.Fatalf("Failed to publish backfill request: %v", err)
		}

		logrus.Infof("Backfill request published successfully")
		logrus.Infof("Request ID: %s", backfillRequest.RequestID)
		logrus.Infof("Symbol: %s", backfillRequest.Symbol)
		logrus.Infof("Source: %s", backfillRequest.Source)
		logrus.Infof("Time range: %s to %s", start.Format(time.RFC3339), end.Format(time.RFC3339))
	} else {
		logrus.Infof("Dry run mode - backfill request:")
		logrus.Infof("Symbol: %s", *symbol)
		logrus.Infof("Source: %s", dataSource)
		logrus.Infof("Asset Class: %s", assetClass)
		logrus.Infof("Time range: %s to %s", start.Format(time.RFC3339), end.Format(time.RFC3339))
	}
}