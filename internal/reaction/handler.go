package reaction

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"forum/internal/auth"
	"forum/internal/notification"
)

type Handler struct {
	repo    *Repository
	postDB  *sql.DB
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo, postDB: repo.db}
}

// ReactPost handles POST /react/post
func (h *Handler) ReactPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := auth.GetUserFromContext(r)
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	postID, value, err := parseReactionForm(r)
	if err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	prevReaction := h.repo.GetUserPost(u.ID, postID)
	if err = h.repo.UpsertPost(u.ID, postID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}
	newReaction := h.repo.GetUserPost(u.ID, postID)

	// Notify post owner (not self-reactions, only when adding not removing)
	if newReaction != 0 && newReaction != prevReaction {
		var ownerID int64
		var title string
		h.postDB.QueryRow(`SELECT user_id, title FROM Posts WHERE id = ?`, postID).Scan(&ownerID, &title)
		if ownerID != u.ID {
			nType := "like_post"
			if value == Dislike {
				nType = "dislike_post"
			}
			notifRepo := notification.NewRepository(h.postDB)
			n, _ := notifRepo.Create(ownerID, u.ID, nType, &postID, nil)
			if n != nil {
				n.Actor = u.Username
				n.PostTitle = title
				notification.GlobalHub.Push(ownerID, n)
			}
		}
	}

	likes, dislikes := h.repo.CountPost(postID)
	writeJSON(w, likes, dislikes, newReaction)
}

// ReactComment handles POST /react/comment
func (h *Handler) ReactComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := auth.GetUserFromContext(r)
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	commentID, value, err := parseReactionForm(r)
	if err != nil {
		http.Error(w, "invalid input", http.StatusBadRequest)
		return
	}

	prevReaction := h.repo.GetUserComment(u.ID, commentID)
	if err = h.repo.UpsertComment(u.ID, commentID, value); err != nil {
		http.Error(w, "could not save reaction", http.StatusInternalServerError)
		return
	}
	newReaction := h.repo.GetUserComment(u.ID, commentID)

	if newReaction != 0 && newReaction != prevReaction {
		var ownerID, postID int64
		h.postDB.QueryRow(`SELECT user_id, post_id FROM Comments WHERE id = ?`, commentID).Scan(&ownerID, &postID)
		if ownerID != u.ID {
			nType := "like_comment"
			if value == Dislike {
				nType = "dislike_comment"
			}
			notifRepo := notification.NewRepository(h.postDB)
			n, _ := notifRepo.Create(ownerID, u.ID, nType, &postID, &commentID)
			if n != nil {
				n.Actor = u.Username
				notification.GlobalHub.Push(ownerID, n)
			}
		}
	}

	likes, dislikes := h.repo.CountComment(commentID)
	writeJSON(w, likes, dislikes, newReaction)
}

// ReactionUsers handles GET /react/users?type=post|comment&id=X&value=1|-1
func (h *Handler) ReactionUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	targetType := q.Get("type")
	id, err := strconv.ParseInt(q.Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	value, err := strconv.Atoi(q.Get("value"))
	if err != nil || (value != Like && value != Dislike) {
		http.Error(w, "invalid value", http.StatusBadRequest)
		return
	}

	var users []string
	switch targetType {
	case "post":
		users, err = h.repo.UsersWhoReactedPost(id, value)
	case "comment":
		users, err = h.repo.UsersWhoReactedComment(id, value)
	default:
		http.Error(w, "invalid type", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if users == nil {
		users = []string{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func parseReactionForm(r *http.Request) (int64, int, error) {
	if err := r.ParseForm(); err != nil {
		return 0, 0, err
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		return 0, 0, err
	}
	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil || (value != Like && value != Dislike) {
		return 0, 0, err
	}
	return id, value, nil
}

func writeJSON(w http.ResponseWriter, likes, dislikes, userReaction int) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"likes":        likes,
		"dislikes":     dislikes,
		"userReaction": userReaction,
	})
}
