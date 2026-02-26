package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"steam-db/internal/domain"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error){
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS transactions(
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		amount INTEGER NOT NULL,
		price REAL not NULL,
		price_per_unit REAL not null,
		created_at INTEGER NOT NULL 		
		);
	CREATE INDEX IF NOT EXISTS idx_name ON transactions(name);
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

func (s *Storage) Add(item domain.Item) (int64, error) {
	const op = "storage.sqlite.Add"

	stmt, err := s.db.Prepare(`
	INSERT INTO transactions(name, amount, price, price_per_unit, created_at) VALUES(?, ?, ?, ?, ?)`)

	if err != nil {
		return 0, fmt.Errorf("%s: %w",op,err)
	}

	res, err := stmt.Exec(
		item.Name,
		item.Amount,
		item.Price,
		item.PricePerUnit,
		item.CreatedAt.Unix(),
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

func (s *Storage) GetSummary() ([]domain.ItemSummary, error) {
	const op = "storage.sqlite.GetSummary"
	
	stmt, err := s.db.Prepare(`
	select name, sum(amount), sum(price), sum(price)/sum(amount) from transactions
	group by name
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := stmt.Query()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	var summaries []domain.ItemSummary
	for rows.Next() {
		var item domain.ItemSummary 
		if err := rows.Scan(&item.Name, &item.Amount, &item.Total, &item.PricePerUnit); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		summaries = append(summaries, item)
	}
	return summaries, nil
}

func (s * Storage) GetByName(name string) ([]domain.Item, error) {
	const op = "storage.sqlite.GetByName"

	stmt, err := s.db.Prepare(`
	select id, name, amount, price, price_per_unit, created_at from transactions
	where name = ?
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	rows, err := stmt.Query(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	var summaries []domain.Item
	for rows.Next() {
		var item domain.Item
		var createdAtint int64

		if err := rows.Scan(&item.ID, &item.Name,&item.Amount,&item.Price,&item.PricePerUnit,&createdAtint); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		item.CreatedAt = time.Unix(createdAtint, 0)
		summaries = append(summaries, item)
	}
	return summaries, nil
}
