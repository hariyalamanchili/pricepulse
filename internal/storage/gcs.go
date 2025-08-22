package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cloud.google.com/go/storage"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/pkg/config"
)

type GCSClient struct {
	client *storage.Client
	bucket *storage.BucketHandle
	config *config.Config
	logger *logrus.Logger
}

func NewGCSClient(ctx context.Context, cfg *config.Config) (*GCSClient, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %w", err)
	}

	bucket := client.Bucket(cfg.GCSBucket)
	
	if _, err := bucket.Attrs(ctx); err != nil {
		if err == storage.ErrBucketNotExist {
			if err := bucket.Create(ctx, cfg.ProjectID, &storage.BucketAttrs{
				Location: "US",
				VersioningEnabled: true,
				Lifecycle: storage.Lifecycle{
					Rules: []storage.LifecycleRule{
						{
							Action: storage.LifecycleAction{Type: "Delete"},
							Condition: storage.LifecycleCondition{
								AgeInDays: 2555,
							},
						},
					},
				},
			}); err != nil {
				return nil, fmt.Errorf("failed to create bucket: %w", err)
			}
			logrus.Infof("Created GCS bucket: %s", cfg.GCSBucket)
		} else {
			return nil, fmt.Errorf("failed to access bucket: %w", err)
		}
	}

	return &GCSClient{
		client: client,
		bucket: bucket,
		config: cfg,
		logger: logrus.New(),
	}, nil
}

func (gcs *GCSClient) StorePriceData(ctx context.Context, data []*models.RawPriceData) error {
	timestamp := time.Now().UTC()
	objectPath := fmt.Sprintf("raw-data/%s/%s/%s/%s.json",
		timestamp.Format("2006"),
		timestamp.Format("01"),
		timestamp.Format("02"),
		timestamp.Format("15-04-05"))

	object := gcs.bucket.Object(objectPath)
	writer := object.NewWriter(ctx)
	writer.ContentType = "application/json"
	
	defer writer.Close()

	if err := json.NewEncoder(writer).Encode(data); err != nil {
		return fmt.Errorf("failed to write data to GCS: %w", err)
	}

	gcs.logger.Infof("Stored %d price records to GCS: %s", len(data), objectPath)
	return nil
}

func (gcs *GCSClient) StoreProcessedData(ctx context.Context, data []*models.ProcessedPriceData) error {
	timestamp := time.Now().UTC()
	objectPath := fmt.Sprintf("processed-data/%s/%s/%s/%s.json",
		timestamp.Format("2006"),
		timestamp.Format("01"),
		timestamp.Format("02"),
		timestamp.Format("15-04-05"))

	object := gcs.bucket.Object(objectPath)
	writer := object.NewWriter(ctx)
	writer.ContentType = "application/json"
	
	defer writer.Close()

	if err := json.NewEncoder(writer).Encode(data); err != nil {
		return fmt.Errorf("failed to write processed data to GCS: %w", err)
	}

	gcs.logger.Infof("Stored %d processed records to GCS: %s", len(data), objectPath)
	return nil
}

func (gcs *GCSClient) ListObjects(ctx context.Context, prefix string) ([]string, error) {
	var objects []string
	
	it := gcs.bucket.Objects(ctx, &storage.Query{Prefix: prefix})
	for {
		attrs, err := it.Next()
		if err != nil {
			break
		}
		objects = append(objects, attrs.Name)
	}

	return objects, nil
}

func (gcs *GCSClient) Close() error {
	return gcs.client.Close()
}