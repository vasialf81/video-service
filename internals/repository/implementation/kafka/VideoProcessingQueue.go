package kafka

import (
	"context"
	"encoding/json"

	"video-platform/video-service/internals/entity"

	kafka "github.com/segmentio/kafka-go"
)

const PROCESSING_VIDEO_TOPIC_NAME = "VideoProcessing"

type VideoProcessingQueue struct {
	Writer *kafka.Writer
}

func (r *VideoProcessingQueue) PushVideo(ctx context.Context, createVideo entity.CreateVideo) error {
	payload, err := json.Marshal(createVideo)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(createVideo.AuthorID),
		Value: payload,
	}

	return r.Writer.WriteMessages(ctx, msg)
}
