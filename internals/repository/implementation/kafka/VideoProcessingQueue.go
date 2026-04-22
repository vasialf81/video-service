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

// internal struct to extend CreateVideo with email
type VideoWithEmail struct {
	entity.CreateVideo
	AuthorEmail string `json:"email"`
}

func (r *VideoProcessingQueue) PushVideo(ctx context.Context, userEmail string, createVideo entity.CreateVideo) error {
	// Merge CreateVideo + email into internal struct
	payloadStruct := VideoWithEmail{
		CreateVideo: createVideo,
		AuthorEmail: userEmail,
	}

	// Marshal to JSON
	payload, err := json.Marshal(payloadStruct)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(createVideo.AuthorID),
		Value: payload,
	}

	return r.Writer.WriteMessages(ctx, msg)
}
