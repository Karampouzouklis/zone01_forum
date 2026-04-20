package comment

import (
	"net/http"
	"strconv"
	"strings"

	"forum/internal/auth"
	"forum/internal/notification"
	"forum/internal/templates"
)

type Handler struct {
	repo        *Repository
	notifRepo   *notification.Repository
}

func NewHandler(repo *Repository, notifRepo *notification.Repository) *Handler {
	return &Handler{repo: repo, notifRepo: notifRepo}
}

// Create handles POST /comment/create.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := auth.GetUserFromContext(r)
	if err := r.ParseForm(); err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	postID, err := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	if err != nil || postID <= 0 {
		templates.RenderError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		templates.RenderError(w, http.StatusUnprocessableEntity, "comment cannot be empty")
		return
	}

	commentID, err := h.repo.Create(&Comment{PostID: postID, UserID: u.ID, Content: content})
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not save comment")
		return
	}

	// Notify post owner
	var ownerID int64
	var title string
	h.repo.DB().QueryRow(`SELECT user_id, title FROM Posts WHERE id = ?`, postID).Scan(&ownerID, &title)
	if ownerID != u.ID {
		n, _ := h.notifRepo.Create(ownerID, u.ID, "comment", &postID, &commentID)
		if n != nil {
			n.Actor = u.Username
			n.PostTitle = title
			notification.GlobalHub.Push(ownerID, n)
		}
	}

	http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

// Edit handles POST /comment/edit.
func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := auth.GetUserFromContext(r)
	commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
	postID := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))

	if content == "" {
		templates.RenderError(w, http.StatusUnprocessableEntity, "comment cannot be empty")
		return
	}
	ownerID, err := h.repo.GetOwnerID(commentID)
	if err != nil || ownerID != u.ID {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	_ = h.repo.Edit(commentID, content)
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

// Delete handles POST /comment/delete.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	u := auth.GetUserFromContext(r)
	commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
	postID := r.FormValue("post_id")

	ownerID, err := h.repo.GetOwnerID(commentID)
	if err != nil || ownerID != u.ID {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	_ = h.repo.Delete(commentID)
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}
