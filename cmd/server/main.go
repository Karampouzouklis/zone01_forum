package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"forum/internal/auth"
	"forum/internal/bootstrap"
	"forum/internal/category"
	"forum/internal/comment"
	"forum/internal/db"
	"forum/internal/middleware"
	"forum/internal/moderation"
	"forum/internal/notification"
	"forum/internal/post"
	"forum/internal/reaction"
	"forum/internal/user"
)

const (
	defaultHTTPPort  = "8080"
	defaultHTTPSPort = "8443"
	defaultDBPath    = "./data/forum.db"
	defaultCertFile  = "./certs/cert.pem"
	defaultKeyFile   = "./certs/key.pem"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = defaultDBPath
	}

	database, err := db.Init(dbPath)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer database.Close()
	log.Println("database initialized")

	initialData, err := bootstrap.EnsureInitialData(database, bootstrap.AdminConfig{
		Username:  os.Getenv("ADMIN_USERNAME"),
		Email:     os.Getenv("ADMIN_EMAIL"),
		Password:  os.Getenv("ADMIN_PASSWORD"),
		Firstname: os.Getenv("ADMIN_FIRSTNAME"),
		Lastname:  os.Getenv("ADMIN_LASTNAME"),
	})
	if err != nil {
		log.Fatalf("failed to ensure initial data: %v", err)
	}
	if initialData.CategoriesCreated > 0 {
		log.Printf("initial data → seeded %d categories", initialData.CategoriesCreated)
	}
	switch {
	case initialData.AdminCreated:
		log.Printf("initial data → created bootstrap admin %q", os.Getenv("ADMIN_EMAIL"))
	case initialData.AdminPresent:
		log.Print("initial data → admin user already present")
	case initialData.AdminMissingConfig:
		log.Print("initial data → no admin found; set ADMIN_USERNAME, ADMIN_EMAIL, and ADMIN_PASSWORD to bootstrap one")
	}

	// Repositories
	userRepo := user.NewRepository(database)
	sessionRepo := auth.NewSessionRepository(database)
	postRepo := post.NewRepository(database)
	categoryRepo := category.NewRepository(database)
	commentRepo := comment.NewRepository(database)
	reactionRepo := reaction.NewRepository(database)
	modRepo := moderation.NewRepository(database)
	notifRepo := notification.NewRepository(database)

	httpPort := os.Getenv("PORT")
	if httpPort == "" {
		httpPort = defaultHTTPPort
	}
	httpsPort := os.Getenv("HTTPS_PORT")
	if httpsPort == "" {
		httpsPort = defaultHTTPSPort
	}

	certFile := os.Getenv("CERT_FILE")
	if certFile == "" {
		certFile = defaultCertFile
	}
	keyFile := os.Getenv("KEY_FILE")
	if keyFile == "" {
		keyFile = defaultKeyFile
	}

	tlsEnabled, tlsStatusMessage := localTLSStatus(certFile, keyFile)

	// Services / Handlers
	authService := auth.NewService(userRepo, sessionRepo)

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		scheme := "http"
		port := httpPort
		if tlsEnabled {
			scheme = "https"
			port = httpsPort
		}
		baseURL = scheme + "://localhost:" + port
	}
	oauthService := auth.NewOAuthService(
		os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"),
		os.Getenv("GITHUB_CLIENT_ID"), os.Getenv("GITHUB_CLIENT_SECRET"),
		baseURL,
		userRepo, sessionRepo,
	)
	authHandler := auth.NewHandler(authService, oauthService.GoogleEnabled(), oauthService.GitHubEnabled())
	oauthHandler := auth.NewOAuthHandler(oauthService)
	postHandler := post.NewHandler(postRepo, categoryRepo, commentRepo, reactionRepo, userRepo)
	commentHandler := comment.NewHandler(commentRepo, notifRepo)
	reactionHandler := reaction.NewHandler(reactionRepo)
	notifHandler := notification.NewHandler(notifRepo)
	modHandler := moderation.NewHandler(modRepo, categoryRepo, notifRepo)

	mux := http.NewServeMux()
	registerRoutes(mux, authHandler, oauthHandler, authService, postHandler, commentHandler, reactionHandler, modHandler, notifHandler)

	// Middleware chain: LoadUser → RateLimit
	rateLimiter := middleware.NewRateLimiter(20, 50) // 20 req/sec, burst 50
	handler := authService.LoadUser(rateLimiter.Limit(mux))

	// TLS config with strong cipher suites
	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
		},
	}

	if tlsEnabled {
		httpsServer := &http.Server{
			Addr:         ":" + httpsPort,
			Handler:      handler,
			TLSConfig:    tlsCfg,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		// HTTP server that redirects everything to HTTPS
		httpServer := &http.Server{
			Addr:         ":" + httpPort,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				target := fmt.Sprintf("https://%s:%s%s", "localhost", httpsPort, r.RequestURI)
				http.Redirect(w, r, target, http.StatusMovedPermanently)
			}),
		}

		log.Print(tlsStatusMessage)
		log.Printf("BASE_URL → %s", baseURL)
		log.Printf("HTTP  → redirecting on :%s", httpPort)
		log.Printf("HTTPS → listening on :%s", httpsPort)

		// Start HTTP redirect server in a goroutine
		go func() {
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("http server error: %v", err)
			}
		}()

		// Start HTTPS server (blocking)
		if err := httpsServer.ListenAndServeTLS(certFile, keyFile); err != nil {
			log.Fatalf("https server error: %v", err)
		}
		return
	}

	httpServer := &http.Server{
		Addr:         ":" + httpPort,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Print(tlsStatusMessage)
	log.Printf("BASE_URL → %s", baseURL)
	log.Printf("HTTP  → listening on :%s", httpPort)

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server error: %v", err)
	}
}

func localTLSStatus(certFile, keyFile string) (bool, string) {
	certExists := fileExists(certFile)
	keyExists := fileExists(keyFile)

	switch {
	case certExists && keyExists:
		return true, fmt.Sprintf("TLS → enabled with cert %q and key %q", certFile, keyFile)
	case !certExists && !keyExists:
		return false, fmt.Sprintf("TLS → disabled; cert %q and key %q not found, starting in HTTP-only mode", certFile, keyFile)
	default:
		return false, fmt.Sprintf("TLS → disabled; cert exists=%t key exists=%t, starting in HTTP-only mode", certExists, keyExists)
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
