package db

import (
	"database/sql"
	"fmt"
	"log"

)

var DB *sql.DB

func InitDB() error {
	connStr := "postgres://newsuser:newspass@localhost:5432/newsdb?sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("DB is not open: %w", err)
	}
	if err = DB.Ping(); err != nil {
		log.Printf("REAL DB ERROR TYPE: %T", err)
		log.Printf("REAL DB ERROR VALUE: %+v", err)
		return err
	}

	log.Println("Connection is succefull")

	creteTableSQL := `
	CREATE TABLE IF NOT EXISTS news(
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		url TEXT NOT NULL UNIQUE,
		original_text TEXT,
		summary TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS subscribers(
	id SERIAL PRIMARY KEY,
	email TEXT NOT NULL UNIQUE,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err = DB.Exec(creteTableSQL); err != nil {
		return fmt.Errorf("Database is not created: %w", err)
	}

	log.Println("Tables is created")
	return nil
}
