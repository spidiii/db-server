package buyingrulesgo

import (
	"database/sql"
	"fmt"
	"math"
	"steam-db/internal/domain"
)

type Storage struct {
	db *sql.DB
}

func New(StoragePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", StoragePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS items(
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		price_buy REAL not NULL,
		price_last REAL	
		);
	CREATE INDEX IF NOT EXISTS idx_name ON items(name);
	`)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_, err = stmt.Exec()

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Add(rule domain.ByuingRule) (int64, error) {
	const op = "storage.sqlite.Add"

	stmt, err := s.db.Prepare(`
	INSERT INTO items(name, price_buy) VALUES(?, ?)`)

	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}

	res, err := stmt.Exec(
		rule.Name,
		math.Round(rule.Price_buy*100)/100,
	)

	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}

	return id, nil
}

func (s *Storage) GetSummary() ([]domain.ByuingRule, error) {
	const op = "storage.buyingrules.GetSummery"

	stmt, err := s.db.Prepare(`
	select name, price_buy, COALESCE(price_last,0) from items`)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := stmt.Query()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	var summaries []domain.ByuingRule
	for rows.Next() {
		var rule domain.ByuingRule
		if err := rows.Scan(&rule.Name, &rule.Price_buy, &rule.Price_last); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		summaries = append(summaries, rule)
	}
	return summaries, nil
}


func (s *Storage) UpdateLastSell (rule domain.ByuingRule) (int64, error) {
	const op = "storage.buyingrules.UpdateLastSell"

	stmt, err := s.db.Prepare(`
	UPDATE items 
	SET price_last = ?
	WHERE name = ?`)

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	res, err := stmt.Exec(
		math.Round(rule.Price_last*100)/100,
		rule.Name,
	)

	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return rows, nil
}

func (s *Storage) UpdateBuyPrice (rule domain.ByuingRule) (int64, error) {
	const op = "storage.buyingrules.UpdateBuyPrice"

	stmt, err := s.db.Prepare(`
	UPDATE items 
	SET price_buy = ?
	WHERE name = ?`)

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	res, err := stmt.Exec(
		math.Round(rule.Price_buy*100)/100,
		rule.Name,
	)

	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return rows, nil
}