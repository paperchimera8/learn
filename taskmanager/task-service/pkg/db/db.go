package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() *sql.DB {
	connStr := "host=localhost port=5432 user=vital password=postgres dbname=postgres sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	if err = DB.Ping(); err != nil {
		panic(err)
	}

	createTables()
	log.Println("Подключено к БД и миграции выполнены")
	return DB
}

func createTables() {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL
	);`

	tasksTable := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		status VARCHAR(50) NOT NULL,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_tasks_id ON tasks(id);
	CREATE INDEX IF NOT EXISTS idx_tasks_user_id ON tasks(user_id);`

	if _, err := DB.Exec(usersTable); err != nil {
		log.Fatalf("Ошибка создания таблицы users: %v", err)
	}

	if _, err := DB.Exec(tasksTable); err != nil {
		log.Fatalf("Ошибка создания таблицы tasks: %v", err)
	}
}
