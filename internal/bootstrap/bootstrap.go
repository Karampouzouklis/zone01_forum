package bootstrap

import (
	"database/sql"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"forum/internal/user"
)

var defaultCategories = []string{
	"General",
	"Technology",
	"Science",
	"Sports",
	"Entertainment",
	"Politics",
	"Health",
	"Other",
}

type AdminConfig struct {
	Username  string
	Email     string
	Password  string
	Firstname string
	Lastname  string
}

type InitialDataResult struct {
	CategoriesCreated  int
	AdminPresent       bool
	AdminCreated       bool
	AdminMissingConfig bool
}

type MockDataResult struct {
	UsersCreated     int
	PostsCreated     int
	CommentsCreated  int
	ReactionsCreated int
}

func EnsureInitialData(db *sql.DB, cfg AdminConfig) (InitialDataResult, error) {
	var result InitialDataResult

	for _, name := range defaultCategories {
		res, err := db.Exec(`INSERT OR IGNORE INTO Categories (name) VALUES (?)`, name)
		if err != nil {
			return result, fmt.Errorf("seed category %q: %w", name, err)
		}
		n, _ := res.RowsAffected()
		result.CategoriesCreated += int(n)
	}

	adminCount, err := countAdmins(db)
	if err != nil {
		return result, err
	}
	if adminCount > 0 {
		result.AdminPresent = true
		return result, nil
	}

	if cfg.Username == "" || cfg.Email == "" || cfg.Password == "" {
		result.AdminMissingConfig = true
		return result, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.Password), bcrypt.DefaultCost)
	if err != nil {
		return result, fmt.Errorf("hash bootstrap admin password: %w", err)
	}

	if _, err = db.Exec(
		`INSERT INTO Users (username, email, password, firstname, lastname, role) VALUES (?, ?, ?, ?, ?, ?)`,
		cfg.Username, cfg.Email, string(hash), cfg.Firstname, cfg.Lastname, user.RoleAdmin,
	); err != nil {
		return result, fmt.Errorf("create bootstrap admin: %w", err)
	}

	result.AdminPresent = true
	result.AdminCreated = true
	return result, nil
}

func SeedMockData(db *sql.DB) (MockDataResult, error) {
	var result MockDataResult

	users := []struct {
		Username  string
		Email     string
		Password  string
		Firstname string
		Lastname  string
		Role      string
	}{
		{Username: "alice", Email: "alice.mock@example.com", Password: "mockpass123", Firstname: "Alice", Lastname: "Nguyen", Role: user.RoleUser},
		{Username: "bob", Email: "bob.mock@example.com", Password: "mockpass123", Firstname: "Bob", Lastname: "Petrov", Role: user.RoleModerator},
		{Username: "carol", Email: "carol.mock@example.com", Password: "mockpass123", Firstname: "Carol", Lastname: "Ionescu", Role: user.RoleUser},
		{Username: "diana", Email: "diana.mock@example.com", Password: "mockpass123", Firstname: "Diana", Lastname: "Marin", Role: user.RoleUser},
		{Username: "evan", Email: "evan.mock@example.com", Password: "mockpass123", Firstname: "Evan", Lastname: "Cole", Role: user.RoleUser},
	}

	userIDs := make(map[string]int64, len(users))
	for _, u := range users {
		id, created, err := ensureLocalUser(db, u.Username, u.Email, u.Password, u.Firstname, u.Lastname, u.Role)
		if err != nil {
			return result, err
		}
		if created {
			result.UsersCreated++
		}
		userIDs[u.Email] = id
	}

	categoryIDs, err := categoryIDsByName(db, []string{
		"General",
		"Technology",
		"Science",
		"Sports",
		"Entertainment",
		"Politics",
		"Health",
		"Other",
	})
	if err != nil {
		return result, err
	}

	posts := []struct {
		Email      string
		Title      string
		Content    string
		Categories []string
	}{
		{
			Email:      "alice.mock@example.com",
			Title:      "Welcome to the demo forum",
			Content:    "This is a sample thread so the forum does not start empty. Feel free to edit or delete mock content later.",
			Categories: []string{"General", "Technology"},
		},
		{
			Email:      "bob.mock@example.com",
			Title:      "Security checklist for our local setup",
			Content:    "Use this post to sanity-check HTTPS, sessions, and rate limiting while testing the security add-on.",
			Categories: []string{"Technology", "Science"},
		},
		{
			Email:      "carol.mock@example.com",
			Title:      "Which category structure feels best?",
			Content:    "We can keep the seeded categories, add a few more as admin, and use mock data to exercise the filters.",
			Categories: []string{"General", "Sports"},
		},
		{
			Email:      "diana.mock@example.com",
			Title:      "Favorite tricks for keeping discussions healthy",
			Content:    "I would like to collect moderation-friendly habits that keep threads useful before things need admin attention.",
			Categories: []string{"General", "Health"},
		},
		{
			Email:      "evan.mock@example.com",
			Title:      "Weekend match predictions",
			Content:    "This thread is just for a lighter discussion and to give the sports filter some realistic sample data.",
			Categories: []string{"Sports", "Entertainment"},
		},
		{
			Email:      "alice.mock@example.com",
			Title:      "Small usability fixes we should verify next",
			Content:    "I want a checklist for browser-side QA: create-post errors, reaction state after refresh, and image rendering after restart.",
			Categories: []string{"Technology", "Other"},
		},
		{
			Email:      "bob.mock@example.com",
			Title:      "How much mock data is enough for demos?",
			Content:    "Enough to show pagination, categories, comments, and moderation paths, but not so much that the seed feels noisy.",
			Categories: []string{"General", "Technology"},
		},
		{
			Email:      "carol.mock@example.com",
			Title:      "Interesting science links this week",
			Content:    "Dropping a few discussion starters here helps us verify category browsing and more realistic front-page variety.",
			Categories: []string{"Science", "General"},
		},
	}

	postIDs := make(map[string]int64, len(posts))
	for _, p := range posts {
		ownerID := userIDs[p.Email]
		postID, created, err := ensurePost(db, ownerID, p.Title, p.Content, mapCategoryNames(categoryIDs, p.Categories))
		if err != nil {
			return result, err
		}
		if created {
			result.PostsCreated++
		}
		postIDs[p.Title] = postID
	}

	comments := []struct {
		Email   string
		Post    string
		Content string
	}{
		{Email: "bob.mock@example.com", Post: "Welcome to the demo forum", Content: "The mock data looks good for checking comments and notifications."},
		{Email: "carol.mock@example.com", Post: "Welcome to the demo forum", Content: "This also helps confirm that the home page is not empty on a clean database."},
		{Email: "alice.mock@example.com", Post: "Security checklist for our local setup", Content: "Once the cert exists, we can switch between HTTP-only and HTTPS modes easily."},
		{Email: "diana.mock@example.com", Post: "Security checklist for our local setup", Content: "It would also be useful to verify how the browser behaves after we trust a local certificate."},
		{Email: "evan.mock@example.com", Post: "Which category structure feels best?", Content: "I like having a small default set and then letting admins refine it as the forum grows."},
		{Email: "alice.mock@example.com", Post: "Favorite tricks for keeping discussions healthy", Content: "A clear code of conduct and visible moderation tools usually make a big difference."},
		{Email: "bob.mock@example.com", Post: "Favorite tricks for keeping discussions healthy", Content: "Fast responses to reports matter more than having too many rules nobody reads."},
		{Email: "carol.mock@example.com", Post: "Weekend match predictions", Content: "I am mostly here to make sure the sports category does not look empty in demos."},
		{Email: "diana.mock@example.com", Post: "Weekend match predictions", Content: "Now we also have a good place to test multi-comment threads with lighter content."},
		{Email: "evan.mock@example.com", Post: "Small usability fixes we should verify next", Content: "The form-preservation improvement should be easy to spot with a realistic seeded feed."},
		{Email: "carol.mock@example.com", Post: "Small usability fixes we should verify next", Content: "I would add forced logout messaging and image upload persistence to that checklist."},
		{Email: "alice.mock@example.com", Post: "How much mock data is enough for demos?", Content: "Enough to show the main flows without making reviewers hunt through irrelevant content."},
		{Email: "diana.mock@example.com", Post: "How much mock data is enough for demos?", Content: "A couple of users, several categories, and a few active threads already go a long way."},
		{Email: "bob.mock@example.com", Post: "Interesting science links this week", Content: "This one helps show that the category filters still work well when several threads are active."},
		{Email: "evan.mock@example.com", Post: "Interesting science links this week", Content: "We can keep adding links later, but this is enough for testing comments today."},
	}

	for _, c := range comments {
		commentID, created, err := ensureComment(db, postIDs[c.Post], userIDs[c.Email], c.Content)
		if err != nil {
			return result, err
		}
		if created {
			result.CommentsCreated++
		}
		_ = commentID
	}

	reactions := []struct {
		Email string
		Post  string
		Value int
	}{
		{Email: "bob.mock@example.com", Post: "Welcome to the demo forum", Value: 1},
		{Email: "carol.mock@example.com", Post: "Welcome to the demo forum", Value: 1},
		{Email: "alice.mock@example.com", Post: "Security checklist for our local setup", Value: 1},
		{Email: "diana.mock@example.com", Post: "Security checklist for our local setup", Value: 1},
		{Email: "evan.mock@example.com", Post: "Which category structure feels best?", Value: 1},
		{Email: "alice.mock@example.com", Post: "Favorite tricks for keeping discussions healthy", Value: 1},
		{Email: "bob.mock@example.com", Post: "Small usability fixes we should verify next", Value: 1},
		{Email: "carol.mock@example.com", Post: "Interesting science links this week", Value: 1},
	}

	for _, r := range reactions {
		created, err := ensurePostReaction(db, userIDs[r.Email], postIDs[r.Post], r.Value)
		if err != nil {
			return result, err
		}
		if created {
			result.ReactionsCreated++
		}
	}

	return result, nil
}

func countAdmins(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM Users WHERE role = ?`, user.RoleAdmin).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count admins: %w", err)
	}
	return count, nil
}

func ensureLocalUser(db *sql.DB, username, email, password, firstname, lastname, role string) (int64, bool, error) {
	repo := user.NewRepository(db)
	existing, err := repo.GetByEmail(email)
	if err == nil {
		if existing.Role != role {
			if _, err = db.Exec(`UPDATE Users SET role = ? WHERE id = ?`, role, existing.ID); err != nil {
				return 0, false, fmt.Errorf("update mock user role: %w", err)
			}
		}
		return existing.ID, false, nil
	}
	if !errors.Is(err, user.ErrNotFound) {
		return 0, false, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, false, fmt.Errorf("hash mock user password: %w", err)
	}

	res, err := db.Exec(
		`INSERT INTO Users (username, email, password, firstname, lastname, role) VALUES (?, ?, ?, ?, ?, ?)`,
		username, email, string(hash), firstname, lastname, role,
	)
	if err != nil {
		return 0, false, fmt.Errorf("create mock user %q: %w", email, err)
	}
	id, _ := res.LastInsertId()
	return id, true, nil
}

func categoryIDsByName(db *sql.DB, names []string) (map[string]int64, error) {
	ids := make(map[string]int64, len(names))
	for _, name := range names {
		var id int64
		err := db.QueryRow(`SELECT id FROM Categories WHERE name = ?`, name).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("load category %q: %w", name, err)
		}
		ids[name] = id
	}
	return ids, nil
}

func mapCategoryNames(ids map[string]int64, names []string) []int64 {
	var categoryIDs []int64
	for _, name := range names {
		if id, ok := ids[name]; ok {
			categoryIDs = append(categoryIDs, id)
		}
	}
	return categoryIDs
}

func ensurePost(db *sql.DB, userID int64, title, content string, categoryIDs []int64) (int64, bool, error) {
	var id int64
	err := db.QueryRow(`SELECT id FROM Posts WHERE user_id = ? AND title = ?`, userID, title).Scan(&id)
	if err == nil {
		return id, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, fmt.Errorf("check mock post %q: %w", title, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, false, fmt.Errorf("begin mock post transaction: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO Posts (user_id, title, content, image_path) VALUES (?, ?, ?, '')`,
		userID, title, content,
	)
	if err != nil {
		return 0, false, fmt.Errorf("insert mock post %q: %w", title, err)
	}
	id, _ = res.LastInsertId()

	for _, categoryID := range categoryIDs {
		if _, err = tx.Exec(`INSERT INTO Posts_Categories (post_id, category_id) VALUES (?, ?)`, id, categoryID); err != nil {
			return 0, false, fmt.Errorf("attach mock post category: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, false, fmt.Errorf("commit mock post %q: %w", title, err)
	}
	return id, true, nil
}

func ensureComment(db *sql.DB, postID, userID int64, content string) (int64, bool, error) {
	var id int64
	err := db.QueryRow(
		`SELECT id FROM Comments WHERE post_id = ? AND user_id = ? AND content = ?`,
		postID, userID, content,
	).Scan(&id)
	if err == nil {
		return id, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, fmt.Errorf("check mock comment: %w", err)
	}

	res, err := db.Exec(`INSERT INTO Comments (post_id, user_id, content) VALUES (?, ?, ?)`, postID, userID, content)
	if err != nil {
		return 0, false, fmt.Errorf("insert mock comment: %w", err)
	}
	id, _ = res.LastInsertId()
	return id, true, nil
}

func ensurePostReaction(db *sql.DB, userID, postID int64, value int) (bool, error) {
	res, err := db.Exec(
		`INSERT OR IGNORE INTO Interactions_Posts (user_id, post_id, interaction) VALUES (?, ?, ?)`,
		userID, postID, value,
	)
	if err != nil {
		return false, fmt.Errorf("insert mock reaction: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
