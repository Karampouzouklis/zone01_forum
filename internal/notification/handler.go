package notification

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"forum/internal/auth"
	"forum/internal/templates"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// List renders the notifications page and marks all as read.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	notifs, _ := h.repo.GetForUser(u.ID)
	_ = h.repo.MarkAllRead(u.ID)
	templates.Render(w, http.StatusOK, "notifications.html", map[string]any{
		"User":          u,
		"Notifications": notifs,
	})
}

// Stream is an SSE endpoint — pushes new notifications in real-time.
func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	if u == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Disable write deadline so the SSE connection stays open indefinitely.
	http.NewResponseController(w).SetWriteDeadline(time.Time{})

	// Send current unread count immediately.
	count := h.repo.UnreadCount(u.ID)
	fmt.Fprintf(w, "data: %d\n\n", count)
	flusher.Flush()

	ch := GlobalHub.Subscribe(u.ID)
	defer GlobalHub.Unsubscribe(u.ID, ch)

	for {
		select {
		case n := <-ch:
			data, _ := json.Marshal(map[string]any{
				"type":      n.Type,
				"actor":     n.Actor,
				"postTitle": n.PostTitle,
			})
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// Count returns the number of unread notifications for the current user.
// Useful as a polling fallback if the SSE connection was missed.
func (h *Handler) Count(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	if u == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	count := h.repo.UnreadCount(u.ID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]int{"unread": count})
}
