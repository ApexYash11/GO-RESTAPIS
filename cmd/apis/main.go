package main

import (
	"GO-RESTAPIS/internal/database"
	"GO-RESTAPIS/internal/env"
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
	_ "github.com/joho/godotenv/autoload"
)

type application struct {
	port int 
	jwtSecret string
	models database.Models
}

func main() {
	db ,err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err) // fatal is used to log the error and terminate the program if there is an issue opening the database connection. This ensures that the program does not continue executing with an invalid database connection
	}
	defer db.Close() // defer is used to ensure that the database connection is closed when the function exits, even if an error occurs. This helps prevent resource leaks and ensures that the database connection is properly released

	models := database.NewModels(db)
	app := &application{
		port: env.GetEnvInt("PORT",8000),
		jwtSecret: env.GetEnvString("JWT_SECRET","some-secret-64585"),
		models: models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}

}