package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// ConnectWithRetry tries to connect to database with exponential backoff.
func ConnectWithRetry(dsn string, maxRetries int) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		log.Printf("🔄 Database connection attempt %d/%d...", attempt, maxRetries)

		db, err = sql.Open("postgres", dsn)
		if err != nil {
			if attempt == maxRetries {
				return nil, fmt.Errorf("failed to open database after %d attempts: %w", maxRetries, err)
			}

			waitTime := time.Duration(1<<uint(attempt-1)) * time.Second
			log.Printf("⚠️  Failed to open database: %v. Retrying in %v...", err, waitTime)
			time.Sleep(waitTime)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Println("✅ Database connected successfully!")
			return db, nil
		}

		_ = db.Close()

		if attempt == maxRetries {
			return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
		}

		waitTime := time.Duration(1<<uint(attempt-1)) * time.Second
		log.Printf("⚠️  Connection failed: %v. Retrying in %v...", err, waitTime)
		time.Sleep(waitTime)
	}

	return nil, fmt.Errorf("unexpected database connection retry failure")
}
