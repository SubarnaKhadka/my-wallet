package main

import (
	"context"
	"log"
	"my-wallet/services/notification-service/internal/config"
	"my-wallet/services/notification-service/internal/consumer"
	"my-wallet/services/notification-service/internal/processor"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.Load()

	notificationProcessor := processor.NewNotificationProcessor()

	notificationConsumer, err := consumer.NewNotificationConsumer(
		cfg.Kafka.Broker,
		cfg.Kafka.KafkaConsumerGroup,
		notificationProcessor,
	)

	if err != nil {
		log.Fatal("Failed to create consumer", err)
	}

	if err := notificationConsumer.Subscribe([]string{cfg.Kafka.KafkaTopics}); err != nil {
		log.Fatal("Failed to subscribe", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("Received shutdown signal")
		notificationConsumer.Close()
		cancel()
	}()

	log.Println("Starting notification service...")
	notificationConsumer.Start(ctx)
}
