package entity

type UserReaction int

const (
	LIKE UserReaction = iota
	DISLIKE
	NO_REACTION
)
