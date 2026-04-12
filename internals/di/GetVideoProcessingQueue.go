package di

import (
	"context"
	"video-platform/video-service/internals/di/kafka"
	kafka_imp "video-platform/video-service/internals/repository/implementation/kafka"
	"video-platform/video-service/internals/repository/interfaces"
)

func GetVideoProcessingQueue(ctx context.Context, isDev bool) interfaces.IVideoProcessingQueue {
	writer := kafka.GetKafkaWriter(ctx, kafka_imp.PROCESSING_VIDEO_TOPIC_NAME, isDev)

	// create topic only in the dev mode
	if isDev {
		kafka.CreateKafkaTopic(kafka_imp.PROCESSING_VIDEO_TOPIC_NAME)
	}

	return &kafka_imp.VideoProcessingQueue{
		Writer: writer,
	}
}
