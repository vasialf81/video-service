package entity

type AddComment struct {
	AuthorID      string `json:"authorID"`
	VideoHash     string `json:"videoHash"`
	Text          string `json:"text"`
	Timestamp     int64  `json:"timestamp"`
	ParentComment string `json:"parentComment"`
}
