package comment

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("comment not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *sql.DB { return r.db }

func (r *Repository) Create(c *Comment) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO Comments (post_id, user_id, content) VALUES (?, ?, ?)`,
		c.PostID, c.UserID, c.Content,
	)
	if err != nil {
		return 0, fmt.Errorf("insert comment: %w", err)
	}
	return res.LastInsertId()
}

func (r *Repository) GetByPostID(postID int64) ([]*Comment, error) {
	rows, err := r.db.Query(
		`SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, u.username,
		        COALESCE(SUM(CASE WHEN ic.interaction = 1  THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN ic.interaction = -1 THEN 1 ELSE 0 END), 0)
		 FROM Comments c
		 JOIN Users u ON u.id = c.user_id
		 LEFT JOIN Interactions_Comments ic ON ic.comment_id = c.id
		 WHERE c.post_id = ? AND c.status = 'visible'
		 GROUP BY c.id
		 ORDER BY c.created_at ASC`, postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*Comment
	for rows.Next() {
		c := &Comment{}
		if err = rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt, &c.Username, &c.Likes, &c.Dislikes); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

func (r *Repository) GetOwnerID(commentID int64) (int64, error) {
	var ownerID int64
	err := r.db.QueryRow(`SELECT user_id FROM Comments WHERE id = ?`, commentID).Scan(&ownerID)
	return ownerID, err
}

func (r *Repository) Edit(commentID int64, content string) error {
	_, err := r.db.Exec(
		`UPDATE Comments SET content = ?, edited_at = datetime('now') WHERE id = ?`,
		content, commentID,
	)
	return err
}

func (r *Repository) Delete(commentID int64) error {
	_, err := r.db.Exec(`UPDATE Comments SET status = 'deleted' WHERE id = ?`, commentID)
	return err
}

func (r *Repository) GetByUserID(userID int64) ([]*Comment, error) {
	rows, err := r.db.Query(
		`SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, u.username,
		        COALESCE(SUM(CASE WHEN ic.interaction = 1  THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN ic.interaction = -1 THEN 1 ELSE 0 END), 0)
		 FROM Comments c
		 JOIN Users u ON u.id = c.user_id
		 LEFT JOIN Interactions_Comments ic ON ic.comment_id = c.id
		 WHERE c.user_id = ? AND c.status = 'visible'
		 GROUP BY c.id
		 ORDER BY c.created_at DESC`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*Comment
	for rows.Next() {
		c := &Comment{}
		if err = rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt, &c.Username, &c.Likes, &c.Dislikes); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}
