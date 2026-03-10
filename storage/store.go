package storage

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

//store represent
type Store struct{
	db *sql.DB
}

func NewStore() (*Store, error){
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		return nil, err
	}
	
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			short_code TEXT PRIMARY KEY,
			long_url TEXT NOT NULL
		)
	`)
	
	if err != nil {
		return nil, err
	}
	
	return &Store{db: db}, nil
}

func (s *Store) Save(shortCode, longURL string) error {
	_, err := s.db.Exec(
		"INSERT INTO urls (short_code, long_url) VALUES (?,?)",
		shortCode, longURL,
	)
	return err
}

func (s *Store) Get(shortCode string) (string, bool) {
	var longURL string
	err := s.db.QueryRow (
		"SELECT long_url FROM urls WHERE short_code = ?",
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


