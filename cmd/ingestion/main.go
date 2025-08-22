package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"pricepulse/internal/clients"
	"pricepulse/internal/models"
	"pricepulse/internal/pubsub"
	"pricepulse/pkg/config"

	"github.com/sirupsen/logrus"
)

type IngestionService struct {
	config        *config.Config
	clientManager *clients.ClientManager
	publisher     *pubsub.Publisher
	logger        *logrus.Logger
	ticker        *time.Ticker
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		logrus.Fatalf("Failed to load configuration: %v", err)
	}

	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	binanceClient := clients.NewBinanceClient(cfg)
	coinbaseClient := clients.NewCoinbaseClient(cfg)
	krakenClient := clients.NewKrakenClient(cfg)
	alphaVantageClient := clients.NewAlphaVantageClient(cfg)

	clientManager := clients.NewClientManager(
		binanceClient,
		coinbaseClient,
		krakenClient,
		alphaVantageClient,
	)

	publisher, err := pubsub.NewPublisher(ctx, cfg)
	if err != nil {
		logrus.Fatalf("Failed to create publisher: %v", err)
	}
	defer publisher.Close()

	service := &IngestionService{
		config:        cfg,
		clientManager: clientManager,
		publisher:     publisher,
		logger:        logrus.New(),
		ctx:           ctx,
		cancel:        cancel,
	}

	if err := service.Start(); err != nil {
		logrus.Fatalf("Failed to start ingestion service: %v", err)
	}
}

func (s *IngestionService) Start() error {
	s.logger.Info("Starting price ingestion service")

	s.ticker = time.NewTicker(time.Duration(1000/s.config.RateLimitPerSecond) * time.Millisecond)
	defer s.ticker.Stop()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go s.ingestPrices()

	<-sigChan
	s.logger.Info("Shutting down ingestion service")
	s.cancel()
	s.wg.Wait()

	return nil
}

func (s *IngestionService) ingestPrices() {
	s.wg.Add(1)
	defer s.wg.Done()

	symbolsToIngest := map[models.DataSource][]string{
		models.DataSourceBinance:     {"BTCUSDT", "ETHUSDT"},
		models.DataSourceCoinbase:    {"BTC-USD", "ETH-USD"},
		models.DataSourceKraken:      {"XXBTZUSD", "XETHZUSD"},
		models.DataSourceAlphaVantage: {"AAPL", "GOOGL"},
	}

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-s.ticker.C:
			s.collectAndPublishPrices(symbolsToIngest)
		}
	}
}

func (s *IngestionService) collectAndPublishPrices(symbolsMap map[models.DataSource][]string) {
	for source, symbols := range symbolsMap {
		go func(src models.DataSource, syms []string) {
			s.wg.Add(1)
			defer s.wg.Done()

			client, err := s.clientManager.GetClient(src)
			if err != nil {
				s.logger.Errorf("Failed to get client for %s: %v", src, err)
				return
			}

			ctx, cancel := context.WithTimeout(s.ctx, s.config.RequestTimeout)
			defer cancel()

			prices, err := client.GetPrices(ctx, syms)
			if err != nil {
				s.logger.Errorf("Failed to get prices from %s: %v", src, err)
				return
			}

			if len(prices) == 0 {
				s.logger.Warnf("No prices received from %s", src)
				return
			}

			if err := s.publisher.PublishBatch(ctx, prices); err != nil {
				s.logger.Errorf("Failed to publish prices from %s: %v", src, err)
				return
			}

			s.logger.Infof("Successfully ingested %d prices from %s", len(prices), src)
		}(source, symbols)
	}
}