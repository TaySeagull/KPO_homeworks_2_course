package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"
	"vyshmarket/internal/platform/event"

	"github.com/segmentio/kafka-go"
)

// Publisher
type Publisher struct{ writer *kafka.Writer }

// Create a new publisher
func NewPublisher(brokers []string) *Publisher {
	return &Publisher{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
			Async:        false,
		},
	}
}

// Publication
func (publisher *Publisher) Publish(ctx context.Context, topic string, message event.Message) error {
	val, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return publisher.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   []byte(message.OrderID),
		Value: val,
	})
}

// Close the publisher
func (publisher *Publisher) Close() error {
	return publisher.writer.Close()
}

// The reader of the messages
type Consumer struct {
	reader *kafka.Reader
	topic  string
}

// Create a new consumer
func NewConsumer(brokers []string, topic, group string) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        group,
			MinBytes:       1,
			MaxBytes:       10e6,
			CommitInterval: 0,
		}),
		topic: topic,
	}
}

// Run the consumer
func (consumer *Consumer) Run(
	ctx context.Context,
	handle func(context.Context, event.Message) error,
) error {
	for {
		message, err := consumer.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			log.Printf("kafka consumer [%s]: fetch message: %v", consumer.topic, err)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
				continue
			}
		}

		var messageEvent event.Message
		if err = json.Unmarshal(message.Value, &messageEvent); err != nil {
			log.Printf("kafka consumer [%s]: decode message: %v", consumer.topic, err)
			continue
		}

		// Retry processing until successful or context cancellation
		for {
			err = handle(ctx, messageEvent)
			if err == nil {
				err = consumer.reader.CommitMessages(ctx, message)
			}

			if err == nil {
				break
			}

			log.Printf("kafka consumer [%s]: process message %s: %v",
				consumer.topic, messageEvent.ID, err)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
	}
}

// Close the consumer
func (consumer *Consumer) Close() error {
	return consumer.reader.Close()
}
