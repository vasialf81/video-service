package kafka

import (
	"context"
	"fmt"
	"time"

	kafka "github.com/segmentio/kafka-go"
	log "github.com/sirupsen/logrus"
)

func GetKafkaReader(ctx context.Context, topicName string, isLastOffset bool) *kafka.Reader {
	brokerURL := GetBrokerUri()

	conn, err := kafka.DialContext(ctx, "tcp", brokerURL)
	if err != nil {
		log.Fatalf("Failed to connect to Kafka broker at %s: %v", brokerURL, err)
	}
	defer func() { _ = conn.Close() }() // ignore close error

	log.Infof("Connected to Kafka broker at %s", brokerURL)

	startOffset := kafka.FirstOffset
	minBytes := 4 * 1024
	maxBytes := 16 * 1024
	var groupID string

	if isLastOffset {
		startOffset = kafka.LastOffset // skip old messages in dev/test
		minBytes = 2
		maxBytes = 1024
		// Use a unique groupID for each dev/test reader
		groupID = fmt.Sprintf("dev-test-%d", time.Now().UnixNano())
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{brokerURL},
		Topic:       topicName,
		GroupID:     groupID,
		StartOffset: startOffset,
		MinBytes:    minBytes,
		MaxBytes:    maxBytes,
		MaxWait:     100 * time.Millisecond,
	})

	return reader
}
