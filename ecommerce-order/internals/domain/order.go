package domain

import (
	"context"
	"time"
)

type Order struct {
	ID         string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	ProductID  string    `gorm:"type:varchar(50);not null" json:"product_id"`
	Quantity   int       `gorm:"not null" json:"quantity"`
	TotalPrice int64     `gorm:"not null" json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}

type OrderRepository interface{
	Save(ctx context.Context, order *Order) error
}

type OrderUsecase interface {
	CreateOrder(ctx context.Context, productID string, quantity int) (*Order, error)
}