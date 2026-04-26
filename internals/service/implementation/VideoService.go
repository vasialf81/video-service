package implementation

import (
	"context"
	"errors"
	"strings"

	log "github.com/sirupsen/logrus"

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
	// -------------------------
	// validate input
	// -------------------------
	if err := s.validate(videoInfo); err != nil {
		log.Error("video validation failed: ", err)
		return false, err
	}

	// -------------------------
	// check video object existence
	// -------------------------
	videoExists, err := s.ObjectStorage.DoesVideoObjectExist(ctx, videoInfo.VideoRef)
	if err != nil {
		log.WithError(err).Error("failed to check video object")
		return false, customerrors.ErrInternal
	}
	if !videoExists {
		return false, errors.New("video was not found")
	}

	// -------------------------
	// check thumbnail object existence
	// -------------------------
	thumbExists, err := s.ObjectStorage.DoesVideoThumbnailExist(ctx, videoInfo.VideoThumbnailRef)
	if err != nil {
		log.WithError(err).Error("failed to check thumbnail object")
		return false, customerrors.ErrInternal
	}
	if !thumbExists {
		return false, errors.New("thumbnail was not found")
	}

	userEmail, err := s.UserRepository.GetUserEmail(ctx, videoInfo.AuthorID)
	if err != nil || userEmail == "" {
		log.WithError(err).WithField("userID", videoInfo.AuthorID).Error("failed to get user's email")
		return false, customerrors.ErrInternal
	}

	// -------------------------
	// push to processing queue
	// -------------------------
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

func (s *VideoService) AddComment(ctx context.Context, comment entity.AddComment) error {
	videoHash := comment.VideoHash
	videoInfo, err := s.VideoRepository.GetVideoInfo(ctx, videoHash)

	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).Error("couldn't get video info")
		return errors.New("video doesn't exist")
	}

	if videoInfo.ID == "" {
		return errors.New("video wasn't found")
	}

	err = s.VideoRepository.AddComment(ctx, comment)
	if err != nil {
		log.WithError(err).WithField("videoHash", videoHash).WithField("userID", comment.AuthorID).Error("couldn't add a comment to the video")
		return customerrors.ErrInternal
	}

	return nil
}

func (s *VideoService) validate(v entity.CreateVideo) error {
	if err := validateTitle(v.Title); err != nil {
		return err
	}

	if err := validateDescription(v.Description); err != nil {
		return err
	}

	if err := validateTimestamp(v.CreatedTimestamp); err != nil {
		return err
	}

	if err := validateVideoRef(v.VideoRef); err != nil {
		return err
	}

	if err := validateThumbnailRef(v.VideoThumbnailRef); err != nil {
		return err
	}

	return nil
}

func validateVideoRef(ref string) error {
	if strings.TrimSpace(ref) == "" {
		return errors.New("video reference is required")
	}

	return nil
}

func validateThumbnailRef(ref string) error {
	ref = strings.TrimSpace(ref)

	if ref == "" {
		return nil // optional field
	}

	if len(ref) > 200 {
		return errors.New("thumbnail reference too long")
	}

	return nil
}

func validateTimestamp(ts int) error {
	if ts <= 0 {
		return errors.New("created timestamp must be greater than zero")
	}
	return nil
}

// - 10–100 chars
func validateTitle(title string) error {
	if len(title) < 10 || len(title) > 100 {
		return errors.New("invalid title length")
	}

	return nil
}

// - 0–300 chars
func validateDescription(desc string) error {
	if len(desc) > 500 {
		return errors.New("invalid description length")
	}

	return nil
}
