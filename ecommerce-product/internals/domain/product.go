package domain

import (
	"context"
	"time"
)

type Product struct {
	ID        string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	Price     int64     `gorm:"not null" json:"price"`
	Stock     int       `gorm:"not null" json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProductRepository interface{
	FindByID(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, product *Product) error
	Create(ctx context.Context, product *Product) error
}

type ProductUsecase interface {
	GetByID(ctx context.Context, id string) (*Product, error)
	ReduceStock(ctx context.Context, id string, qty int) error
	CreateProduct(ctx context.Context, name string, price int64, stock int) (*Product, error)
}