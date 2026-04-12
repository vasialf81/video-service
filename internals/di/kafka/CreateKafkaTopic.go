package kafka

import (
	"time"

	kafka "github.com/segmentio/kafka-go"
	log "github.com/sirupsen/logrus"
)

func CreateKafkaTopic(topic string) {
	brokerURL := GetBrokerUri()

	conn, err := kafka.Dial("tcp", brokerURL)
	if err != nil {
		log.Fatalf("failed to connect to kafka: %v", err)
	}
	defer func() { _ = conn.Close() }()

	_ = conn.CreateTopics(kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	})

	// Wait until topic is visible (avoid race condition)
	for i := 0; i < 100; i++ {
		partitions, err := conn.ReadPartitions(topic)
		if err == nil && len(partitions) > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	log.Fatalf("topic %s not ready", topic)
}
