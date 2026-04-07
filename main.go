package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	initDatabase()
}

func initDatabase() {
	db, err := sql.Open("sqlite3", "db/main.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	query := "CREATE TABLE IF NOT EXISTS users (" +
		"id INTEGER PRIMARY KEY," +
		"username TEXT," +
		"password TEXT," +
		"email TEXT," +
		"firstname TEXT," +
		"lastsname TEXT" +
		")"

	_, err = db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

}
