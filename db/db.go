package db

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func InitDB() *sql.DB {
	log.Println("Attempting to connect to database")
	connStr := os.Getenv("CONN_STR")

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Connected to database")
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	createTables(db)
	return db
}

func createTables(db *sql.DB) {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		keycode VARCHAR(8) PRIMARY KEY,
		name VARCHAR(50) NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT TRUE
	)`)
	log.Println("User Table created")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS readings (
		id SERIAL PRIMARY KEY,
		keycode VARCHAR(8) NOT NULL,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		mac VARCHAR(20) NOT NULL,
	    succeeded BOOLEAN NOT NULL
	)`)

	if err != nil {
		log.Fatal(err)
	}
	log.Println("Reading Table created")
}
