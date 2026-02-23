package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type Database struct {
	DB *sql.DB
}

func New(connectionString string) (*Database, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	log.Println("Database connection established")
	return &Database{DB: db}, nil
}

func (d *Database) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS articles (
		id VARCHAR(255) PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		url TEXT NOT NULL,
		publication_date TIMESTAMP NOT NULL,
		source_name VARCHAR(255) NOT NULL,
		category TEXT[] NOT NULL,
		relevance_score FLOAT NOT NULL,
		latitude FLOAT NOT NULL,
		longitude FLOAT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_category ON articles USING GIN(category);
	CREATE INDEX IF NOT EXISTS idx_source_name ON articles(source_name);
	CREATE INDEX IF NOT EXISTS idx_relevance_score ON articles(relevance_score);
	CREATE INDEX IF NOT EXISTS idx_publication_date ON articles(publication_date DESC);
	CREATE INDEX IF NOT EXISTS idx_location ON articles(latitude, longitude);
	CREATE INDEX IF NOT EXISTS idx_title_description ON articles USING gin(to_tsvector('english', title || ' ' || description));

	CREATE TABLE IF NOT EXISTS user_events (
		id SERIAL PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		article_id VARCHAR(255) NOT NULL,
		event_type VARCHAR(50) NOT NULL,
		latitude FLOAT NOT NULL,
		longitude FLOAT NOT NULL,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_user_events_article ON user_events(article_id);
	CREATE INDEX IF NOT EXISTS idx_user_events_timestamp ON user_events(timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_user_events_location ON user_events(latitude, longitude);
	`

	_, err := d.DB.Exec(schema)
	if err != nil {
		return fmt.Errorf("error creating schema: %w", err)
	}

	log.Println("Database schema initialized")
	return nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}
