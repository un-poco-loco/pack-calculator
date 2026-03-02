package handler

import (
	"errors"
	"net/http"
	"re-partners/internal/model"
	"re-partners/internal/service"

	"github.com/gin-gonic/gin"
)

type calculatorService interface {
	Calculate(orderAmount int, customSizes []int) (*model.CalculationResult, error)
}

type CalculatorHandler struct {
	service calculatorService
}

func NewCalculatorHandler(svc calculatorService) *CalculatorHandler {
	return &CalculatorHandler{service: svc}
}

func (h *CalculatorHandler) Calculate(c *gin.Context) {
	var req struct {
		OrderAmount int   `json:"orderAmount" binding:"required"`
		PackSizes   []int `json:"packSizes"` // optional: override configured sizes
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	result, err := h.service.Calculate(req.OrderAmount, req.PackSizes)
	if err != nil {
		if errors.Is(err, service.ErrNoPackSizes) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"success":   false,
				"errorCode": "NO_PACK_SIZES",
				"error":     err.Error(),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}
