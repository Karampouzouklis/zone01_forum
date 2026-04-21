package notification

import (
	"database/sql"
	"sync"
)

// Hub manages SSE clients per user.
type Hub struct {
	mu      sync.RWMutex
	clients map[int64][]chan *Notification
}

// NewHub creates an initialised Hub.
func NewHub() *Hub { return &Hub{clients: make(map[int64][]chan *Notification)} }

var GlobalHub = NewHub()

func (h *Hub) Subscribe(userID int64) chan *Notification {
	ch := make(chan *Notification, 8)
	h.mu.Lock()
	h.clients[userID] = append(h.clients[userID], ch)
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(userID int64, ch chan *Notification) {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.clients[userID]
	for i, c := range list {
		if c == ch {
			h.clients[userID] = append(list[:i], list[i+1:]...)
			break
		}
	}
}

func (h *Hub) Push(userID int64, n *Notification) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.clients[userID] {
		select {
		case ch <- n:
		default:
		}
	}
}

// Repository handles DB operations for notifications.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(userID, actorID int64, nType string, postID, commentID *int64) (*Notification, error) {
	res, err := r.db.Exec(
		`INSERT INTO Notifications (user_id, actor_id, type, post_id, comment_id) VALUES (?, ?, ?, ?, ?)`,
		userID, actorID, nType, postID, commentID,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	n := &Notification{ID: id, UserID: userID, ActorID: actorID, Type: nType, PostID: postID, CommentID: commentID}
	return n, nil
}

func (r *Repository) GetForUser(userID int64) ([]*Notification, error) {
	rows, err := r.db.Query(
		`SELECT n.id, n.user_id, n.actor_id, u.username, n.type,
		        n.post_id, COALESCE(p.title,''), n.comment_id, n.is_read, n.created_at
		 FROM Notifications n
		 JOIN Users u ON u.id = n.actor_id
		 LEFT JOIN Posts p ON p.id = n.post_id
		 WHERE n.user_id = ?
		 ORDER BY n.created_at DESC
		 LIMIT 50`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifs []*Notification
	for rows.Next() {
		n := &Notification{}
		if err = rows.Scan(&n.ID, &n.UserID, &n.ActorID, &n.Actor, &n.Type,
			&n.PostID, &n.PostTitle, &n.CommentID, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifs = append(notifs, n)
	}
	return notifs, rows.Err()
}

func (r *Repository) UnreadCount(userID int64) int {
	var count int
	r.db.QueryRow(`SELECT COUNT(*) FROM Notifications WHERE user_id = ? AND is_read = 0`, userID).Scan(&count)
	return count
}

func (r *Repository) MarkAllRead(userID int64) error {
	_, err := r.db.Exec(`UPDATE Notifications SET is_read = 1 WHERE user_id = ?`, userID)
	return err
}
