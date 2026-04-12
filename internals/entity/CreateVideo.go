package entity

type CreateVideo struct {
	AuthorID            string
	CreatedTimestamp    int
	Title               string
	Description         string
	VideoThumbnailRef   string
	VideoRef            string
	VideoVisibilityType VideoVisibilityType
}
