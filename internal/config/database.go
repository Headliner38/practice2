package config

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

// InitDatabase инициализирует подключение к базе данных
func InitDatabase(cfg *DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		return nil, err
	}

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Successfully connected to database")

	// Создаем таблицу если её нет
	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

// createTables создает необходимые таблицы
func createTables(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS notes (
			id SERIAL PRIMARY KEY,
			title VARCHAR(255) NOT NULL,
			content TEXT,
			created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`

	if _, err := db.Exec(query); err != nil {
		return err
	}

	log.Println("Table 'notes' created or already exists")
	return nil
}
