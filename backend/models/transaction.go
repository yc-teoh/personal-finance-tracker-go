package models

import "time"

type Transaction struct {
	ID                 uint64    `json:"id"`
	Name               string    `json:"name"`
	Status             string    `json:"status"`
	AmountCents        uint64    `json:"amount_cents"`
	AccountID          uint64    `json:"account_id"`
	SpendingCategoryID uint64    `json:"spending_category_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
