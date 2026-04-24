package implementation

import (
	"context"
	"errors"
	"strings"
	"unicode"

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

	videos, err := s.VideoRepository.GetUserVideos(ctx, authorUserID, searchPhrase, sortOptionEnum, videoCount, offset, userID == authorUserID)
	if err != nil {
		log.WithError(err).WithField("authorID", authorUserID).Error("Couldn't get the user videos")
		return make([]entity.PreviewUserVideo, 0), customerrors.ErrInternal
	}

	return videos, err
}

// ======================================================
// VALIDATION LAYER
// ======================================================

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

// -------------------------
// TITLE RULES
// -------------------------
// - 10–100 chars
// - ASCII only
// - no ! # $
func validateTitle(title string) error {
	if len(title) < 10 || len(title) > 100 {
		return errors.New("invalid title length")
	}

	for _, r := range title {
		if r > unicode.MaxASCII {
			return errors.New("title must be ASCII")
		}
		if strings.ContainsRune("!#$", r) {
			return errors.New("invalid character in title")
		}
	}

	return nil
}

// -------------------------
// DESCRIPTION RULES
// -------------------------
// - 0–300 chars
// - ASCII only
// - no ! # $
func validateDescription(desc string) error {
	if len(desc) > 300 {
		return errors.New("invalid description length")
	}

	return nil
}
