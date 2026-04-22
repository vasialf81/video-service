package integration

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"video-platform/video-service/internals/di"
	di_kafka "video-platform/video-service/internals/di/kafka"
	"video-platform/video-service/internals/entity"
	kafka_imp "video-platform/video-service/internals/repository/implementation/kafka"

	"github.com/stretchr/testify/require"
)

func TestPushVideo_ShouldWriteMessageToKafka(t *testing.T) {
	ctx := context.Background()

	queue := di.GetVideoProcessingQueue(ctx, true)

	// create unique hash as kafka doesn't allow manually to delete records
	expectedVideo := entity.CreateVideo{
		AuthorID:            "author-123",
		CreatedTimestamp:    int(time.Now().Unix()),
		Title:               generateRandomString(200),
		Description:         generateRandomString(200),
		VideoThumbnailRef:   "thumb-ref",
		VideoRef:            generateRandomString(200),
		VideoVisibilityType: entity.VideoPublic,
	}

	// Act: push video into Kafka
	err := queue.PushVideo(ctx, "someemail@gmai.com", expectedVideo)
	require.NoError(t, err)

	// Assert: create reader to consume topic
	reader := di_kafka.GetKafkaReader(ctx, kafka_imp.PROCESSING_VIDEO_TOPIC_NAME, false)
	defer func() { _ = reader.Close() }()

	// Give Kafka a moment (important in integration tests)
	ctxTimeout, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	found := false

	for {
		msg, err := reader.ReadMessage(ctxTimeout)
		if err != nil {
			break
		}

		var got entity.CreateVideo
		if err := json.Unmarshal(msg.Value, &got); err == nil {
			if got == expectedVideo {
				found = true
				break
			}
		}
	}

	require.True(t, found, "expected video message not found in Kafka topic")
}
