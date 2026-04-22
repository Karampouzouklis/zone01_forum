package post

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofrs/uuid/v5"

	"forum/internal/auth"
	"forum/internal/category"
	"forum/internal/comment"
	"forum/internal/reaction"
	"forum/internal/templates"
	"forum/internal/user"
)

type Handler struct {
	posts      *Repository
	categories *category.Repository
	comments   *comment.Repository
	reactions  *reaction.Repository
	users      *user.Repository
}

const postsPerPage = 8

func NewHandler(posts *Repository, categories *category.Repository, comments *comment.Repository, reactions *reaction.Repository, users *user.Repository) *Handler {
	return &Handler{posts: posts, categories: categories, comments: comments, reactions: reactions, users: users}
}

// Index renders the home page with optional filters.
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		templates.RenderError(w, http.StatusNotFound, "page not found")
		return
	}

	u := auth.GetUserFromContext(r)

	var categoryID, userID int64
	onlyLiked := false
	page := 1

	if v := r.URL.Query().Get("category"); v != "" {
		categoryID, _ = strconv.ParseInt(v, 10, 64)
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if u != nil {
		if r.URL.Query().Get("filter") == "mine" {
			userID = u.ID
		}
		if r.URL.Query().Get("filter") == "liked" {
			userID = u.ID
			onlyLiked = true
		}
	}

	offset := (page - 1) * postsPerPage
	posts, totalPosts, err := h.posts.GetPage(categoryID, userID, onlyLiked, postsPerPage, offset)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not load posts")
		return
	}
	if u != nil {
		h.applyPostReactions(u.ID, posts)
	}

	cats, err := h.categories.GetAll()
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	totalUsers, err := h.users.Count()
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not load user stats")
		return
	}

	totalPages := int(math.Ceil(float64(totalPosts) / float64(postsPerPage)))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	makePageURL := func(target int) string {
		q := r.URL.Query()
		if target <= 1 {
			q.Del("page")
		} else {
			q.Set("page", strconv.Itoa(target))
		}
		encoded := q.Encode()
		if encoded == "" {
			return "/"
		}
		return "/?" + encoded
	}

	var pageLinks []map[string]any
	start := max(1, page-2)
	end := min(totalPages, page+2)
	for i := start; i <= end; i++ {
		pageLinks = append(pageLinks, map[string]any{
			"Number":   i,
			"URL":      makePageURL(i),
			"IsActive": i == page,
		})
	}

	templates.Render(w, http.StatusOK, "index.html", map[string]any{
		"User":       u,
		"Posts":      posts,
		"Categories": cats,
		"Filter":     r.URL.Query().Get("filter"),
		"CategoryID": categoryID,
		"TotalUsers": totalUsers,
		"Pagination": map[string]any{
			"Page":       page,
			"TotalPages": totalPages,
			"HasPrev":    page > 1,
			"HasNext":    page < totalPages,
			"PrevURL":    makePageURL(page - 1),
			"NextURL":    makePageURL(page + 1),
			"PageLinks":  pageLinks,
			"TotalPosts": totalPosts,
		},
	})
}

// CreateGet renders the new post form.
func (h *Handler) CreateGet(w http.ResponseWriter, r *http.Request) {
	cats, err := h.categories.GetAll()
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	templates.Render(w, http.StatusOK, "create_post.html", createPostViewData(auth.GetUserFromContext(r), cats, "", "", nil, ""))
}

const (
	maxImageSize = 20 << 20 // 20 MB
	uploadsDir   = "./web/static/uploads"
)

var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

// CreatePost handles new post submission.
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)

	if err := r.ParseMultipartForm(maxImageSize); err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	selected := selectedCategoryIDs(r.Form["categories"])
	cats, _ := h.categories.GetAll()

	if title == "" || content == "" {
		templates.Render(w, http.StatusUnprocessableEntity, "create_post.html",
			createPostViewData(u, cats, title, content, selected, "Title and content are required"))
		return
	}

	imagePath, err := handleImageUpload(r)
	if err != nil {
		templates.Render(w, http.StatusUnprocessableEntity, "create_post.html",
			createPostViewData(u, cats, title, content, selected, err.Error()))
		return
	}

	var catIDs []int64
	for _, v := range r.Form["categories"] {
		id, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			catIDs = append(catIDs, id)
		}
	}

	postID, err := h.posts.Create(&Post{UserID: u.ID, Title: title, Content: content, ImagePath: imagePath}, catIDs)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not create post")
		return
	}

	http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

// handleImageUpload saves the uploaded image and returns its public path.
// Returns empty string if no file was uploaded.
func handleImageUpload(r *http.Request) (string, error) {
	file, header, err := r.FormFile("image")
	if err != nil {
		// No file uploaded — that's fine.
		return "", nil
	}
	defer file.Close()

	if header.Size > maxImageSize {
		return "", fmt.Errorf("image is too large (max 20 MB)")
	}

	// Read first 512 bytes to detect MIME type.
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("could not read image")
	}
	mimeType := http.DetectContentType(buf[:n])
	ext, ok := allowedTypes[mimeType]
	if !ok {
		return "", fmt.Errorf("unsupported image type (allowed: JPEG, PNG, GIF)")
	}

	// Seek back to start before saving.
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("could not process image")
	}

	id, _ := uuid.NewV4()
	filename := id.String() + ext
	dst, err := os.Create(filepath.Join(uploadsDir, filename))
	if err != nil {
		return "", fmt.Errorf("could not save image")
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("could not save image")
	}

	return "/static/uploads/" + filename, nil
}

// View renders a single post with its comments.
func (h *Handler) View(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid post id")
		return
	}

	p, err := h.posts.GetByID(id)
	if err != nil {
		templates.RenderError(w, http.StatusNotFound, "post not found")
		return
	}

	comments, err := h.comments.GetByPostID(id)
	if err != nil {
		templates.RenderError(w, http.StatusInternalServerError, "could not load comments")
		return
	}

	if currentUser := auth.GetUserFromContext(r); currentUser != nil {
		p.UserReaction = h.reactions.GetUserPost(currentUser.ID, p.ID)
		h.applyCommentReactions(currentUser.ID, comments)
	}

	templates.Render(w, http.StatusOK, "post.html", map[string]any{
		"User":     auth.GetUserFromContext(r),
		"Post":     p,
		"Comments": comments,
	})
}

// EditGet renders the edit post form.
func (h *Handler) EditGet(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	idStr := strings.TrimPrefix(r.URL.Path, "/post/edit/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	p, err := h.posts.GetByID(id)
	if err != nil || p.UserID != u.ID {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	cats, _ := h.categories.GetAll()
	selectedIDs, _ := h.posts.GetCategoryIDs(id)
	selected := make(map[int64]bool, len(selectedIDs))
	for _, cid := range selectedIDs {
		selected[cid] = true
	}
	templates.Render(w, http.StatusOK, "edit_post.html", map[string]any{
		"User":       u,
		"Post":       p,
		"Categories": cats,
		"Selected":   selected,
	})
}

// EditPost handles POST /post/edit/{id}.
func (h *Handler) EditPost(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	idStr := strings.TrimPrefix(r.URL.Path, "/post/edit/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	ownerID, err := h.posts.GetOwnerID(id)
	if err != nil || ownerID != u.ID {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}

	if err = r.ParseMultipartForm(maxImageSize); err != nil {
		templates.RenderError(w, http.StatusBadRequest, "invalid form data")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	if title == "" || content == "" {
		templates.RenderError(w, http.StatusUnprocessableEntity, "title and content are required")
		return
	}

	_ = h.posts.Edit(id, title, content)

	// Update image only if a new file was uploaded.
	newImage, imgErr := handleImageUpload(r)
	if imgErr != nil {
		templates.RenderError(w, http.StatusUnprocessableEntity, imgErr.Error())
		return
	}
	if newImage != "" {
		_ = h.posts.UpdateImage(id, newImage)
	}

	// Update categories.
	var catIDs []int64
	for _, v := range r.Form["categories"] {
		cid, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			catIDs = append(catIDs, cid)
		}
	}
	_ = h.posts.UpdateCategories(id, catIDs)

	http.Redirect(w, r, "/post/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// DeletePost handles POST /post/delete.
func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
	ownerID, err := h.posts.GetOwnerID(postID)
	if err != nil || ownerID != u.ID {
		templates.RenderError(w, http.StatusForbidden, "access denied")
		return
	}
	_ = h.posts.Delete(postID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Activity renders the user's activity page.
func (h *Handler) Activity(w http.ResponseWriter, r *http.Request) {
	u := auth.GetUserFromContext(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	myPosts, _ := h.posts.GetAll(0, u.ID, false)
	likedPosts, _ := h.posts.GetAll(0, u.ID, true)
	myComments, _ := h.comments.GetByUserID(u.ID)

	templates.Render(w, http.StatusOK, "activity.html", map[string]any{
		"User":       u,
		"MyPosts":    myPosts,
		"LikedPosts": likedPosts,
		"MyComments": myComments,
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func createPostViewData(u *user.User, categories []*category.Category, title, content string, selected map[int64]bool, errMsg string) map[string]any {
	return map[string]any{
		"User":       u,
		"Categories": categories,
		"Title":      title,
		"Content":    content,
		"Selected":   selected,
		"Error":      errMsg,
	}
}

func selectedCategoryIDs(values []string) map[int64]bool {
	selected := make(map[int64]bool, len(values))
	for _, value := range values {
		id, err := strconv.ParseInt(value, 10, 64)
		if err == nil {
			selected[id] = true
		}
	}
	return selected
}

func (h *Handler) applyPostReactions(userID int64, posts []*Post) {
	for _, p := range posts {
		if p == nil {
			continue
		}
		p.UserReaction = h.reactions.GetUserPost(userID, p.ID)
	}
}

func (h *Handler) applyCommentReactions(userID int64, comments []*comment.Comment) {
	for _, c := range comments {
		if c == nil {
			continue
		}
		c.UserReaction = h.reactions.GetUserComment(userID, c.ID)
	}
}
