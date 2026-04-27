package interfaces

import (
	"context"
	"video-platform/video-service/internals/api/grpc/pb"
	"video-platform/video-service/internals/entity"
)

type IVideoService interface {
	CreateVideo(ctx context.Context, videoInfo entity.CreateVideo) (bool, error)
	GetUserVideos(
		ctx context.Context,
		userID, authorUserID, searchPhrase string,
		sortOption, videoCount, offset int,
	) ([]entity.PreviewUserVideo, error)

	DeleteVideo(ctx context.Context, videoHash string, userID string) error
	UpdateVideoVisibility(ctx context.Context, videoHash string, userID string, desiredVisbility int) error
	AddComment(ctx context.Context, comment entity.AddComment) (string, error)
	GetVideo(ctx context.Context, getVideoReq *pb.VideoInfoRequest) (*pb.VideoInfoResponse, error)
	GetVideoComments(ctx context.Context, req *pb.VideoCommentRequest) (*pb.VideoCommentResponse, error)
	GetVideoRecommendations(ctx context.Context, req *pb.VideoRecommendationRequest) (*pb.VideoRecommendationResponse, error)
	AddVideoReaction(ctx context.Context, req *pb.AddVideoReactionRequest) (*pb.AddVideoReactionResponse, error)
	RemoveVideoReaction(ctx context.Context, req *pb.RemoveVideoReactionRequest) (*pb.RemoveVideoReactionResponse, error)
	SubscribeToUser(ctx context.Context, req *pb.UserSubscribeRequest) (*pb.UserSubscribeResponse, error)
	GetUserSubscriptionVideos(ctx context.Context, req *pb.UserSubscriptionVideosRequest) (*pb.UserSubscriptionVideosResponse, error)
	GetUserLikedVideos(ctx context.Context, req *pb.UserLikedVideosRequest) (*pb.UserLikedVideosResponse, error)
	GetUserHistory(ctx context.Context, req *pb.UserHistoryVideosRequest) (*pb.UserHistoryVideosResponse, error)
	AddCommentReaction(ctx context.Context, req *pb.AddCommentReactionRequest) (*pb.AddCommentReactionResponse, error)
	RemoveCommentReaction(ctx context.Context, req *pb.RemoveCommentReactionRequest) (*pb.RemoveCommentReactionResponse, error)
	VideoSearch(ctx context.Context, req *pb.VideoSearchRequest) (*pb.VideoSearchResponse, error)
}
