package reaction

import (
	"database/sql"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// UpsertPost sets or toggles a reaction on a post.
// If the same reaction exists, it removes it (toggle off).
func (r *Repository) UpsertPost(userID, postID int64, interaction int) error {
	existing, err := r.getPost(userID, postID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if existing == interaction {
		_, err = r.db.Exec(`DELETE FROM Interactions_Posts WHERE user_id = ? AND post_id = ?`, userID, postID)
		return err
	}

	_, err = r.db.Exec(
		`INSERT INTO Interactions_Posts (user_id, post_id, interaction) VALUES (?, ?, ?)
		 ON CONFLICT(user_id, post_id) DO UPDATE SET interaction = excluded.interaction`,
		userID, postID, interaction,
	)
	return err
}

// UpsertComment sets or toggles a reaction on a comment.
func (r *Repository) UpsertComment(userID, commentID int64, interaction int) error {
	existing, err := r.getComment(userID, commentID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if existing == interaction {
		_, err = r.db.Exec(`DELETE FROM Interactions_Comments WHERE user_id = ? AND comment_id = ?`, userID, commentID)
		return err
	}

	_, err = r.db.Exec(
		`INSERT INTO Interactions_Comments (user_id, comment_id, interaction) VALUES (?, ?, ?)
		 ON CONFLICT(user_id, comment_id) DO UPDATE SET interaction = excluded.interaction`,
		userID, commentID, interaction,
	)
	return err
}

func (r *Repository) CountPost(postID int64) (likes, dislikes int) {
	r.db.QueryRow(`SELECT COUNT(*) FROM Interactions_Posts WHERE post_id=? AND interaction=1`, postID).Scan(&likes)
	r.db.QueryRow(`SELECT COUNT(*) FROM Interactions_Posts WHERE post_id=? AND interaction=-1`, postID).Scan(&dislikes)
	return
}

func (r *Repository) CountComment(commentID int64) (likes, dislikes int) {
	r.db.QueryRow(`SELECT COUNT(*) FROM Interactions_Comments WHERE comment_id=? AND interaction=1`, commentID).Scan(&likes)
	r.db.QueryRow(`SELECT COUNT(*) FROM Interactions_Comments WHERE comment_id=? AND interaction=-1`, commentID).Scan(&dislikes)
	return
}

func (r *Repository) GetUserPost(userID, postID int64) int {
	var v int
	r.db.QueryRow(`SELECT interaction FROM Interactions_Posts WHERE user_id=? AND post_id=?`, userID, postID).Scan(&v)
	return v
}

func (r *Repository) GetUserComment(userID, commentID int64) int {
	var v int
	r.db.QueryRow(`SELECT interaction FROM Interactions_Comments WHERE user_id=? AND comment_id=?`, userID, commentID).Scan(&v)
	return v
}

// UsersWhoReactedPost returns usernames of users who reacted with the given interaction on a post.
func (r *Repository) UsersWhoReactedPost(postID int64, interaction int) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT u.username FROM Interactions_Posts ip
		 JOIN Users u ON u.id = ip.user_id
		 WHERE ip.post_id = ? AND ip.interaction = ?
		 ORDER BY u.username LIMIT 50`,
		postID, interaction,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUsernames(rows)
}

// UsersWhoReactedComment returns usernames of users who reacted with the given interaction on a comment.
func (r *Repository) UsersWhoReactedComment(commentID int64, interaction int) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT u.username FROM Interactions_Comments ic
		 JOIN Users u ON u.id = ic.user_id
		 WHERE ic.comment_id = ? AND ic.interaction = ?
		 ORDER BY u.username LIMIT 50`,
		commentID, interaction,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanUsernames(rows)
}

func scanUsernames(rows *sql.Rows) ([]string, error) {
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

func (r *Repository) getPost(userID, postID int64) (int, error) {
	var v int
	err := r.db.QueryRow(
		`SELECT interaction FROM Interactions_Posts WHERE user_id = ? AND post_id = ?`,
		userID, postID,
	).Scan(&v)
	return v, err
}

func (r *Repository) getComment(userID, commentID int64) (int, error) {
	var v int
	err := r.db.QueryRow(
		`SELECT interaction FROM Interactions_Comments WHERE user_id = ? AND comment_id = ?`,
		userID, commentID,
	).Scan(&v)
	return v, err
}
