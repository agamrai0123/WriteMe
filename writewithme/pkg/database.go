package pkg

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

func initializeDatabase() (*sql.DB, error) {
	// Database initialization logic here
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=%s",
		AppConfig.Database.Host, AppConfig.Database.Port, AppConfig.Database.User,
		AppConfig.Database.Password, AppConfig.Database.Name, AppConfig.Database.SSLMode)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings
	if AppConfig.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(AppConfig.Database.MaxOpenConns)
	}
	if AppConfig.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(AppConfig.Database.MaxIdleConns)
	}
	if AppConfig.Database.ConnMaxLifetimeMinutes > 0 {
		db.SetConnMaxLifetime(time.Duration(AppConfig.Database.ConnMaxLifetimeMinutes) * time.Minute)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Println("✓ Successfully connected to database!")
	return db, nil
}
