package kafka

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
)

func GetBrokerUri() string {
	kafkaHost := os.Getenv("KAFKA_HOST")
	kafkaPort := os.Getenv("KAFKA_PORT")

	if kafkaHost == "" || kafkaPort == "" {
		log.Fatal("KAFKA_HOST and KAFKA_PORT must be set")
	}

	brokerURL := fmt.Sprintf("%s:%s", kafkaHost, kafkaPort)
	return brokerURL
}
