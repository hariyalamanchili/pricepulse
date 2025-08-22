package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"
	"pricepulse/internal/processing"
	"pricepulse/internal/pubsub"
	"pricepulse/internal/storage"
	"pricepulse/pkg/config"
)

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

	subscriber, err := pubsub.NewSubscriber(ctx, cfg, "price-data-processing")
	if err != nil {
		logrus.Fatalf("Failed to create subscriber: %v", err)
	}
	defer subscriber.Close()

	bqClient, err := storage.NewBigQueryClient(ctx, cfg)
	if err != nil {
		logrus.Fatalf("Failed to create BigQuery client: %v", err)
	}
	defer bqClient.Close()

	gcsClient, err := storage.NewGCSClient(ctx, cfg)
	if err != nil {
		logrus.Fatalf("Failed to create GCS client: %v", err)
	}
	defer gcsClient.Close()

	processor := processing.NewSimpleProcessor(cfg, subscriber, bqClient, gcsClient)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := processor.Start(ctx); err != nil {
			logrus.Errorf("Processor error: %v", err)
			cancel()
		}
	}()

	<-sigChan
	logrus.Info("Shutting down processor")
	cancel()
}