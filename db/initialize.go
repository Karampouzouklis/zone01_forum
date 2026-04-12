package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func CreateTables(dbFile string) {
	db, err := sql.Open("sqlite3", dbFile)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queries := []string{
		"CREATE TABLE IF NOT EXISTS users (" +
			"id INTEGER PRIMARY KEY," +
			"username TEXT," +
			"password TEXT," +
			"email TEXT," +
			"firstname TEXT," +
			"lastsname TEXT" +
			")",
		"CREATE TABLE IF NOT EXISTS categories (" +
			"id INTEGER PRIMARY KEY," +
			"name TEXT" +
			")",
		"CREATE TABLE IF NOT EXISTS posts (" +
			"id INTEGER PRIMARY KEY," +
			"user_id INTEGER," +
			"title TEXT," +
			"content TEXT," +
			"created_at DATETIME" +
			")",
		"CREATE TABLE IF NOT EXISTS comments (" +
			"id INTEGER PRIMARY KEY," +
			"user_id INTEGER," +
			"post_id INTEGER," +
			"content TEXT," +
			"created_at DATETIME" +
			")",
		"CREATE TABLE IF NOT EXISTS sessions (" +
			"token TEXT PRIMARY KEY," +
			"user_id INTEGER NOT NULL," +
			"expires_at DATETIME NOT NULL" +
			")",
	}

	for _, query := range queries {
		_, err = db.Exec(query)
		if err != nil {
			log.Fatal(err)
		}
	}

}
