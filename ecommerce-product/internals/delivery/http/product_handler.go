package http

import (
	"ecommerce-product/internals/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateProductRequest struct {
	Name  string `json:"name" binding:"required,min=3,max=255"`
	Price int64  `json:"price" binding:"required,gt=0"`
	Stock int    `json:"stock" binding:"required,gt=0"`
}

type ProductResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}

func mapToProductResponse(p *domain.Product) *ProductResponse{
	return &ProductResponse{
		ID: p.ID,
		Name: p.Name,
		Price: p.Price,
		Stock: p.Stock,
	}
}

type ProductHandler struct {
	usecase domain.ProductUsecase
}

func RegisterRoutes(r gin.IRouter, usecase domain.ProductUsecase){
	handler := &ProductHandler{usecase: usecase}
	api := r.Group("/api/products")
	{
		api.POST("", handler.CreateProduct)
		api.GET("/:id", handler.GetProduct)
	}
}
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req);err != nil {
		c.Error(domain.NewBadRequestError(err.Error()))
		return
	}
	product, err := h.usecase.CreateProduct(c.Request.Context(), req.Name, req.Price, req.Stock)
	if err != nil {
		c.Error(err) 
		return
	}
	c.JSON(http.StatusCreated, mapToProductResponse(product))
}
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")
	product,err:=h.usecase.GetByID(c.Request.Context(),id)
	if err!=nil{
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, mapToProductResponse(product))
}