package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"my-wallet/services/notification-service/internal/model"
	"my-wallet/services/notification-service/internal/processor"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type NotificationConsumer struct {
	consumer  *kafka.Consumer
	processor *processor.NotificationProcessor
}

func NewNotificationConsumer(
	brokers string,
	groupID string,
	processor *processor.NotificationProcessor,
) (*NotificationConsumer, error) {
	consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  brokers,
		"group.id":           groupID,
		"auto.offset.reset":  "latest",
		"enable.auto.commit": false,
	})
	if err != nil {
		return nil, err
	}

	return &NotificationConsumer{
		consumer:  consumer,
		processor: processor,
	}, nil
}

func (c *NotificationConsumer) Subscribe(topics []string) error {
	return c.consumer.SubscribeTopics(topics, nil)
}

func (c *NotificationConsumer) Start(ctx context.Context) {
	log.Printf("Starting notification consumer...")

	for {
		select {
		case <-ctx.Done():
			c.Close()
			return

		default:
			msg, err := c.consumer.ReadMessage(-1)
			if err != nil {
				log.Printf("Error reading message: %v", err)
				continue
			}

			if err := c.processMessage(msg); err != nil {
				log.Printf("Processing failed: %v", err)
				continue
			}

			if _, err = c.consumer.CommitMessage(msg); err != nil {
				log.Printf("Commit failed: %v", err)
			}
		}
	}
}

func (c *NotificationConsumer) processMessage(msg *kafka.Message) error {
	topic := *msg.TopicPartition.Topic
	messageValue := string(msg.Value)

	if strings.Contains(topic, "transaction") || strings.Contains(messageValue, "transaction") {
		return c.processTransactionEvent(messageValue)
	}

	if strings.Contains(topic, "user") || strings.Contains(messageValue, "user") {
		return c.processUserEvent(messageValue)
	}

	return fmt.Errorf("unknown message type from topic: %s", topic)
}

func (c *NotificationConsumer) processTransactionEvent(messageValue string) error {
	var txEvent model.TransactionEvent
	if err := json.Unmarshal([]byte(messageValue), &txEvent); err != nil {
		return fmt.Errorf("failed to parse TransactionEvent: %w", err)
	}

	notifications, err := c.processor.ProcessTransactionEvent(&txEvent)
	if err != nil {
		return fmt.Errorf("failed to process transaction event: %w", err)
	}

	for _, notification := range notifications {
		c.processor.LogNotification(notification)
	}

	return nil
}

func (c *NotificationConsumer) processUserEvent(messageValue string) error {
	var userEvent model.UserEvent
	if err := json.Unmarshal([]byte(messageValue), &userEvent); err != nil {
		return fmt.Errorf("failed to parse UserEvent: %w", err)
	}

	notifications, err := c.processor.ProcessUserEvent(&userEvent)
	if err != nil {
		return fmt.Errorf("failed to process user event: %w", err)
	}

	for _, notification := range notifications {
		c.processor.LogNotification(notification)
	}

	return nil
}

func (c *NotificationConsumer) Close() {
	log.Println("Closing Notification Consumer")
	if c.consumer != nil {
		if err := c.consumer.Close(); err != nil {
			log.Panic("Failed to close consumer", err)
		}
	}
}
