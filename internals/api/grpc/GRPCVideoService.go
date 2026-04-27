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

func (s *GRPCVideoService) GetUserVideos(
	ctx context.Context,
	req *pb.GetUserVideosRequest,
) (*pb.GetUserVideosResponse, error) {
	// Extract parameters from the request
	userID := req.GetQueryUserID()
	authorUserID := req.GetAuthorUserID()
	searchPhrase := req.GetSearchPhrase()
	sortOption := int(req.GetSortOption())
	videoCount := int(req.GetCount())
	offset := int(req.GetOffset())

	// Call the service to get user videos, passing the parameters
	videos, err := s.VideoService.GetUserVideos(ctx, userID, authorUserID, searchPhrase, sortOption, videoCount, offset)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	// Map the service response to the protobuf response
	videoResponses := make([]*pb.PreviewUserVideo, len(videos))
	for i, video := range videos {
		// Create a slice of VideoTitles to map the titles from the map[int]string
		var titles []*pb.VideoTitles
		for langCode, title := range video.Titles {
			titles = append(titles, &pb.VideoTitles{
				Title:    title,           // Map the value from the map to the Title field
				LangCode: int32(langCode), // Map the key to LangCode
			})
		}

		// Populate the protobuf struct with the mapped values
		videoResponses[i] = &pb.PreviewUserVideo{
			Titles:           titles,
			ThumbnailSrc:     video.ThumbnailSrc,
			CreatedTimestamp: int64(video.CreatedTimestamp),
			Views:            int32(video.Views),
			VisibilityType:   int32(video.VisibilityType),
			VideoHash:        video.VideoHash,
			Duration:         int32(video.Duration),
			Author: &pb.VideoAuthor{
				Id:     video.AuthorID,
				Avatar: video.AuthorAvatar,
				Name:   video.AuthorName,
			},
		}
	}

	// Return the response
	return &pb.GetUserVideosResponse{
		Videos: videoResponses,
	}, nil
}

func (s *GRPCVideoService) DeleteVideo(
	ctx context.Context,
	req *pb.DeleteVideoRequest,
) (*pb.DeleteVideoResponse, error) {
	// Extract parameters from the gRPC request
	videoHash := req.GetVideoHash()
	queryUserID := req.GetQueryUserID()

	// Call the service to delete the video
	err := s.VideoService.DeleteVideo(ctx, videoHash, queryUserID)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	// Return the gRPC response
	return &pb.DeleteVideoResponse{
		IsSuccess: err == nil,
	}, nil
}

func (s *GRPCVideoService) UpdateVideoVisibility(
	ctx context.Context,
	req *pb.UpdateVideoVisibilityRequest,
) (*pb.UpdateVideoVisibilityResponse, error) {
	// Extract parameters from the gRPC request
	videoHash := req.GetVideoHash()
	queryUserID := req.GetQueryUserID()
	desiredVisibility := req.GetDesiredVisibility()

	// Call the service to delete the video
	err := s.VideoService.UpdateVideoVisibility(ctx, videoHash, queryUserID, int(desiredVisibility))
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	// Return the gRPC response
	return &pb.UpdateVideoVisibilityResponse{
		IsSuccess: err == nil,
	}, nil
}

func (s *GRPCVideoService) AddComment(ctx context.Context, req *pb.AddCommentRequest) (*pb.AddCommentResponse, error) {
	// Convert gRPC request to entity
	comment := entity.AddComment{
		AuthorID:      req.GetAuthorID(),
		VideoHash:     req.GetVideoHash(),
		Text:          req.GetText(),
		Timestamp:     req.GetTimestamp(),
		ParentComment: req.GetParentComment(),
	}

	// Save to repository
	commendID, err := s.VideoService.AddComment(ctx, comment)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	// Return empty response
	return &pb.AddCommentResponse{
		IsSuccess: err != nil,
		CommentID: commendID,
	}, err
}

func (s *GRPCVideoService) GetVideo(ctx context.Context, req *pb.VideoInfoRequest) (*pb.VideoInfoResponse, error) {
	video, err := s.VideoService.GetVideo(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return video, err
}

func (s *GRPCVideoService) GetVideoRecommendations(ctx context.Context, req *pb.VideoRecommendationRequest) (*pb.VideoRecommendationResponse, error) {
	recommendationVideos, err := s.VideoService.GetVideoRecommendations(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return recommendationVideos, err
}

func (s *GRPCVideoService) GetVideoComments(ctx context.Context, req *pb.VideoCommentRequest) (*pb.VideoCommentResponse, error) {
	videoComments, err := s.VideoService.GetVideoComments(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return videoComments, err
}

func (s *GRPCVideoService) AddVideoReaction(ctx context.Context, req *pb.AddVideoReactionRequest) (*pb.AddVideoReactionResponse, error) {
	res, err := s.VideoService.AddVideoReaction(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) RemoveVideoReaction(ctx context.Context, req *pb.RemoveVideoReactionRequest) (*pb.RemoveVideoReactionResponse, error) {
	res, err := s.VideoService.RemoveVideoReaction(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) SubscribeToUser(ctx context.Context, req *pb.UserSubscribeRequest) (*pb.UserSubscribeResponse, error) {
	res, err := s.VideoService.SubscribeToUser(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) GetUserSubscriptionVideos(ctx context.Context, req *pb.UserSubscriptionVideosRequest) (*pb.UserSubscriptionVideosResponse, error) {
	res, err := s.VideoService.GetUserSubscriptionVideos(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) GetUserLikedVideos(ctx context.Context, req *pb.UserLikedVideosRequest) (*pb.UserLikedVideosResponse, error) {
	res, err := s.VideoService.GetUserLikedVideos(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) GetUserHistory(ctx context.Context, req *pb.UserHistoryVideosRequest) (*pb.UserHistoryVideosResponse, error) {
	res, err := s.VideoService.GetUserHistory(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) AddCommentReaction(ctx context.Context, req *pb.AddCommentReactionRequest) (*pb.AddCommentReactionResponse, error) {
	res, err := s.VideoService.AddCommentReaction(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) RemoveCommentReaction(ctx context.Context, req *pb.RemoveCommentReactionRequest) (*pb.RemoveCommentReactionResponse, error) {
	res, err := s.VideoService.RemoveCommentReaction(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}

func (s *GRPCVideoService) VideoSearch(ctx context.Context, req *pb.VideoSearchRequest) (*pb.VideoSearchResponse, error) {
	res, err := s.VideoService.VideoSearch(ctx, req)
	if err != nil {
		if err == customerrors.ErrInternal {
			err = status.Error(codes.Internal, "Internal server error")
		} else {
			err = status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, err
	}

	return res, nil
}
