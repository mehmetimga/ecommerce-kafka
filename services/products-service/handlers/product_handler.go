package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/ecommerce/products-service/services"
	"github.com/ecommerce/shared/types"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService *services.ProductService
}

func NewProductHandler(productService *services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	product, err := h.productService.GetProduct(id)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Product not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get product"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(product))
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	filter := &types.ProductFilter{
		Page:      1,
		Limit:     20,
		SortBy:    "id",
		SortOrder: "asc",
	}

	// Parse query parameters
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filter.Page = p
		}
	}

	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil && l > 0 && l <= 100 {
			filter.Limit = l
		}
	}

	if category := c.Query("category"); category != "" {
		filter.Category = &category
	}

	if brand := c.Query("brand"); brand != "" {
		filter.Brand = &brand
	}

	if minPrice := c.Query("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			filter.MinPrice = &price
		}
	}

	if maxPrice := c.Query("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			filter.MaxPrice = &price
		}
	}

	if status := c.Query("status"); status != "" {
		productStatus := types.ProductStatus(status)
		filter.Status = &productStatus
	}

	if inStock := c.Query("in_stock"); inStock != "" {
		if stock, err := strconv.ParseBool(inStock); err == nil {
			filter.InStock = &stock
		}
	}

	if sortBy := c.Query("sort_by"); sortBy != "" {
		filter.SortBy = sortBy
	}

	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		filter.SortOrder = sortOrder
	}

	products, total, err := h.productService.ListProducts(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to list products"))
		return
	}

	c.JSON(http.StatusOK, types.PaginatedResponse(products, filter.Page, filter.Limit, total))
}

func (h *ProductHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Search query is required"))
		return
	}

	filter := &types.ProductFilter{
		Page:      1,
		Limit:     20,
		SortBy:    "id",
		SortOrder: "asc",
	}

	// Parse pagination parameters
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filter.Page = p
		}
	}

	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil && l > 0 && l <= 100 {
			filter.Limit = l
		}
	}

	products, total, err := h.productService.SearchProducts(query, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to search products"))
		return
	}

	c.JSON(http.StatusOK, types.PaginatedResponse(products, filter.Page, filter.Limit, total))
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req types.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	product, err := h.productService.CreateProduct(&req)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to create product"))
		return
	}

	c.JSON(http.StatusCreated, types.SuccessResponse(product))
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	var req types.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	product, err := h.productService.UpdateProduct(id, &req)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Product not found"))
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, types.ErrorResponse("DUPLICATE_ERROR", err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to update product"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(product))
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	err = h.productService.DeleteProduct(id)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Product not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to delete product"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "Product deleted successfully",
	}))
}

func (h *ProductHandler) UpdateStock(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	var req services.UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	err = h.productService.UpdateStock(id, req.Quantity)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Product not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to update stock"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "Stock updated successfully",
		"quantity": req.Quantity,
	}))
}

func (h *ProductHandler) AddProductImage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	var req services.AddImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid request body"))
		return
	}

	image, err := h.productService.AddProductImage(id, &req)
	if err != nil {
		if err.Error() == "product not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Product not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to add image"))
		return
	}

	c.JSON(http.StatusCreated, types.SuccessResponse(image))
}

func (h *ProductHandler) DeleteProductImage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid product ID"))
		return
	}

	imageIdStr := c.Param("imageId")
	imageId, err := strconv.Atoi(imageIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, types.ErrorResponse("VALIDATION_ERROR", "Invalid image ID"))
		return
	}

	err = h.productService.DeleteProductImage(id, imageId)
	if err != nil {
		if err.Error() == "image not found" {
			c.JSON(http.StatusNotFound, types.ErrorResponse("NOT_FOUND", "Image not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to delete image"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"message": "Image deleted successfully",
	}))
}

func (h *ProductHandler) GetCategories(c *gin.Context) {
	categories, err := h.productService.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get categories"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"categories": categories,
		"total":      len(categories),
	}))
}

func (h *ProductHandler) GetBrands(c *gin.Context) {
	brands, err := h.productService.GetBrands()
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.ErrorResponse("INTERNAL_ERROR", "Failed to get brands"))
		return
	}

	c.JSON(http.StatusOK, types.SuccessResponse(gin.H{
		"brands": brands,
		"total":  len(brands),
	}))
}