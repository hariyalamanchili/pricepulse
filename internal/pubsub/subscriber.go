package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/sirupsen/logrus"
	"pricepulse/internal/models"
	"pricepulse/pkg/config"
)

type MessageHandler func(ctx context.Context, msg *models.PriceMessage) error

type Subscriber struct {
	client       *pubsub.Client
	subscription *pubsub.Subscription
	logger       *logrus.Logger
}

func NewSubscriber(ctx context.Context, cfg *config.Config, subscriptionID string) (*Subscriber, error) {
	client, err := pubsub.NewClient(ctx, cfg.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create pubsub client: %w", err)
	}

	subscription := client.Subscription(subscriptionID)
	exists, err := subscription.Exists(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to check subscription existence: %w", err)
	}

	if !exists {
		topic := client.Topic(cfg.PubSubTopicID)
		subscription, err = client.CreateSubscription(ctx, subscriptionID, pubsub.SubscriptionConfig{
			Topic:       topic,
			AckDeadline: 60 * time.Second,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create subscription: %w", err)
		}
		logrus.Infof("Created subscription: %s", subscriptionID)
	}

	subscription.ReceiveSettings = pubsub.ReceiveSettings{
		MaxConcurrentHandlers: 10,
		MaxOutstandingMessages: 1000,
	}

	return &Subscriber{
		client:       client,
		subscription: subscription,
		logger:       logrus.New(),
	}, nil
}

func (s *Subscriber) Subscribe(ctx context.Context, handler MessageHandler) error {
	return s.subscription.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		var priceMessage models.PriceMessage
		if err := json.Unmarshal(msg.Data, &priceMessage); err != nil {
			s.logger.Errorf("Failed to unmarshal message: %v", err)
			msg.Nack()
			return
		}

		if err := handler(ctx, &priceMessage); err != nil {
			s.logger.Errorf("Failed to handle message: %v", err)
			msg.Nack()
			return
		}

		msg.Ack()
	})
}

func (s *Subscriber) Close() error {
	return s.client.Close()
}