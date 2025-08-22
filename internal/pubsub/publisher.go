package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/pkg/config"
)

type Publisher struct {
	client *pubsub.Client
	topic  *pubsub.Topic
	logger *logrus.Logger
}

func NewPublisher(ctx context.Context, cfg *config.Config) (*Publisher, error) {
	client, err := pubsub.NewClient(ctx, cfg.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create pubsub client: %w", err)
	}

	topic := client.Topic(cfg.PubSubTopicID)
	exists, err := topic.Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to check topic existence: %w", err)
	}

	if !exists {
		topic, err = client.CreateTopic(ctx, cfg.PubSubTopicID)
		if err != nil {
			return nil, fmt.Errorf("failed to create topic: %w", err)
		}
		logrus.Infof("Created topic: %s", cfg.PubSubTopicID)
	}

	topic.PublishSettings = pubsub.PublishSettings{
		ByteThreshold:  1000,
		CountThreshold: 100,
		DelayThreshold: 10 * time.Millisecond,
	}

	return &Publisher{
		client: client,
		topic:  topic,
		logger: logrus.New(),
	}, nil
}

func (p *Publisher) PublishPriceData(ctx context.Context, data *models.RawPriceData) error {
	message := &models.PriceMessage{
		Data:        *data,
		MessageID:   uuid.New().String(),
		PublishTime: time.Now().UTC(),
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	result := p.topic.Publish(ctx, &pubsub.Message{
		Data: messageBytes,
		Attributes: map[string]string{
			"source":      string(data.Source),
			"symbol":      data.Symbol,
			"asset_class": string(data.AssetClass),
			"timestamp":   data.Timestamp.Format(time.RFC3339),
		},
	})

	_, err = result.Get(ctx)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	p.logger.Debugf("Published price data for %s from %s", data.Symbol, data.Source)
	return nil
}

func (p *Publisher) PublishBatch(ctx context.Context, data []*models.RawPriceData) error {
	var results []*pubsub.PublishResult

	for _, priceData := range data {
		message := &models.PriceMessage{
			Data:        *priceData,
			MessageID:   uuid.New().String(),
			PublishTime: time.Now().UTC(),
		}

		messageBytes, err := json.Marshal(message)
		if err != nil {
			p.logger.Errorf("Failed to marshal message for %s: %v", priceData.Symbol, err)
			continue
		}

		result := p.topic.Publish(ctx, &pubsub.Message{
			Data: messageBytes,
			Attributes: map[string]string{
				"source":      string(priceData.Source),
				"symbol":      priceData.Symbol,
				"asset_class": string(priceData.AssetClass),
				"timestamp":   priceData.Timestamp.Format(time.RFC3339),
			},
		})

		results = append(results, result)
	}

	var errors []error
	for i, result := range results {
		if _, err := result.Get(ctx); err != nil {
			errors = append(errors, fmt.Errorf("failed to publish message %d: %w", i, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to publish %d messages: %v", len(errors), errors)
	}

	p.logger.Infof("Successfully published %d price data messages", len(data))
	return nil
}

func (p *Publisher) PublishBackfillRequest(ctx context.Context, request *models.BackfillRequest) error {
	messageBytes, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal backfill request: %w", err)
	}

	result := p.topic.Publish(ctx, &pubsub.Message{
		Data: messageBytes,
		Attributes: map[string]string{
			"message_type": "backfill_request",
			"source":       string(request.Source),
			"symbol":       request.Symbol,
			"asset_class":  string(request.AssetClass),
			"request_id":   request.RequestID,
		},
	})

	_, err = result.Get(ctx)
	if err != nil {
		return fmt.Errorf("failed to publish backfill request: %w", err)
	}

	p.logger.Infof("Published backfill request for %s from %s", request.Symbol, request.Source)
	return nil
}

func (p *Publisher) Close() error {
	p.topic.Stop()
	return p.client.Close()
}