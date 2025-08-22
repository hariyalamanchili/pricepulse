package processing

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/bigqueryio"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/pubsubio"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/log"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/pkg/config"
)

type DataflowProcessor struct {
	config *config.Config
	logger *logrus.Logger
}

func NewDataflowProcessor(cfg *config.Config) *DataflowProcessor {
	return &DataflowProcessor{
		config: cfg,
		logger: logrus.New(),
	}
}

func (dp *DataflowProcessor) CreatePipeline() *beam.Pipeline {
	beam.Init()
	p := beam.NewPipeline()
	s := p.Root()

	subscription := fmt.Sprintf("projects/%s/subscriptions/price-data-processing", dp.config.ProjectID)
	
	messages := pubsubio.Read(s, dp.config.ProjectID, "", subscription)

	parsedMessages := beam.ParDo(s, dp.parseMessage, messages)

	validatedMessages := beam.ParDo(s, dp.validateAndClean, parsedMessages)

	deduplicatedMessages := beam.ParDo(s, dp.deduplicate, validatedMessages)

	processedMessages := beam.ParDo(s, dp.transformToProcessed, deduplicatedMessages)

	rawTable := fmt.Sprintf("%s:%s.raw_price_data", dp.config.ProjectID, dp.config.BigQueryDataset)
	processedTable := fmt.Sprintf("%s:%s.processed_price_data", dp.config.ProjectID, dp.config.BigQueryDataset)

	bigqueryio.Write(s, rawTable, validatedMessages)
	bigqueryio.Write(s, processedTable, processedMessages)

	return p
}

func (dp *DataflowProcessor) parseMessage(ctx context.Context, element []byte) (*models.PriceMessage, error) {
	var message models.PriceMessage
	if err := json.Unmarshal(element, &message); err != nil {
		log.Errorf(ctx, "Failed to parse message: %v", err)
		return nil, err
	}
	return &message, nil
}

func (dp *DataflowProcessor) validateAndClean(ctx context.Context, message *models.PriceMessage) (*models.RawPriceData, error) {
	data := &message.Data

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

	log.Infof(ctx, "Validated price data for %s from %s: %s", data.Symbol, data.Source, data.Price.String())
	return data, nil
}

func (dp *DataflowProcessor) deduplicate(ctx context.Context, data *models.RawPriceData) (*models.RawPriceData, error) {
	return data, nil
}

func (dp *DataflowProcessor) transformToProcessed(ctx context.Context, rawData *models.RawPriceData) (*models.ProcessedPriceData, error) {
	processed := &models.ProcessedPriceData{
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

	log.Infof(ctx, "Processed price data for %s: %s", processed.Symbol, processed.Price.String())
	return processed, nil
}