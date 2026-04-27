package entity

type UserReaction int

const (
	LIKE UserReaction = iota
	DISLIKE
	NO_REACTION
)

func (r UserReaction) IsValid() bool {
	switch r {
	case LIKE, DISLIKE, NO_REACTION:
		return true
	}
	return false
}
