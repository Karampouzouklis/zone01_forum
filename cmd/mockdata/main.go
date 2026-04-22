package main

import (
	"log"
	"os"

	"forum/internal/bootstrap"
	"forum/internal/db"
)

const defaultDBPath = "./data/forum.db"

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

	initial, err := bootstrap.EnsureInitialData(database, bootstrap.AdminConfig{
		Username:  os.Getenv("ADMIN_USERNAME"),
		Email:     os.Getenv("ADMIN_EMAIL"),
		Password:  os.Getenv("ADMIN_PASSWORD"),
		Firstname: os.Getenv("ADMIN_FIRSTNAME"),
		Lastname:  os.Getenv("ADMIN_LASTNAME"),
	})
	if err != nil {
		log.Fatalf("failed to ensure initial data: %v", err)
	}
	if initial.AdminCreated {
		log.Printf("initial data → created admin %q", os.Getenv("ADMIN_EMAIL"))
	} else if initial.AdminMissingConfig {
		log.Print("initial data → no admin exists and ADMIN_USERNAME / ADMIN_EMAIL / ADMIN_PASSWORD are not set")
	}

	result, err := bootstrap.SeedMockData(database)
	if err != nil {
		log.Fatalf("failed to seed mock data: %v", err)
	}

	log.Printf(
		"mock data → users created=%d posts created=%d comments created=%d reactions created=%d",
		result.UsersCreated, result.PostsCreated, result.CommentsCreated, result.ReactionsCreated,
	)
}
