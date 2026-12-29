package product

import (
	"time"
	"uuid"
)

type Product struct {
	ID          uuid.UUID `json:"id"`
	CategoryID  uint16    `json:"category_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UnitPrice   int64     `json:"unit_price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// IsPrimary: Show Primary Image in list
type ProductImage struct {
	ID         uuid.UUID `json:"id"`
	ProductID  uuid.UUID `json:"product_id"`
	StorageKey string    `json:"storage_key"`
	AltText    string    `json:"alt_text"`
	SortOrder  int       `json:"sort_order"`
	IsPrimary  bool      `json:"is_primary"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
