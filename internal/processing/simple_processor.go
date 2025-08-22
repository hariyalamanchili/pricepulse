package processing

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/internal/pubsub"
	"pricepulse/internal/storage"
	"pricepulse/pkg/config"
)

type SimpleProcessor struct {
	config    *config.Config
	subscriber *pubsub.Subscriber
	bqClient  *storage.BigQueryClient
	gcsClient *storage.GCSClient
	logger    *logrus.Logger
}

func NewSimpleProcessor(cfg *config.Config, subscriber *pubsub.Subscriber, bqClient *storage.BigQueryClient, gcsClient *storage.GCSClient) *SimpleProcessor {
	return &SimpleProcessor{
		config:    cfg,
		subscriber: subscriber,
		bqClient:  bqClient,
		gcsClient: gcsClient,
		logger:    logrus.New(),
	}
}

func (sp *SimpleProcessor) Start(ctx context.Context) error {
	sp.logger.Info("Starting simple processor")
	
	return sp.subscriber.Subscribe(ctx, sp.processMessage)
}

func (sp *SimpleProcessor) processMessage(ctx context.Context, message *models.PriceMessage) error {
	rawData := &message.Data

	validatedData, err := sp.validateAndClean(rawData)
	if err != nil {
		sp.logger.Errorf("Validation failed for message %s: %v", message.MessageID, err)
		return err
	}

	processedData := sp.transformToProcessed(validatedData)

	if err := sp.storeData(ctx, validatedData, processedData); err != nil {
		sp.logger.Errorf("Failed to store data for message %s: %v", message.MessageID, err)
		return err
	}

	sp.logger.Infof("Successfully processed message for %s from %s", validatedData.Symbol, validatedData.Source)
	return nil
}

func (sp *SimpleProcessor) validateAndClean(data *models.RawPriceData) (*models.RawPriceData, error) {
	if data.Symbol == "" {
		return nil, fmt.Errorf("missing symbol")
	}

	if data.Price.IsZero() || data.Price.IsNegative() {
		return nil, fmt.Errorf("invalid price: %s", data.Price.String())
	}

	if data.Source == "" {
		return nil, fmt.Errorf("missing source")
	}

	if data.AssetClass == "" {
		return nil, fmt.Errorf("missing asset class")
	}

	if data.Timestamp.IsZero() {
		return nil, fmt.Errorf("missing or invalid timestamp")
	}

	data.Symbol = strings.ToUpper(strings.TrimSpace(data.Symbol))

	if data.IngestedAt.IsZero() {
		data.IngestedAt = time.Now().UTC()
	}

	return data, nil
}

func (sp *SimpleProcessor) transformToProcessed(rawData *models.RawPriceData) *models.ProcessedPriceData {
	return &models.ProcessedPriceData{
		ID:            rawData.ID,
		Symbol:        rawData.Symbol,
		Price:         rawData.Price,
		Volume:        rawData.Volume,
		Timestamp:     rawData.Timestamp,
		Source:        rawData.Source,
		AssetClass:    rawData.AssetClass,
		ProcessedAt:   time.Now().UTC(),
		PartitionDate: rawData.Timestamp.Format("2006-01-02"),
	}
}

func (sp *SimpleProcessor) storeData(ctx context.Context, rawData *models.RawPriceData, processedData *models.ProcessedPriceData) error {
	if err := sp.gcsClient.StorePriceData(ctx, []*models.RawPriceData{rawData}); err != nil {
		sp.logger.Warnf("Failed to store raw data to GCS: %v", err)
	}

	if err := sp.gcsClient.StoreProcessedData(ctx, []*models.ProcessedPriceData{processedData}); err != nil {
		sp.logger.Warnf("Failed to store processed data to GCS: %v", err)
	}

	return nil
}