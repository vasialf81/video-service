package grpc

import (
	"context"
	"fmt"

	pb "video-platform/video-service/internals/api/grpc/pb"
)

type GRPCVideoService struct {
	pb.UnimplementedVideoServiceServer
}

// UploadVideo is a simple Hello World-style implementation
func (s *GRPCVideoService) UploadVideo(ctx context.Context, req *pb.UploadVideoRequest) (*pb.UploadVideoResponse, error) {
	fmt.Printf("Received video upload request: AuthorID=%s, Title=%s\n", req.GetAuthorID(), req.GetTitle())
	// Just respond with success
	return &pb.UploadVideoResponse{
		IsSuccess: true,
	}, nil
}
