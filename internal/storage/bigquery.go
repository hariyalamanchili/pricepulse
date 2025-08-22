package storage

import (
	"context"
	"fmt"

	"cloud.google.com/go/bigquery"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/pkg/config"
)

type BigQueryClient struct {
	client  *bigquery.Client
	dataset *bigquery.Dataset
	config  *config.Config
	logger  *logrus.Logger
}

func NewBigQueryClient(ctx context.Context, cfg *config.Config) (*BigQueryClient, error) {
	client, err := bigquery.NewClient(ctx, cfg.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create BigQuery client: %w", err)
	}

	dataset := client.Dataset(cfg.BigQueryDataset)
	
	if err := dataset.Create(ctx, &bigquery.DatasetMetadata{
		Location: "US",
		Description: "Price data for PricePulse application",
	}); err != nil {
		if !isDatasetAlreadyExistsError(err) {
			return nil, fmt.Errorf("failed to create dataset: %w", err)
		}
	}

	bqClient := &BigQueryClient{
		client:  client,
		dataset: dataset,
		config:  cfg,
		logger:  logrus.New(),
	}

	if err := bqClient.createTables(ctx); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return bqClient, nil
}

func (bq *BigQueryClient) createTables(ctx context.Context) error {
	if err := bq.createRawPriceDataTable(ctx); err != nil {
		return err
	}

	if err := bq.createProcessedPriceDataTable(ctx); err != nil {
		return err
	}

	return nil
}

func (bq *BigQueryClient) createRawPriceDataTable(ctx context.Context) error {
	table := bq.dataset.Table("raw_price_data")
	
	schema := bigquery.Schema{
		{Name: "id", Type: bigquery.StringFieldType, Required: true},
		{Name: "symbol", Type: bigquery.StringFieldType, Required: true},
		{Name: "price", Type: bigquery.NumericFieldType, Required: true},
		{Name: "volume", Type: bigquery.NumericFieldType, Required: false},
		{Name: "timestamp", Type: bigquery.TimestampFieldType, Required: true},
		{Name: "source", Type: bigquery.StringFieldType, Required: true},
		{Name: "asset_class", Type: bigquery.StringFieldType, Required: true},
		{Name: "raw_data", Type: bigquery.StringFieldType, Required: false},
		{Name: "ingested_at", Type: bigquery.TimestampFieldType, Required: true},
	}

	metadata := &bigquery.TableMetadata{
		Schema: schema,
		TimePartitioning: &bigquery.TimePartitioning{
			Field: "timestamp",
			Type:  bigquery.DayPartitioningType,
		},
		Clustering: &bigquery.Clustering{
			Fields: []string{"source", "symbol"},
		},
		Description: "Raw price data from external APIs",
	}

	if err := table.Create(ctx, metadata); err != nil {
		if !isTableAlreadyExistsError(err) {
			return fmt.Errorf("failed to create raw_price_data table: %w", err)
		}
	}

	bq.logger.Info("Raw price data table created or already exists")
	return nil
}

func (bq *BigQueryClient) createProcessedPriceDataTable(ctx context.Context) error {
	table := bq.dataset.Table("processed_price_data")
	
	schema := bigquery.Schema{
		{Name: "id", Type: bigquery.StringFieldType, Required: true},
		{Name: "symbol", Type: bigquery.StringFieldType, Required: true},
		{Name: "price", Type: bigquery.NumericFieldType, Required: true},
		{Name: "volume", Type: bigquery.NumericFieldType, Required: false},
		{Name: "timestamp", Type: bigquery.TimestampFieldType, Required: true},
		{Name: "source", Type: bigquery.StringFieldType, Required: true},
		{Name: "asset_class", Type: bigquery.StringFieldType, Required: true},
		{Name: "processed_at", Type: bigquery.TimestampFieldType, Required: true},
		{Name: "partition_date", Type: bigquery.StringFieldType, Required: true},
	}

	metadata := &bigquery.TableMetadata{
		Schema: schema,
		TimePartitioning: &bigquery.TimePartitioning{
			Field: "timestamp",
			Type:  bigquery.DayPartitioningType,
		},
		Clustering: &bigquery.Clustering{
			Fields: []string{"source", "symbol", "partition_date"},
		},
		Description: "Processed and cleaned price data",
	}

	if err := table.Create(ctx, metadata); err != nil {
		if !isTableAlreadyExistsError(err) {
			return fmt.Errorf("failed to create processed_price_data table: %w", err)
		}
	}

	bq.logger.Info("Processed price data table created or already exists")
	return nil
}

func (bq *BigQueryClient) QueryPriceData(ctx context.Context, query string) (*bigquery.RowIterator, error) {
	q := bq.client.Query(query)
	return q.Read(ctx)
}

func (bq *BigQueryClient) QueryPriceHistory(ctx context.Context, symbol string, source models.DataSource, startTime, endTime string) ([]*models.ProcessedPriceData, error) {
	query := fmt.Sprintf(`
		SELECT id, symbol, price, volume, timestamp, source, asset_class, processed_at, partition_date
		FROM %s.processed_price_data
		WHERE symbol = @symbol
		AND source = @source
		AND timestamp >= @start_time
		AND timestamp <= @end_time
		ORDER BY timestamp ASC
	`, bq.config.BigQueryDataset)

	q := bq.client.Query(query)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "symbol", Value: symbol},
		{Name: "source", Value: string(source)},
		{Name: "start_time", Value: startTime},
		{Name: "end_time", Value: endTime},
	}

	iter, err := q.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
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

	return results, nil
}

func (bq *BigQueryClient) Close() error {
	return bq.client.Close()
}

func isDatasetAlreadyExistsError(err error) bool {
	return err != nil && err.Error() == "googleapi: Error 409: Already Exists: Dataset"
}

func isTableAlreadyExistsError(err error) bool {
	return err != nil && err.Error() == "googleapi: Error 409: Already Exists: Table"
}