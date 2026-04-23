package moderation

import (
	"net/http"
	"strconv"
	"strings"

	"forum/internal/auth"
	"forum/internal/category"
	"forum/internal/notification"
	"forum/internal/templates"
	"forum/internal/user"
)

type Handler struct {
	repo      *Repository
	catRepo   *category.Repository
	notifRepo *notification.Repository
}

func NewHandler(repo *Repository, catRepo *category.Repository, notifRepo *notification.Repository) *Handler {
	return &Handler{repo: repo, catRepo: catRepo, notifRepo: notifRepo}
}

// ── Middleware helpers ────────────────────────────────────────

func requireRole(r *http.Request, role string) bool {
	u := auth.GetUserFromContext(r)
	if u == nil {
		return false
	}
	if role == user.RoleModerator {
		return u.IsModerator()
	}
	return u.IsAdmin()
}

// ── Admin panel ───────────────────────────────────────────────

func (h *Handler) AdminPanel(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}

	u := auth.GetUserFromContext(r)
	users, _ := h.repo.GetAllUsers()
	requests, _ := h.repo.GetPendingRequests()
	reports, _ := h.repo.GetAllReports()
	cats, _ := h.catRepo.GetAll()
	notifs, _ := h.notifRepo.GetForUser(u.ID)

	if r.URL.Query().Get("tab") == "notifications" {
		_ = h.notifRepo.MarkAllRead(u.ID)
	}

	templates.Render(w, http.StatusOK, "admin.html", map[string]any{
		"User":          u,
		"Users":         users,
		"Requests":      requests,
		"Reports":       reports,
		"Categories":    cats,
		"Notifications": notifs,
	})
}

func (h *Handler) PromoteUser(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	admin := auth.GetUserFromContext(r)
	userID, _ := strconv.ParseInt(r.FormValue("user_id"), 10, 64)
	role := r.FormValue("role")
	if role != user.RoleUser && role != user.RoleModerator {
		templates.RenderError(w, http.StatusBadRequest, "invalid role")
		return
	}
	_ = h.repo.SetRole(userID, role)
	if role == user.RoleUser {
		h.repo.ResetRequestForUser(userID)
		if n, err := h.notifRepo.Create(userID, admin.ID, "mod_demoted", nil, nil); err == nil {
			notification.GlobalHub.Push(userID, n)
		}
	} else if role == user.RoleModerator {
		if n, err := h.notifRepo.Create(userID, admin.ID, "mod_promoted", nil, nil); err == nil {
			notification.GlobalHub.Push(userID, n)
		}
	}
	http.Redirect(w, r, "/admin?tab="+r.FormValue("tab"), http.StatusSeeOther)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	userID, _ := strconv.ParseInt(r.FormValue("user_id"), 10, 64)
	_ = h.repo.DeleteUser(userID)
	http.Redirect(w, r, "/admin?tab=users", http.StatusSeeOther)
}

func (h *Handler) ResolveRequest(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	admin := auth.GetUserFromContext(r)
	reqID, _ := strconv.ParseInt(r.FormValue("request_id"), 10, 64)
	userID, _ := strconv.ParseInt(r.FormValue("user_id"), 10, 64)
	approve := r.FormValue("action") == "approve"

	_ = h.repo.ResolveRequest(reqID, approve)
	nType := "mod_request_rejected"
	if approve {
		_ = h.repo.SetRole(userID, user.RoleModerator)
		nType = "mod_request_approved"
	}
	if n, err := h.notifRepo.Create(userID, admin.ID, nType, nil, nil); err == nil {
		notification.GlobalHub.Push(userID, n)
	}
	http.Redirect(w, r, "/admin?tab="+r.FormValue("tab"), http.StatusSeeOther)
}

func (h *Handler) ReplyReport(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	admin := auth.GetUserFromContext(r)
	reportID, _ := strconv.ParseInt(r.FormValue("report_id"), 10, 64)
	reply := strings.TrimSpace(r.FormValue("reply"))
	if reply == "" {
		templates.RenderError(w, http.StatusBadRequest, "reply cannot be empty")
		return
	}
	modID, err := h.repo.ReplyReport(reportID, reply)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not reply to report")
		return
	}
	if n, err := h.notifRepo.Create(modID, admin.ID, "report_reply", nil, nil); err == nil {
		notification.GlobalHub.Push(modID, n)
	}
	http.Redirect(w, r, "/admin?tab="+r.FormValue("tab"), http.StatusSeeOther)
}

func (h *Handler) AdminDeletePost(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	_ = h.repo.DeletePost(postID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) AdminDeleteComment(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
	postID := r.FormValue("post_id")
	_ = h.repo.DeleteComment(commentID)
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		templates.RenderError(w, http.StatusBadRequest, "category name required")
		return
	}
	_ = h.repo.CreateCategory(name)
	http.Redirect(w, r, "/admin?tab="+r.FormValue("tab"), http.StatusSeeOther)
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleAdmin) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	catID, _ := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	_ = h.repo.DeleteCategory(catID)
	http.Redirect(w, r, "/admin?tab="+r.FormValue("tab"), http.StatusSeeOther)
}

// ── Moderator panel ───────────────────────────────────────────

func (h *Handler) ModeratorPanel(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleModerator) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	u := auth.GetUserFromContext(r)
	reports, _ := h.repo.GetAllReports()

	// filter only this moderator's reports
	var myReports []*Report
	for _, rep := range reports {
		if rep.ModeratorID == u.ID {
			myReports = append(myReports, rep)
		}
	}

	templates.Render(w, http.StatusOK, "moderator.html", map[string]any{
		"User":    u,
		"Reports": myReports,
	})
}

func (h *Handler) ReportPost(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleModerator) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	u := auth.GetUserFromContext(r)
	postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	reason := r.FormValue("reason")
	_ = h.repo.CreateReport(u.ID, &postID, nil, reason)
	if adminID := h.repo.GetAdminID(); adminID != 0 {
		if n, err := h.notifRepo.Create(adminID, u.ID, "new_report", &postID, nil); err == nil {
			notification.GlobalHub.Push(adminID, n)
		}
	}
	http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

func (h *Handler) ReportComment(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleModerator) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	u := auth.GetUserFromContext(r)
	commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
	postID := r.FormValue("post_id")
	postIDInt, _ := strconv.ParseInt(postID, 10, 64)
	reason := r.FormValue("reason")
	_ = h.repo.CreateReport(u.ID, nil, &commentID, reason)
	if adminID := h.repo.GetAdminID(); adminID != 0 {
		if n, err := h.notifRepo.Create(adminID, u.ID, "new_report", &postIDInt, &commentID); err == nil {
			notification.GlobalHub.Push(adminID, n)
		}
	}
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

func (h *Handler) ModDeletePost(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleModerator) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	_ = h.repo.DeletePost(postID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) ModDeleteComment(w http.ResponseWriter, r *http.Request) {
	if !requireRole(r, user.RoleModerator) {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
	postID := r.FormValue("post_id")
	_ = h.repo.DeleteComment(commentID)
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

// ── Moderator request ─────────────────────────────────────────

func (h *Handler) RequestModerator(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method != http.MethodPost {
		templates.RenderError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if u.Role != user.RoleUser {
		templates.RenderError(w, http.StatusBadRequest, "only regular users can request moderator role")
		return
	}
	if h.repo.HasPendingRequest(u.ID) {
		templates.Render(w, http.StatusOK, "request_moderator.html", map[string]any{
			"User":    u,
			"Message": "You already have a pending request. Please wait for admin approval.",
		})
		return
	}
	if err := h.repo.CreateRequest(u.ID); err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not submit request")
		return
	}
	if adminID := h.repo.GetAdminID(); adminID != 0 {
		if n, err := h.notifRepo.Create(adminID, u.ID, "mod_request", nil, nil); err == nil {
			notification.GlobalHub.Push(adminID, n)
		}
	}
	templates.Render(w, http.StatusOK, "request_moderator.html", map[string]any{
		"User":    u,
		"Message": "Your request has been submitted. The admin will review it shortly.",
	})
}
