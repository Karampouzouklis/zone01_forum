package comment_test

import (
	"testing"

	"forum/internal/comment"
	"forum/internal/post"
	"forum/internal/testutil"
	"forum/internal/user"
)

func seedUser(t *testing.T, repo *user.Repository, username string) int64 {
	t.Helper()
	id, err := repo.Create(&user.User{Username: username, Email: username + "@example.com", Password: "x"})
	if err != nil {
		t.Fatalf("seedUser: %v", err)
	}
	return id
}

func seedPost(t *testing.T, repo *post.Repository, userID int64) int64 {
	t.Helper()
	id, err := repo.Create(&post.Post{UserID: userID, Title: "T", Content: "C"}, nil)
	if err != nil {
		t.Fatalf("seedPost: %v", err)
	}
	return id
}

func TestCommentCreate_Success(t *testing.T) {
	db := testutil.SetupDB(t)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	repo := comment.NewRepository(db)

	uid := seedUser(t, userRepo, "alice")
	pid := seedPost(t, postRepo, uid)

	id, err := repo.Create(&comment.Comment{PostID: pid, UserID: uid, Content: "Nice post!"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected positive id, got %d", id)
	}
}

func TestCommentGetByPostID(t *testing.T) {
	db := testutil.SetupDB(t)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	repo := comment.NewRepository(db)

	uid := seedUser(t, userRepo, "bob")
	pid := seedPost(t, postRepo, uid)

	repo.Create(&comment.Comment{PostID: pid, UserID: uid, Content: "First"})
	repo.Create(&comment.Comment{PostID: pid, UserID: uid, Content: "Second"})

	comments, err := repo.GetByPostID(pid)
	if err != nil {
		t.Fatalf("GetByPostID: %v", err)
	}
	if len(comments) != 2 {
		t.Errorf("got %d comments, want 2", len(comments))
	}
}

func TestCommentGetByPostID_Empty(t *testing.T) {
	db := testutil.SetupDB(t)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	repo := comment.NewRepository(db)

	uid := seedUser(t, userRepo, "carol")
	pid := seedPost(t, postRepo, uid)

	comments, err := repo.GetByPostID(pid)
	if err != nil {
		t.Fatalf("GetByPostID: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("expected 0 comments, got %d", len(comments))
	}
}

func TestCommentEdit(t *testing.T) {
	db := testutil.SetupDB(t)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	repo := comment.NewRepository(db)

	uid := seedUser(t, userRepo, "dave")
	pid := seedPost(t, postRepo, uid)
	cid, _ := repo.Create(&comment.Comment{PostID: pid, UserID: uid, Content: "Old"})

	if err := repo.Edit(cid, "Updated"); err != nil {
		t.Fatalf("Edit: %v", err)
	}
	comments, _ := repo.GetByPostID(pid)
	if len(comments) == 0 || comments[0].Content != "Updated" {
		t.Errorf("content after edit = %q, want %q", comments[0].Content, "Updated")
	}
}

func TestCommentDelete_SoftDelete(t *testing.T) {
	db := testutil.SetupDB(t)
	userRepo := user.NewRepository(db)
	postRepo := post.NewRepository(db)
	repo := comment.NewRepository(db)

	uid := seedUser(t, userRepo, "eve")
	pid := seedPost(t, postRepo, uid)
	cid, _ := repo.Create(&comment.Comment{PostID: pid, UserID: uid, Content: "To delete"})

	if err := repo.Delete(cid); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	comments, _ := repo.GetByPostID(pid)
	if len(comments) != 0 {
		t.Errorf("expected 0 comments after soft delete, got %d", len(comments))
	}
}
