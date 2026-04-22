package comment

import "time"

type Comment struct {
	ID        int64
	PostID    int64
	UserID    int64
	Content   string
	CreatedAt time.Time
	// populated via JOIN
	Username     string
	Likes        int
	Dislikes     int
	UserReaction int
}
