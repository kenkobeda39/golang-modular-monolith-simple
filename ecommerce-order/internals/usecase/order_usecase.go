package usecase

import (
	"context"
	"ecommerce-order/internals/domain"
	productclient "ecommerce-product-client"
	"time"

	"github.com/google/uuid"
)

type orderUsecase struct {
	repo          domain.OrderRepository
	productClient productclient.ProductClient
}

// CreateOrder implements [domain.OrderUsecase].
func (o *orderUsecase) CreateOrder(ctx context.Context, productID string, quantity int) (*domain.Order, error) {
	product, err := o.productClient.GetProduct(ctx, productID)
	if err!= nil {
		return nil, err
	}
	if err := o.productClient.ReduceStock(ctx, product.ID, quantity);err!=nil{
		return nil, err
	}
	totalPrice := product.Price * int64(quantity)
	order := &domain.Order{
		ID: uuid.New().String(),
		ProductID: product.ID,
		Quantity: quantity,
		TotalPrice: totalPrice,
		CreatedAt: time.Now(),
	}
	if err := o.repo.Save(ctx, order); err!=nil{
		return nil, err
	}
	return order, nil
}

func NewOrderUsecase(repo domain.OrderRepository, pc productclient.ProductClient) domain.OrderUsecase {
	return &orderUsecase{repo: repo, productClient: pc}
}
