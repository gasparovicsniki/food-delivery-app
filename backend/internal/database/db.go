package database

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(host, port, user, password, dbname string) error {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	log.Println("Successfully connected to database")
	return nil
}

func RunMigrations() error {
	migrationPath := filepath.Join("internal", "database", "migrations", "init.sql")
	content, err := ioutil.ReadFile(migrationPath)
	if err != nil {
		return err
	}

	_, err = DB.Exec(string(content))
	if err != nil {
		return err
	}

	log.Println("Migrations completed successfully")
	return nil
}
