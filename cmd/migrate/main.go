package main

import (
    "database/sql"
    "log"
    "os"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/sqlite3"
    "github.com/golang-migrate/migrate/v4/source/file"

    _ "github.com/mattn/go-sqlite3"
)
// This tool is used to run database migrations. It accepts a single argument to specify the migration direction (up or down).
func main(){
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration direction (up or down)")
	}

	direction := os.Args[1]
  // Open a connection to the SQLite database
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()
  // Create a new migrate instance with the SQLite database and the migration files
	instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		log.Fatal(err)
	}
  // Open the migration files from the specified directory
	fsrc ,err :=(&file.File{}).Open("cmd/migrate/migration")
	if err != nil {
		log.Fatal(err)
	}
  // Create a new migrate instance with the file source and the SQLite database
	m, err := migrate.NewWithInstance("file",fsrc, "sqlite3", instance)
	if err != nil {
		log.Fatal(err)
	}

	switch direction {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
	default:
		log.Fatal("Invalid migration direction. Use 'up' or 'down'")	
	}	
}