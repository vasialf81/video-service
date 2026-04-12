package di

import "video-platform/video-service/internals/api/grpc"

func GetGRPCVideoService() *grpc.GRPCVideoService {
	return &grpc.GRPCVideoService{}
}
