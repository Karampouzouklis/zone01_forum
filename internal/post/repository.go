package post

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("post not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(p *Post, categoryIDs []int64) (int64, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO Posts (user_id, title, content, image_path) VALUES (?, ?, ?, ?)`,
		p.UserID, p.Title, p.Content, p.ImagePath,
	)
	if err != nil {
		return 0, fmt.Errorf("insert post: %w", err)
	}

	postID, _ := res.LastInsertId()

	for _, catID := range categoryIDs {
		if _, err = tx.Exec(
			`INSERT INTO Posts_Categories (post_id, category_id) VALUES (?, ?)`,
			postID, catID,
		); err != nil {
			return 0, fmt.Errorf("insert post_category: %w", err)
		}
	}

	return postID, tx.Commit()
}

func (r *Repository) GetByID(id int64) (*Post, error) {
	p := &Post{}
	err := r.db.QueryRow(
		`SELECT p.id, p.user_id, p.title, p.content, p.image_path, p.created_at, u.username,
		        COALESCE(SUM(CASE WHEN ip.interaction = 1  THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN ip.interaction = -1 THEN 1 ELSE 0 END), 0)
		 FROM Posts p
		 JOIN Users u ON u.id = p.user_id
		 LEFT JOIN Interactions_Posts ip ON ip.post_id = p.id
		 WHERE p.id = ? AND p.status = 'visible'
		 GROUP BY p.id`, id,
	).Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.ImagePath, &p.CreatedAt, &p.Username, &p.Likes, &p.Dislikes)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	p.Categories, err = r.getCategories(p.ID)
	return p, err
}

// GetAll returns posts with optional filters.
// categoryID = 0 → no filter
// userID = 0    → no filter
// onlyLiked     → posts liked by userID
func (r *Repository) GetAll(categoryID, userID int64, onlyLiked bool) ([]*Post, error) {
	posts, _, err := r.getAll(categoryID, userID, onlyLiked, 0, 0)
	return posts, err
}

// GetPage returns a paginated slice of posts plus the total count for the current filters.
func (r *Repository) GetPage(categoryID, userID int64, onlyLiked bool, limit, offset int) ([]*Post, int, error) {
	return r.getAll(categoryID, userID, onlyLiked, limit, offset)
}

func (r *Repository) getAll(categoryID, userID int64, onlyLiked bool, limit, offset int) ([]*Post, int, error) {
	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.image_path, p.created_at, u.username,
		       COALESCE(SUM(CASE WHEN ip.interaction = 1  THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN ip.interaction = -1 THEN 1 ELSE 0 END), 0)
		FROM Posts p
		JOIN Users u ON u.id = p.user_id
		LEFT JOIN Interactions_Posts ip ON ip.post_id = p.id`

	var conditions []string
	var args []any

	if onlyLiked && userID > 0 {
		query += ` JOIN Interactions_Posts lip ON lip.post_id = p.id AND lip.user_id = ? AND lip.interaction = 1`
		args = append(args, userID)
	} else if userID > 0 {
		conditions = append(conditions, "p.user_id = ?")
		args = append(args, userID)
	}

	if categoryID > 0 {
		query += ` JOIN Posts_Categories pc ON pc.post_id = p.id`
		conditions = append(conditions, "pc.category_id = ?")
		args = append(args, categoryID)
	}

	query += " WHERE p.status = 'visible'"
	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}
	countQuery := `SELECT COUNT(DISTINCT p.id) FROM Posts p JOIN Users u ON u.id = p.user_id`
	if onlyLiked && userID > 0 {
		countQuery += ` JOIN Interactions_Posts lip ON lip.post_id = p.id AND lip.user_id = ? AND lip.interaction = 1`
	} else if categoryID > 0 {
		// no-op here; shared below
	}
	if categoryID > 0 {
		countQuery += ` JOIN Posts_Categories pc ON pc.post_id = p.id`
	}
	countQuery += " WHERE p.status = 'visible'"
	if len(conditions) > 0 {
		countQuery += " AND " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query += " GROUP BY p.id ORDER BY p.created_at DESC"
	if limit > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		p := &Post{}
		if err = rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.ImagePath, &p.CreatedAt, &p.Username, &p.Likes, &p.Dislikes); err != nil {
			return nil, 0, err
		}
		p.Categories, _ = r.getCategories(p.ID)
		posts = append(posts, p)
	}
	return posts, total, rows.Err()
}

func (r *Repository) getCategories(postID int64) ([]string, error) {
	rows, err := r.db.Query(
		`SELECT c.name FROM Categories c
		 JOIN Posts_Categories pc ON pc.category_id = c.id
		 WHERE pc.post_id = ?`, postID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, err
		}
		cats = append(cats, name)
	}
	return cats, rows.Err()
}

func (r *Repository) GetOwnerID(postID int64) (int64, error) {
	var ownerID int64
	err := r.db.QueryRow(`SELECT user_id FROM Posts WHERE id = ?`, postID).Scan(&ownerID)
	return ownerID, err
}

func (r *Repository) Edit(postID int64, title, content string) error {
	_, err := r.db.Exec(
		`UPDATE Posts SET title = ?, content = ?, edited_at = datetime('now') WHERE id = ?`,
		title, content, postID,
	)
	return err
}

func (r *Repository) UpdateImage(postID int64, imagePath string) error {
	_, err := r.db.Exec(`UPDATE Posts SET image_path = ? WHERE id = ?`, imagePath, postID)
	return err
}

func (r *Repository) GetCategoryIDs(postID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT category_id FROM Posts_Categories WHERE post_id = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *Repository) UpdateCategories(postID int64, catIDs []int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`DELETE FROM Posts_Categories WHERE post_id = ?`, postID); err != nil {
		return err
	}
	for _, catID := range catIDs {
		if _, err = tx.Exec(`INSERT INTO Posts_Categories (post_id, category_id) VALUES (?, ?)`, postID, catID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) Delete(postID int64) error {
	_, err := r.db.Exec(`UPDATE Posts SET status = 'deleted' WHERE id = ?`, postID)
	return err
}
