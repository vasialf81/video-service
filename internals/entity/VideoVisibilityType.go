package entity

type VideoVisibilityType int

const (
	VideoPublic VideoVisibilityType = iota
	VideoPrivate
	VideoHiddenByAdmin
)

func IsValidVideoVisibility(v VideoVisibilityType) bool {
	switch v {
	case VideoPublic, VideoPrivate, VideoHiddenByAdmin:
		return true
	default:
		return false
	}
}
