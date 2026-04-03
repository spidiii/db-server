package domain

import "time"

type Item struct {
	ID           int64
	Name         string
	Amount       int
	Price        float64
	PricePerUnit float64
	CreatedAt    time.Time
}

type ItemSummary struct {
	Name  string
	Amount int
	Total float64
	PricePerUnit float64
}

type ByuingRule struct {
	Name string
	Price_buy float64
	Price_last float64
}