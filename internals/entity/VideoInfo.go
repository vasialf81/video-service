package entity

// VideoInfo represents the structure of a video document in the database.
type VideoInfo struct {
	ID                      string
	AuthorID                string
	AuthorAvatar            string
	AuthorName              string
	AuthorSubscriptionCount int
	Timestamp               int
	LikeCount               int
	DislikeCount            int
	CommentCount            int
	AvailableQualities      map[string]string
	Description             string
	Titles                  map[int]string
	ViewsCount              int
	VisibilityType          VideoVisibilityType
	IsIndecent              bool
	PreviewImageRef         string
	Hash                    string
	Lang                    string
	Duration                int
	VideoEmbeddings         []float64
}
