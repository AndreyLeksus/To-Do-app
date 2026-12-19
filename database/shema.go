package database

import (
	"database/sql"
	"fmt"
)

func CreateUsersTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			login TEXT NOT NULL UNIQUE,
			pass TEXT NOT NULL,
			email TEXT NOT NULL
		);
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	return nil

}

func CreateTasksTable(db *sql.DB) error {
	query := `CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		done BOOLEAN NOT NULL DEFAULT FALSE,
		important BOOLEAN NOT NULL DEFAULT FALSE,
		category TEXT,
		date TEXT,
		description TEXT,

		FOREIGN KEY (user_id) REFERENCES users(id)
			ON DELETE CASCADE
	);`

	_, err := db.Exec(query)
	if err != nil{
		fmt.Println(err)
		return err
	}


	return nil

}
