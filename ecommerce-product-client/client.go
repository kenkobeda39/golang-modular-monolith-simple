package productclient

import "context"

type ProductDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64 `json:"price"`
	Stock int    `json:"stock"`
}

type ProductClient interface {
	GetProduct(ctx context.Context, id string) (*ProductDTO, error)
	ReduceStock(ctx context.Context, id string, qty int) error
}