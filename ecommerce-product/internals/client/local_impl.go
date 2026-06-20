package client

import (
	"context"
	productclient "ecommerce-product-client"
	"ecommerce-product/internals/domain"
)

type ProductClientImpl struct {
	usecase domain.ProductUsecase
}

// GetProduct implements [productclient.ProductClient].
func (p *ProductClientImpl) GetProduct(ctx context.Context, id string) (*productclient.ProductDTO, error) {
	product, err  := p.usecase.GetByID(ctx, id)
	if err!=nil{
		return nil, err
	}
	return &productclient.ProductDTO{
		ID: product.ID,
		Name: product.Name,
		Price: product.Price,
		Stock: product.Stock,
	}, nil
}

// ReduceStock implements [productclient.ProductClient].
func (p *ProductClientImpl) ReduceStock(ctx context.Context, id string, qty int) error {
	return p.usecase.ReduceStock(ctx, id, qty)
}

func NewProductClientImpl(usecase domain.ProductUsecase) productclient.ProductClient {
	return &ProductClientImpl{usecase: usecase}
}
