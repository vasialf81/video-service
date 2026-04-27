package implementation

import (
	"context"
	"errors"
	"strconv"
	"time"

	log "github.com/sirupsen/logrus"

	"video-platform/video-service/internals/api/grpc/pb"
	customerrors "video-platform/video-service/internals/customErrors"
	"video-platform/video-service/internals/entity"
	"video-platform/video-service/internals/repository/interfaces"
)

type VideoService struct {
	ObjectStorage        interfaces.IObjectStorage
	VideoProcessingQueue interfaces.IVideoProcessingQueue
	UserRepository       interfaces.IUserRepository
	VideoRepository      interfaces.IVideoRepository
	VectorStorage        interfaces.IVectorStorage
}

func (s *VideoService) CreateVideo(ctx context.Context, videoInfo entity.CreateVideo) (bool, error) {
	// validate input
	if err := videoInfo.ValidateCreateVideoRequest(); err != nil {
		log.Error("video validation failed: ", err)
		return false, err
	}

	// check video object existence
	videoExists, err := s.ObjectStorage.DoesVideoObjectExist(ctx, videoInfo.VideoRef)
	if err != nil {
		log.WithError(err).Error("failed to check video object")
		return false, customerrors.ErrInternal
	}
	if !videoExists {
		return false, errors.New("video was not found")
	}

	// check thumbnail object existence
	if videoInfo.VideoThumbnailRef != "" {
		thumbExists, err := s.ObjectStorage.DoesVideoThumbnailExist(ctx, videoInfo.VideoThumbnailRef)
		if err != nil {
			log.WithError(err).Error("failed to check thumbnail object")
			return false, customerrors.ErrInternal
		}
		if !thumbExists {
			return false, errors.New("thumbnail was not found")
		}
	}

	userEmail, err := s.UserRepository.GetUserEmail(ctx, videoInfo.AuthorID)
	if err != nil || userEmail == "" {
		log.WithError(err).WithField("userID", videoInfo.AuthorID).Error("failed to get user's email")
		return false, customerrors.ErrInternal
	}

	err = s.VideoProcessingQueue.PushVideo(ctx, userEmail, videoInfo)
	if err != nil {
		log.WithError(err).Error("failed to push video to queue")
		return false, customerrors.ErrInternal
	}

	return true, nil
}

func (s *VideoService) GetUserVideos(
	ctx context.Context,
	userID, authorUserID, searchPhrase string,
	sortOption, videoCount, offset int,
) ([]entity.PreviewUserVideo, error) {
	sortOptionEnum := entity.VideoSortOption(sortOption)

	// invalid sort option is given
	if !sortOptionEnum.IsValid() {
		return make([]entity.PreviewUserVideo, 0), errors.New("invalid sort option is given")
	}

	// set max as 10 video counts
	if videoCount > 10 {
		videoCount = 10
	}

	if offset < 0 {
		offset = 0
	}

	userType, err := s.UserRepository.GetUserType(ctx, userID)

	if err != nil {
		log.WithError(err).WithField("userID", userID).Error("couldn't get user type")
		return make([]entity.PreviewUserVideo, 0), customerrors.ErrInternal
	}

	isToShowPrivateVideo := userType.IsAdmin() || userID == authorUserID
	videos, err := s.VideoRepository.GetUserVideos(ctx, authorUserID, searchPhrase, sortOptionEnum, videoCount, offset, isToShowPrivateVideo)
	if err != nil {
		log.WithError(err).WithField("authorID", authorUserID).Error("Couldn't get the user videos")
		return make([]entity.PreviewUserVideo, 0), customerrors.ErrInternal
	}

	return videos, err
}

func (s *VideoService) DeleteVideo(ctx context.Context, videoHash string, userID string) error {
	userType, err := s.UserRepository.GetUserType(ctx, userID)

	if err != nil {
		log.WithError(err).WithField("userID", userID).Error("couldn't get user type")
		return customerrors.ErrInternal
	}

	if userType == entity.GuestUser {
		return errors.New("no permission to delete the video")
	}

	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)

	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return errors.New("video doesn't exist")
	}

	if videoInfo.AuthorID == "" || videoInfo.AuthorID != userID {
		return errors.New("no permission to delete the video")
	}

	// delete video thumbnail from object storage
	err = s.ObjectStorage.DeleteVideoThumbnailObject(ctx, videoInfo.PreviewImageRef)
	if err != nil {
		log.WithError(err).WithField("thumbnailRef", videoInfo.PreviewImageRef).WithField("videoHash", videoHash).Error("couldn't remove the thumbnail from object storage")
		return customerrors.ErrInternal
	}

	// delete the videos from object storage
	for _, videoObjectRef := range videoInfo.AvailableQualities {
		err = s.ObjectStorage.DeleteVideoObject(ctx, videoObjectRef)
		if err != nil {
			log.WithError(err).WithField("videoRef", videoObjectRef).WithField("videoHash", videoHash).Error("couldn't remove the video from object storage")
			return customerrors.ErrInternal
		}
	}

	// delete video from vector database
	err = s.VectorStorage.DeleteVideo(ctx, videoInfo.ID)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("Couldn't delete the video from the vector database")
		return customerrors.ErrInternal
	}

	// delete video from the database
	err = s.VideoRepository.DeleteVideo(ctx, videoHash)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("Couldn't delete the video")
		return customerrors.ErrInternal
	}

	// decrease the user's count of the videos as well
	err = s.UserRepository.DecreaseUserVideoCount(ctx, userID)
	if err != nil {
		log.WithError(err).WithField("userID", userID).Error("Couldn't decrease the user's video count")
		return customerrors.ErrInternal
	}

	return nil
}

func (s *VideoService) UpdateVideoVisibility(ctx context.Context, videoHash string, requestUserID string, desiredVisibility int) error {
	userType, err := s.UserRepository.GetUserType(ctx, requestUserID)

	if err != nil {
		log.WithError(err).WithField("userID", requestUserID).Error("couldn't get user type")
		return customerrors.ErrInternal
	}

	desiredVisibilityType := entity.VideoVisibilityType(desiredVisibility)
	if !entity.IsValidVideoVisibility(desiredVisibilityType) || desiredVisibilityType == entity.VideoHiddenByAdmin {
		return errors.New("invalid desired visibility state")
	}

	if userType == entity.GuestUser {
		return errors.New("no permission to delete the video")
	}

	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)

	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return errors.New("video doesn't exist")
	}

	isAdmin := userType.IsAdmin()
	isAllowedToChange := (videoInfo.AuthorID == requestUserID && videoInfo.AuthorID != "") || isAdmin

	if !isAllowedToChange {
		return errors.New("no permission to change the visibility of the video")
	}

	if videoInfo.IsIndecent {
		return errors.New("cannot change the visibility of indecent video")
	}

	// non-admin wants to change the visbiility type
	if videoInfo.VisibilityType == entity.VideoHiddenByAdmin && !isAdmin {
		return errors.New("no permission to change the visibility of the video")
	}

	if isAdmin && desiredVisibilityType == entity.VideoPrivate {
		desiredVisibilityType = entity.VideoHiddenByAdmin
	}

	err = s.VideoRepository.SetVideoVisibility(ctx, videoHash, desiredVisibilityType)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't set video visibility")
		return customerrors.ErrInternal
	}

	return nil
}

func (s *VideoService) AddComment(ctx context.Context, comment entity.AddComment) (string, error) {
	if len(comment.Text) > 300 {
		return "", errors.New("comment text is too big")
	}

	videoHash := comment.VideoHash
	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)

	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return "", errors.New("video doesn't exist")
	}

	if videoInfo.ID == "" {
		return "", errors.New("video wasn't found")
	}

	commentID, err := s.VideoRepository.AddComment(ctx, comment)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).WithField("userID", comment.AuthorID).Error("couldn't add a comment to the video")
		return "", customerrors.ErrInternal
	}

	_ = s.VideoRepository.IncreaseVideoCommentsCount(ctx, videoHash)

	return commentID, nil
}

func (s *VideoService) GetVideo(ctx context.Context, videoReq *pb.VideoInfoRequest) (*pb.VideoInfoResponse, error) {
	videoHash := videoReq.GetVideoHash()
	userID := videoReq.GetUserID()
	userType := entity.UserType(videoReq.UserType)

	if !userType.IsValid() || videoHash == "" {
		return &pb.VideoInfoResponse{}, errors.New("invalid parameters is given")
	}

	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)
	if err != nil || videoInfo.AuthorID == "" {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return &pb.VideoInfoResponse{}, errors.New("video doesn't exist")
	}

	// the video is indecent or not public, and it's not the admin or author
	if (videoInfo.IsIndecent || videoInfo.VisibilityType != entity.VideoPublic) && userID != videoInfo.AuthorID && !userType.IsAdmin() {
		return &pb.VideoInfoResponse{}, errors.New("video doesn't exist")
	}

	userReaction := entity.NO_REACTION
	if userType != entity.GuestUser {
		// user is allowed to see the video
		userReaction, err = s.VideoRepository.GetUsersVideoReaction(ctx, videoHash, userID)
		if err != nil {
			log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get user reaction on video")
			return &pb.VideoInfoResponse{}, customerrors.ErrInternal
		}

		// add video to user history
		err = s.VideoRepository.AddVideoToUserHistory(ctx, videoHash, userID, int(time.Now().Unix()))
		if err != nil {
			log.WithError(err).WithField("videoHash", videoHash).Error("couldn't add video into user watch history")
			return &pb.VideoInfoResponse{}, customerrors.ErrInternal
		}
	}

	err = s.VideoRepository.IncreaseVideoViewCount(ctx, videoHash)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't increase video's view count")
		return &pb.VideoInfoResponse{}, customerrors.ErrInternal
	}

	qualities := make(map[int32]string)
	for _, v := range videoInfo.AvailableQualities {
		valInt, _ := strconv.Atoi(v)
		qualities[int32(valInt)] = v
	}

	// Convert Titles from map[int]string to map[int32]string
	titles := make(map[int32]string)
	for k, v := range videoInfo.Titles {
		titles[int32(k)] = v
	}

	return &pb.VideoInfoResponse{
		Timestamp:       int64(videoInfo.Timestamp),
		LikeCount:       int32(videoInfo.LikeCount),
		DislikeCount:    int32(videoInfo.DislikeCount),
		CommentCount:    int32(videoInfo.CommentCount),
		Qualities:       qualities,
		Description:     videoInfo.Description,
		Titles:          titles,
		ViewsCount:      int64(videoInfo.ViewsCount),
		PreviewImageRef: videoInfo.PreviewImageRef,
		Hash:            videoInfo.Hash,
		Duration:        int32(videoInfo.Duration),
		UserReaction:    int32(userReaction),
		Author: &pb.VideoAuthor{
			Id:                videoInfo.AuthorID,
			Avatar:            videoInfo.AuthorAvatar,
			Name:              videoInfo.AuthorName,
			SubscriptionCount: int32(videoInfo.AuthorSubscriptionCount),
		},
	}, nil
}
func (s *VideoService) GetVideoComments(ctx context.Context, req *pb.VideoCommentRequest) (*pb.VideoCommentResponse, error) {
	count := int(req.Count)
	offset := int(req.Offset)
	userID := req.UserID
	videoHash := req.VideoHash
	userType := entity.UserType(req.UserType)

	if !userType.IsValid() || videoHash == "" {
		return &pb.VideoCommentResponse{}, errors.New("invalid parameters is given")
	}

	if count > 20 {
		count = 20
	}

	if offset < 0 {
		offset = 0
	}

	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)
	if err != nil || videoInfo.AuthorID == "" {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return &pb.VideoCommentResponse{}, errors.New("video doesn't exist")
	}

	// the video is indecent or not public, and it's not the admin or author
	if (videoInfo.IsIndecent || videoInfo.VisibilityType != entity.VideoPublic) && userID != videoInfo.AuthorID && !userType.IsAdmin() {
		return &pb.VideoCommentResponse{}, errors.New("video doesn't exist")
	}

	comments, err := s.VideoRepository.GetVideoComments(ctx, videoHash, offset, count)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video comments")
		return &pb.VideoCommentResponse{}, customerrors.ErrInternal
	}

	return &pb.VideoCommentResponse{
		Comments: comments,
	}, nil
}

func (s *VideoService) GetVideoRecommendations(ctx context.Context, req *pb.VideoRecommendationRequest) (*pb.VideoRecommendationResponse, error) {
	panic("")
}

func (s *VideoService) AddVideoReaction(ctx context.Context, req *pb.AddVideoReactionRequest) (*pb.AddVideoReactionResponse, error) {
	panic("")
}

func (s *VideoService) RemoveVideoReaction(ctx context.Context, req *pb.RemoveVideoReactionRequest) (*pb.RemoveVideoReactionResponse, error) {
	panic("")
}

func (s *VideoService) SubscribeToUser(ctx context.Context, req *pb.UserSubscribeRequest) (*pb.UserSubscribeResponse, error) {
	panic("")
}

func (s *VideoService) GetUserSubscriptionVideos(ctx context.Context, req *pb.UserSubscriptionVideosRequest) (*pb.UserSubscriptionVideosResponse, error) {
	panic("")
}

func (s *VideoService) GetUserLikedVideos(ctx context.Context, req *pb.UserLikedVideosRequest) (*pb.UserLikedVideosResponse, error) {
	panic("")
}

func (s *VideoService) GetUserHistory(ctx context.Context, req *pb.UserHistoryVideosRequest) (*pb.UserHistoryVideosResponse, error) {
	panic("")
}

func (s *VideoService) AddCommentReaction(ctx context.Context, req *pb.AddCommentReactionRequest) (*pb.AddCommentReactionResponse, error) {
	panic("")
}

func (s *VideoService) RemoveCommentReaction(ctx context.Context, req *pb.RemoveCommentReactionRequest) (*pb.RemoveCommentReactionResponse, error) {
	panic("")
}

func (s *VideoService) VideoSearch(ctx context.Context, req *pb.VideoSearchRequest) (*pb.VideoSearchResponse, error) {
	panic("")
}
