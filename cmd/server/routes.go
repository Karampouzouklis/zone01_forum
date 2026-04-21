package main

import (
	"net/http"

	"forum/internal/auth"
	"forum/internal/comment"
	"forum/internal/moderation"
	"forum/internal/notification"
	"forum/internal/post"
	"forum/internal/reaction"
)

func registerRoutes(mux *http.ServeMux, authHandler *auth.Handler, oauthHandler *auth.OAuthHandler, authService *auth.Service, postHandler *post.Handler, commentHandler *comment.Handler, reactionHandler *reaction.Handler, modHandler *moderation.Handler, notifHandler *notification.Handler) {
	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))

	// Health check
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	// Auth
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			authHandler.RegisterGet(w, r)
		case http.MethodPost:
			authHandler.RegisterPost(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			authHandler.LoginGet(w, r)
		case http.MethodPost:
			authHandler.LoginPost(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/logout", authHandler.Logout)

	// OAuth2
	mux.HandleFunc("/auth/google",            oauthHandler.GoogleLogin)
	mux.HandleFunc("/auth/google/callback",   oauthHandler.GoogleCallback)
	mux.HandleFunc("/auth/github",            oauthHandler.GitHubLogin)
	mux.HandleFunc("/auth/github/callback",   oauthHandler.GitHubCallback)

	// Posts
	mux.HandleFunc("/", postHandler.Index)
	mux.HandleFunc("/post/create", authService.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			postHandler.CreateGet(w, r)
		case http.MethodPost:
			postHandler.CreatePost(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/post/", postHandler.View)

	// Comments
	mux.HandleFunc("/comment/create", authService.RequireAuth(commentHandler.Create))
	mux.HandleFunc("/comment/edit", authService.RequireAuth(commentHandler.Edit))
	mux.HandleFunc("/comment/delete", authService.RequireAuth(commentHandler.Delete))

	// Post edit/delete by owner
	mux.HandleFunc("/post/edit/", authService.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			postHandler.EditGet(w, r)
		case http.MethodPost:
			postHandler.EditPost(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/post/delete", authService.RequireAuth(postHandler.DeletePost))

	// Activity
	mux.HandleFunc("/activity", authService.RequireAuth(postHandler.Activity))

	// Notifications
	mux.HandleFunc("/notifications", authService.RequireAuth(notifHandler.List))
	mux.HandleFunc("/notifications/stream", authService.RequireAuth(notifHandler.Stream))
	mux.HandleFunc("/notifications/count", authService.RequireAuth(notifHandler.Count))

	// Reactions
	mux.HandleFunc("/react/post", authService.RequireAuth(reactionHandler.ReactPost))
	mux.HandleFunc("/react/comment", authService.RequireAuth(reactionHandler.ReactComment))
	mux.HandleFunc("/react/users", authService.RequireAuth(reactionHandler.ReactionUsers))

	// Moderator routes
	mux.HandleFunc("/moderator", authService.RequireAuth(modHandler.ModeratorPanel))
	mux.HandleFunc("/moderator/request", authService.RequireAuth(modHandler.RequestModerator))
	mux.HandleFunc("/moderator/post/delete", authService.RequireAuth(modHandler.ModDeletePost))
	mux.HandleFunc("/moderator/post/report", authService.RequireAuth(modHandler.ReportPost))
	mux.HandleFunc("/moderator/comment/delete", authService.RequireAuth(modHandler.ModDeleteComment))
	mux.HandleFunc("/moderator/comment/report", authService.RequireAuth(modHandler.ReportComment))

	// Admin routes
	mux.HandleFunc("/admin", authService.RequireAuth(modHandler.AdminPanel))
	mux.HandleFunc("/admin/user/role", authService.RequireAuth(modHandler.PromoteUser))
	mux.HandleFunc("/admin/user/delete", authService.RequireAuth(modHandler.DeleteUser))
	mux.HandleFunc("/admin/request/resolve", authService.RequireAuth(modHandler.ResolveRequest))
	mux.HandleFunc("/admin/report/reply", authService.RequireAuth(modHandler.ReplyReport))
	mux.HandleFunc("/admin/post/delete", authService.RequireAuth(modHandler.AdminDeletePost))
	mux.HandleFunc("/admin/comment/delete", authService.RequireAuth(modHandler.AdminDeleteComment))
	mux.HandleFunc("/admin/category/create", authService.RequireAuth(modHandler.CreateCategory))
	mux.HandleFunc("/admin/category/delete", authService.RequireAuth(modHandler.DeleteCategory))
}
