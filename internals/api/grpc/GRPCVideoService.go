package grpc

import (
	"context"

	pb "video-platform/video-service/internals/api/grpc/pb"
	customerrors "video-platform/video-service/internals/customErrors"
	"video-platform/video-service/internals/entity"
	"video-platform/video-service/internals/service/interfaces"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCVideoService struct {
	pb.UnimplementedVideoServiceServer
	VideoService interfaces.IVideoService
}

func (s *GRPCVideoService) UploadVideo(
	ctx context.Context,
	req *pb.UploadVideoRequest,
) (*pb.UploadVideoResponse, error) {
	video := entity.CreateVideo{
		AuthorID:            req.AuthorID,
		CreatedTimestamp:    int(req.Timestamp),
		Title:               req.Title,
		Description:         req.Description,
		VideoThumbnailRef:   req.VideoThumbnailRef,
		VideoRef:            req.VideoRef,
		VideoVisibilityType: entity.VideoVisibilityType(req.VideoVisibilityType),
	}

	success, err := s.VideoService.CreateVideo(ctx, video)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
	}

	return &pb.UploadVideoResponse{
		IsSuccess: success,
	}, err
}