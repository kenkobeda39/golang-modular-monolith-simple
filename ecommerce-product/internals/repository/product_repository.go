package repository

import (
	"context"
	"ecommerce-product/internals/domain"
	"errors"

	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

// Create implements [domain.ProductRepository].
func (p *productRepository) Create(ctx context.Context, product *domain.Product) error {
	if err := p.db.WithContext(ctx).Create(product).Error;err!=nil{
		return domain.NewInternalServerError(err.Error())
	}
	return nil
}

// FindByID implements [domain.ProductRepository].
func (p *productRepository) FindByID(ctx context.Context, id string) (*domain.Product, error) {
	var product domain.Product
	if err := p.db.WithContext(ctx).First(&product, "id = ?", id).Error; err!= nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewNotFoundError("product not found")
		}
		return nil, domain.NewInternalServerError(err.Error())
	}
	return &product, nil
}

// Update implements [domain.ProductRepository].
func (p *productRepository) Update(ctx context.Context, product *domain.Product) error {
	if err := p.db.WithContext(ctx).Save(product).Error; err!=nil{
		return domain.NewInternalServerError(err.Error())
	}
	return nil
}

func NewProductRepository(db *gorm.DB) domain.ProductRepository {
	return &productRepository{db: db}
}
