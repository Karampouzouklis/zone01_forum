package main

import (
	"forum/db"
)

func main() {
	dbFile := "data/main.db"

	db.CreateTables(dbFile)

}
