package di

import (
	"context"
	"video-platform/video-service/internals/api/grpc"
)

func GetGRPCVideoService(ctx context.Context, isDev bool) *grpc.GRPCVideoService {
	videoService := GetVideoService(ctx, isDev)

	return &grpc.GRPCVideoService{
		VideoService: videoService,
	}
}
