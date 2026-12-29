package category

import "time"

type Category struct {
	ID           uint16    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"Description"`
	Slug         string    `json:"slug"`
	Discontinued bool      `json:"discontinued"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
