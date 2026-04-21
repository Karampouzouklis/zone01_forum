package reaction

const (
	Like    = 1
	Dislike = -1
)

type Reaction struct {
	UserID     int64
	TargetID   int64
	Interaction int
}
