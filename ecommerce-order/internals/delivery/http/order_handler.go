package http

import (
	"ecommerce-order/internals/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateOrderRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,gt=0"`
}

type OrderResponse struct {
	ID         string `json:"id"`
	ProductID  string `json:"product_id"`
	Quantity   int    `json:"quantity"`
	TotalPrice int64  `json:"total_price"`
}

func mapToOrderResponse(o *domain.Order) *OrderResponse{
	return &OrderResponse{
		ID: o.ID,
		ProductID: o.ProductID,
		Quantity: o.Quantity,
		TotalPrice: o.TotalPrice,
	}
}
type OrderHandler struct{
	usecase domain.OrderUsecase
}

func RegisterRoutes(r gin.IRouter, usecase domain.OrderUsecase){
	handler := &OrderHandler{usecase: usecase}
	api := r.Group("/api/orders")
	{
		api.POST("", handler.CreateOrder)
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req);err!=nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order, err := h.usecase.CreateOrder(c.Request.Context(), req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusCreated, mapToOrderResponse(order))
}