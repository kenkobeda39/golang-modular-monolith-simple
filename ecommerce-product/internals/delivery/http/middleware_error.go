package http

import (
	"ecommerce-product/internals/domain"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			if appErr, ok := errors.AsType[*domain.AppError](err); ok {
				c.JSON(appErr.Code, gin.H{"error": appErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			c.Abort()
		}
	}
}