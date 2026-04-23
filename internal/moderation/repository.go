package moderation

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

// ── Moderator Requests ────────────────────────────────────────

func (r *Repository) CreateRequest(userID int64) error {
	_, err := r.db.Exec(
		`INSERT INTO Moderator_Requests (user_id, status)
		 VALUES (?, 'pending')
		 ON CONFLICT(user_id) DO UPDATE SET status = 'pending', created_at = datetime('now')
		 WHERE status = 'rejected'`,
		userID,
	)
	return err
}

func (r *Repository) GetPendingRequests() ([]*ModeratorRequest, error) {
	rows, err := r.db.Query(
		`SELECT mr.id, mr.user_id, u.username, mr.status, mr.created_at
		 FROM Moderator_Requests mr
		 JOIN Users u ON u.id = mr.user_id
		 WHERE mr.status = 'pending'
		 ORDER BY mr.created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reqs []*ModeratorRequest
	for rows.Next() {
		req := &ModeratorRequest{}
		if err = rows.Scan(&req.ID, &req.UserID, &req.Username, &req.Status, &req.CreatedAt); err != nil {
			return nil, err
		}
		reqs = append(reqs, req)
	}
	return reqs, rows.Err()
}

func (r *Repository) HasPendingRequest(userID int64) bool {
	var count int
	r.db.QueryRow(
		`SELECT COUNT(*) FROM Moderator_Requests WHERE user_id = ? AND status IN ('pending', 'approved')`, userID,
	).Scan(&count)
	return count > 0
}

func (r *Repository) ResolveRequest(requestID int64, approve bool) error {
	status := "rejected"
	if approve {
		status = "approved"
	}
	_, err := r.db.Exec(
		`UPDATE Moderator_Requests SET status = ? WHERE id = ?`, status, requestID,
	)
	return err
}

// ResetRequestForUser marks any approved/pending request as rejected so the user can re-request after demotion.
func (r *Repository) ResetRequestForUser(userID int64) {
	r.db.Exec(`UPDATE Moderator_Requests SET status = 'rejected' WHERE user_id = ?`, userID)
}

// ── Reports ───────────────────────────────────────────────────

func (r *Repository) CreateReport(modID int64, postID, commentID *int64, reason string) error {
	_, err := r.db.Exec(
		`INSERT INTO Reports (moderator_id, post_id, comment_id, reason) VALUES (?, ?, ?, ?)`,
		modID, postID, commentID, reason,
	)
	return err
}

func (r *Repository) GetAllReports() ([]*Report, error) {
	rows, err := r.db.Query(
		`SELECT r.id, r.moderator_id, u.username, r.post_id, r.comment_id, r.reason, r.status, r.admin_reply, r.created_at
		 FROM Reports r
		 JOIN Users u ON u.id = r.moderator_id
		 ORDER BY r.created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []*Report
	for rows.Next() {
		rep := &Report{}
		if err = rows.Scan(&rep.ID, &rep.ModeratorID, &rep.ModUsername, &rep.PostID, &rep.CommentID, &rep.Reason, &rep.Status, &rep.AdminReply, &rep.CreatedAt); err != nil {
			return nil, err
		}
		reports = append(reports, rep)
	}
	return reports, rows.Err()
}

func (r *Repository) ReplyReport(reportID int64, reply string) (int64, error) {
	res, err := r.db.Exec(
		`UPDATE Reports SET admin_reply = ?, status = 'resolved' WHERE id = ?`, reply, reportID,
	)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 0, errors.New("report not found")
	}
	var modID int64
	r.db.QueryRow(`SELECT moderator_id FROM Reports WHERE id = ?`, reportID).Scan(&modID)
	return modID, nil
}

// ── User role management ──────────────────────────────────────

func (r *Repository) SetRole(userID int64, role string) error {
	_, err := r.db.Exec(`UPDATE Users SET role = ? WHERE id = ?`, role, userID)
	return err
}

func (r *Repository) DeleteUser(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM Users WHERE id = ? AND role != 'admin'`, userID)
	return err
}

func (r *Repository) GetAllUsers() ([]struct {
	ID       int64
	Username string
	Email    string
	Role     string
}, error) {
	rows, err := r.db.Query(`SELECT id, username, email, role FROM Users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []struct {
		ID       int64
		Username string
		Email    string
		Role     string
	}
	for rows.Next() {
		var u struct {
			ID       int64
			Username string
			Email    string
			Role     string
		}
		if err = rows.Scan(&u.ID, &u.Username, &u.Email, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// ── Post / Comment deletion ───────────────────────────────────

func (r *Repository) DeletePost(postID int64) error {
	_, err := r.db.Exec(`UPDATE Posts SET status = 'deleted' WHERE id = ?`, postID)
	return err
}

func (r *Repository) DeleteComment(commentID int64) error {
	_, err := r.db.Exec(`UPDATE Comments SET status = 'deleted' WHERE id = ?`, commentID)
	return err
}

// GetAdminID returns the ID of any admin user.
func (r *Repository) GetAdminID() int64 {
	var id int64
	r.db.QueryRow(`SELECT id FROM Users WHERE role = 'admin' LIMIT 1`).Scan(&id)
	return id
}

// ── Category management ───────────────────────────────────────

func (r *Repository) CreateCategory(name string) error {
	_, err := r.db.Exec(`INSERT INTO Categories (name) VALUES (?)`, name)
	return err
}

func (r *Repository) DeleteCategory(categoryID int64) error {
	_, err := r.db.Exec(`DELETE FROM Categories WHERE id = ?`, categoryID)
	return err
}
