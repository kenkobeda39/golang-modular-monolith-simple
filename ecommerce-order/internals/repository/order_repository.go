package repository

import (
	"context"
	"ecommerce-order/internals/domain"

	"gorm.io/gorm"
)

type orderRepository struct {
	db *gorm.DB
}

// Save implements [domain.OrderRepository].
func (o *orderRepository) Save(ctx context.Context, order *domain.Order) error {
	if err := o.db.WithContext(ctx).Create(order).Error;err!=nil{
		return err
	}
	return nil
}

func NewOrderRepository(db *gorm.DB) domain.OrderRepository {
	return &orderRepository{db: db}
}
