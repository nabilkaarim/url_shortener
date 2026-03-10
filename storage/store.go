package storage

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"os"
)

//store represent
type Store struct{
	db *sql.DB
}

func NewStore() (*Store, error){
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "host=127.0.0.1 user=postgres password=walrus008 dbname=url_shortener sslmode=disable"
	}
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}
	
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}
	
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			short_code TEXT PRIMARY KEY,
			long_url TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}
	
	return &Store{db: db}, nil
}

func (s *Store) Save(shortCode, longURL string) error {
	_, err := s.db.Exec(
		"INSERT INTO urls (short_code, long_url) VALUES ($1,$2)",
		shortCode, longURL,
	)
	return err
}

func (s *Store) Get(shortCode string) (string, bool) {
	var longURL string
	err := s.db.QueryRow (
		"SELECT long_url FROM urls WHERE short_code = $1",
		shortCode,
	).Scan(&longURL)
	
	if err != nil {
		return "", false
	}
	
	return longURL, true
}

func (s *Store) Exists(shortCode string) bool {
	_, exist := s.Get(shortCode)
	return exist
}


