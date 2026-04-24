package entity

// VideoSortOption represents the sorting options for videos
type VideoSortOption int

const (
	LATEST  VideoSortOption = iota // 0
	OLDEST                         // 1
	POPULAR                        // 2
)

// IsValid checks if the VideoSorting is a valid sorting option
func (vs VideoSortOption) IsValid() bool {
	return vs >= LATEST && vs <= POPULAR
}
