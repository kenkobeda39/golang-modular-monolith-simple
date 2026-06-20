package usecase

import (
	"context"
	"ecommerce-product/internals/domain"
	"time"

	"github.com/google/uuid"
)

type productUsecase struct {
	repo domain.ProductRepository
}

// CreateProduct implements [domain.ProductUsecase].
func (p *productUsecase) CreateProduct(ctx context.Context, name string, price int64, stock int) (*domain.Product, error) {
	product := &domain.Product{
		ID: uuid.New().String(),
		Name: name,
		Price: price,
		Stock: stock,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := p.repo.Create(ctx, product); err!=nil {
		return nil, err
	}
	return product, nil
}

// GetByID implements [domain.ProductUsecase].
func (p *productUsecase) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	return p.repo.FindByID(ctx, id)
}

// ReduceStock implements [domain.ProductUsecase].
func (p *productUsecase) ReduceStock(ctx context.Context, id string, qty int) error {
	product, err := p.repo.FindByID(ctx, id)
	if err != nil {return err}
	if product.Stock < qty {
		return domain.NewBadRequestError("Insufficient product stock")
	}
	product.Stock -= qty
	product.UpdatedAt = time.Now()
	return p.repo.Update(ctx, product)
}

func NewProductUsecase(repo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{repo}
}
