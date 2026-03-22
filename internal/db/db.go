package db

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// Init initializes the global DB connection.
// Replace placeholder values in dsn with your username/password/host/dbname.
func Init(dsn string) error {
	if DB != nil {
		return nil
	}

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("cannot open mysql: %w", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("cannot ping mysql: %w", err)
	}

	return nil
}

func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}
