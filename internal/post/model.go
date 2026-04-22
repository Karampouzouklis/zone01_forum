package post

import "time"

type Post struct {
	ID        int64
	UserID    int64
	Title     string
	Content   string
	ImagePath string
	CreatedAt time.Time
	// populated via JOIN
	Username     string
	Categories   []string
	Likes        int
	Dislikes     int
	UserReaction int
}
