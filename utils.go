package main

import "database/sql"

func connectDB() *sql.DB {
	db, err := sql.Open("pgx", "postgres://user:pass@localhost:5432/dbname")
	if err != nil {
		panic(err)
	}
	return db
}
