package main

import (
	"database/sql"
	"log"
	"net/http"

	"forum/internal/auth"
	"forum/internal/db"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbFile := "data/main.db"

	db.CreateTables(dbFile)

	database, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	http.HandleFunc("/register", auth.RegisterHandler(database))
	http.HandleFunc("/login", auth.LoginHandler(database))
	http.HandleFunc("/logout", auth.LogoutHandler(database))

	// Example of a protected route
	http.HandleFunc("/me", auth.RequireAuth(database, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("You are authenticated!"))
	}))

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
