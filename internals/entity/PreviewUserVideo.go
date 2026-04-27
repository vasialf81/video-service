package entity

import "video-platform/video-service/internals/api/grpc/pb"

// PreviewUserVideo represents a preview of a user's video with relevant metadata
type PreviewUserVideo struct {
	Titles           map[int]string      `json:"titles,omitempty" bson:"titles,omitempty"` // Map of titles with key as language/type and value as title
	ThumbnailSrc     string              `json:"thumbnailSrc,omitempty" bson:"preview_image_ref,omitempty"`
	CreatedTimestamp int                 `json:"createdTimestamp,omitempty" bson:"timestamp,omitempty"`     // Using 'timestamp' for the timestamp field
	Views            int                 `json:"views,omitempty" bson:"views_count,omitempty"`              // Map to 'views_count' in MongoDB
	VisibilityType   VideoVisibilityType `json:"visibilityType,omitempty" bson:"visibility_type,omitempty"` // Map to 'visibility_type' in MongoDB
	VideoHash        string              `json:"videoHash,omitempty" bson:"hash,omitempty"`                 // Map to 'hash' in MongoDB
	AuthorID         string              `json:"authorID,omitempty" bson:"authorID,omitempty"`
	AuthorAvatar     string              `json:"AuthorAvatar"`
	AuthorName       string
	Duration         int
}

// ToGRPC converts a single PreviewUserVideo entity into a protobuf message
func (v *PreviewUserVideo) ToGRPC() *pb.PreviewUserVideo {
	// Map titles map[int]string to []*pb.VideoTitles
	var titles []*pb.VideoTitles
	for langCode, title := range v.Titles {
		titles = append(titles, &pb.VideoTitles{
			Title:    title,
			LangCode: int32(langCode),
		})
	}

	// Return the populated protobuf struct
	return &pb.PreviewUserVideo{
		Titles:           titles,
		ThumbnailSrc:     v.ThumbnailSrc,
		CreatedTimestamp: int64(v.CreatedTimestamp),
		Views:            int32(v.Views),
		VisibilityType:   int32(v.VisibilityType),
		VideoHash:        v.VideoHash,
		Duration:         int32(v.Duration),
		Author: &pb.VideoAuthor{
			Id:     v.AuthorID,
			Avatar: v.AuthorAvatar,
			Name:   v.AuthorName,
		},
	}
}
