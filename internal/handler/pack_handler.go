package handler

import (
	"net/http"
	"re-partners/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PackHandler struct {
	service *service.PackService
}

func NewPackHandler(service *service.PackService) *PackHandler {
	return &PackHandler{service: service}
}

func (h *PackHandler) GetPackSizes(c *gin.Context) {
	sizes, err := h.service.GetActiveSizes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    sizes,
	})
}

func (h *PackHandler) AddPackSize(c *gin.Context) {
	var req struct {
		Size int `json:"size" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	if err := h.service.AddSize(req.Size); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
	})
}

func (h *PackHandler) DeletePackSize(c *gin.Context) {
	sizeStr := c.Param("size")
	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid pack size",
		})
		return
	}

	if err := h.service.RemoveSize(size); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

func (h *PackHandler) UpdatePackSizes(c *gin.Context) {
	var req struct {
		Sizes []int `json:"sizes" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	if err := h.service.UpdateAllSizes(req.Sizes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

func (h *PackHandler) ResetPackSizes(c *gin.Context) {
	if err := h.service.ResetToDefaults(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}
