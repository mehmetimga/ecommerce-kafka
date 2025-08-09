package handlers

import (
	"net/http"
	"strconv"

	"github.com/ecommerce/shared/types"
	"github.com/ecommerce/stock-service/models"
	"github.com/ecommerce/stock-service/services"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	stockService *services.StockService
}

func NewStockHandler(stockService *services.StockService) *StockHandler {
	return &StockHandler{stockService: stockService}
}

func (h *StockHandler) GetStock(c *gin.Context) {
	productIDStr := c.Param("productId")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	stock, err := h.stockService.GetStock(productID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(stock))
}

func (h *StockHandler) GetBatchStock(c *gin.Context) {
	var req models.BatchStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	if len(req.ProductIDs) == 0 {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Product IDs are required"))
		return
	}

	if len(req.ProductIDs) > 100 {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Maximum 100 products allowed per request"))
		return
	}

	stocks, err := h.stockService.GetBatchStock(req.ProductIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"stocks": stocks,
		"total":  len(stocks),
	}))
}

func (h *StockHandler) ReserveStock(c *gin.Context) {
	var req models.ReserveStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	userID := getUserID(c)

	err := h.stockService.ReserveStock(&req, userID)
	if err != nil {
		if err.Error() == "insufficient stock" {
			c.JSON(http.StatusConflict, types.ErrorResponse("INSUFFICIENT_STOCK", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to reserve stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message":    "Stock reserved successfully",
		"product_id": req.ProductID,
		"quantity":   req.Quantity,
		"order_id":   req.OrderID,
	}))
}

func (h *StockHandler) ReleaseStock(c *gin.Context) {
	var req models.ReleaseStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	userID := getUserID(c)

	err := h.stockService.ReleaseStock(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to release stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message":    "Stock released successfully",
		"product_id": req.ProductID,
		"quantity":   req.Quantity,
		"order_id":   req.OrderID,
	}))
}

func (h *StockHandler) AdjustStock(c *gin.Context) {
	var req models.AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	userID := c.GetInt("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", "User ID not found"))
		return
	}

	err := h.stockService.AdjustStock(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to adjust stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message":    "Stock adjusted successfully",
		"product_id": req.ProductID,
		"quantity":   req.Quantity,
		"reason":     req.Reason,
	}))
}

func (h *StockHandler) Restock(c *gin.Context) {
	var req models.RestockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	userID := c.GetInt("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, types.ErrorResponse("AUTH_ERROR", "User ID not found"))
		return
	}

	err := h.stockService.Restock(&req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to restock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message":    "Product restocked successfully",
		"product_id": req.ProductID,
		"quantity":   req.Quantity,
	}))
}

func (h *StockHandler) UpdateReorderLevels(c *gin.Context) {
	var req models.UpdateReorderLevelsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	err := h.stockService.UpdateReorderLevels(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to update reorder levels"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message":          "Reorder levels updated successfully",
		"product_id":       req.ProductID,
		"reorder_point":    req.ReorderPoint,
		"reorder_quantity": req.ReorderQuantity,
	}))
}

func (h *StockHandler) GetLowStockProducts(c *gin.Context) {
	products, err := h.stockService.GetLowStockProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get low stock products"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"products": products,
		"total":    len(products),
	}))
}

func (h *StockHandler) GetStockMovements(c *gin.Context) {
	productIDStr := c.Param("productId")
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	movements, err := h.stockService.GetStockMovements(productID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get stock movements"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"product_id": productID,
		"movements":  movements,
		"total":      len(movements),
	}))
}

func getUserID(c *gin.Context) *int {
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(int); ok && id > 0 {
			return &id
		}
	}
	return nil
}