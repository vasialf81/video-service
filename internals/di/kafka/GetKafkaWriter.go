package kafka

import (
	"context"
	"time"

	kafka "github.com/segmentio/kafka-go"
	log "github.com/sirupsen/logrus"
)

func GetKafkaWriter(ctx context.Context, topicName string, isToWaitAcks bool) *kafka.Writer {
	brokerURL := GetBrokerUri()

	// Quick connectivity check
	conn, err := kafka.DialContext(ctx, "tcp", brokerURL)
	if err != nil {
		log.Fatalf("Failed to connect to Kafka broker at %s: %v", brokerURL, err)
	}
	defer func() { _ = conn.Close() }() // ignore close error

	log.Infof("Connected to Kafka broker at %s", brokerURL)

	var RequiredAcks kafka.RequiredAcks
	if isToWaitAcks {
		RequiredAcks = kafka.RequireOne
	} else {
		RequiredAcks = kafka.RequireNone
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokerURL),
		Topic:        topicName,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: RequiredAcks,
		Async:        false,
		BatchTimeout: 100 * time.Millisecond, // smaller batch timeout
	}

	return writer
}
