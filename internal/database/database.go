package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const driverName = "sqlite3"

// Создание и подключение к базе данных
func ConnectionToDB(dbName string) (*sql.DB, error) {
	db, err := sql.Open(driverName, dbName)
	if err != nil {
		return nil, fmt.Errorf("error opening database %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database %v", err)
	}
	return db, nil
}

// Выполняет миграции базы данных
func RunMigrations(db *sql.DB) error {
	pathToFile := filepath.Join("migrations", "001_init.sql")

	file, err := os.ReadFile(pathToFile)
	if err != nil {
		return fmt.Errorf("error reading migration file %s: %v", pathToFile, err)
	}

	// Проверка существования таблицы migrations
	var tableName string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'migrations'").Scan(&tableName) // Надо прочитать, что это значит
	if err == sql.ErrNoRows {
		log.Println("Table migrations not found, running migration")
	} else if err != nil {
		return fmt.Errorf("error checking migrations table: %v", err)
	} else {
		// Проверка выполнения миграции
		var migrationName string
		err = db.QueryRow("SELECT name FROM migrations WHERE name = '001_init.sql'").Scan(&migrationName)
		if err == sql.ErrNoRows {
			log.Println("Migration 001_init.sql not found, running migration")
		} else if err != nil {
			return fmt.Errorf("error checking migration: %v", err)
		} else {
			log.Println("Migration 001_init.sql already completed")
			return nil
		}
	}

	// Выполнение миграции
	_, err = db.Exec(string(file))
	if err != nil {
		return fmt.Errorf("error while running migration %s: %v", pathToFile, err)
	}

	// Записывает миграцию в migrations
	_, err = db.Exec("INSERT INTO migrations (name) VALUES ('001_init.sql')")
	if err != nil {
		return fmt.Errorf("error adding entry to migrations: %v", err)
	}

	log.Printf("Migration 001_init.sql completed successfully")
	return nil
}
