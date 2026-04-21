package notification

import "time"

type Notification struct {
	ID        int64
	UserID    int64
	ActorID   int64
	Actor     string
	Type      string // like_post | dislike_post | comment | like_comment | dislike_comment
	PostID    *int64
	PostTitle string
	CommentID *int64
	IsRead    bool
	CreatedAt time.Time
}
