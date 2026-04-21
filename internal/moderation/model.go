package moderation

import "time"

type Report struct {
	ID          int64
	ModeratorID int64
	ModUsername string
	PostID      *int64
	CommentID   *int64
	Reason      string
	Status      string
	AdminReply  string
	CreatedAt   time.Time
}

type ModeratorRequest struct {
	ID        int64
	UserID    int64
	Username  string
	Status    string
	CreatedAt time.Time
}
