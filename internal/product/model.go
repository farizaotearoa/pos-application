package product

import (
	"time"
)

type Product struct {
	ID          int64
	Name        string
	Description string
	Price       int64
	Deleted     bool
	CreatedAt   time.Time
	CreatedBy   string
	UpdatedAt   *time.Time
	UpdatedBy   *string
}
