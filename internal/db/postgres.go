package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq" // side-effect import — registers the "postgres" driver, like referencing a provider package in C#
)

func NewPostgres(connStr string) *sql.DB {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	return db
}
