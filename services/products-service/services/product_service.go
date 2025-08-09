package services

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"

	"github.com/ecommerce/products-service/repository"
	"github.com/ecommerce/shared/types"
)

type ProductService struct {
	productRepo *repository.ProductRepository
	cache       *CacheService
}

func NewProductService(productRepo *repository.ProductRepository, cache *CacheService) *ProductService {
	return &ProductService{
		productRepo: productRepo,
		cache:       cache,
	}
}

func (s *ProductService) GetProduct(id int) (*types.Product, error) {
	ctx := context.Background()
	cacheKey := s.cache.BuildProductKey(id)

	// Try to get from cache
	var product types.Product
	if err := s.cache.Get(ctx, cacheKey, &product); err == nil {
		return &product, nil
	}

	// Get from database
	dbProduct, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(ctx, cacheKey, dbProduct)

	return dbProduct, nil
}

func (s *ProductService) ListProducts(filter *types.ProductFilter) ([]*types.Product, int, error) {
	// Set defaults
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}

	ctx := context.Background()
	
	// Create cache key based on filter
	filterJSON, _ := json.Marshal(filter)
	filterHash := fmt.Sprintf("%x", md5.Sum(filterJSON))
	cacheKey := s.cache.BuildProductListKey(filter.Page, filter.Limit, filterHash)

	// Try to get from cache
	type cachedResult struct {
		Products []*types.Product `json:"products"`
		Total    int              `json:"total"`
	}
	
	var cached cachedResult
	if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
		return cached.Products, cached.Total, nil
	}

	// Get from database
	products, total, err := s.productRepo.List(filter)
	if err != nil {
		return nil, 0, err
	}

	// Cache the result
	s.cache.Set(ctx, cacheKey, cachedResult{
		Products: products,
		Total:    total,
	})

	return products, total, nil
}

func (s *ProductService) SearchProducts(query string, filter *types.ProductFilter) ([]*types.Product, int, error) {
	filter.Search = &query
	return s.ListProducts(filter)
}

func (s *ProductService) CreateProduct(req *types.CreateProductRequest) (*types.Product, error) {
	// Check if SKU already exists
	if req.SKU != nil && *req.SKU != "" {
		exists, err := s.productRepo.SKUExists(*req.SKU, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to check SKU: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("SKU already exists")
		}
	}

	// Create product
	product := &types.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		SKU:         req.SKU,
		Stock:       req.Stock,
		Category:    req.Category,
		Brand:       req.Brand,
		Status:      types.ProductStatusActive,
		Weight:      req.Weight,
		Dimensions:  req.Dimensions,
		Images:      req.Images,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.InvalidatePattern(ctx, "products:*")
	s.cache.Delete(ctx, s.cache.BuildCategoryKey(), s.cache.BuildBrandKey())

	return product, nil
}

func (s *ProductService) UpdateProduct(id int, req *types.UpdateProductRequest) (*types.Product, error) {
	// Get existing product
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Check SKU uniqueness if being changed
	if req.SKU != nil && *req.SKU != "" && (product.SKU == nil || *req.SKU != *product.SKU) {
		exists, err := s.productRepo.SKUExists(*req.SKU, &id)
		if err != nil {
			return nil, fmt.Errorf("failed to check SKU: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("SKU already exists")
		}
	}

	// Update fields if provided
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = req.Description
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.SKU != nil {
		product.SKU = req.SKU
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
	}
	if req.Category != nil {
		product.Category = req.Category
	}
	if req.Brand != nil {
		product.Brand = req.Brand
	}
	if req.Status != nil {
		product.Status = *req.Status
	}
	if req.Weight != nil {
		product.Weight = req.Weight
	}
	if req.Dimensions != nil {
		product.Dimensions = req.Dimensions
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.Delete(ctx, s.cache.BuildProductKey(id))
	s.cache.InvalidatePattern(ctx, "products:page:*")
	s.cache.Delete(ctx, s.cache.BuildCategoryKey(), s.cache.BuildBrandKey())

	return product, nil
}

func (s *ProductService) DeleteProduct(id int) error {
	// Check if product exists
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.productRepo.Delete(id); err != nil {
		return err
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.Delete(ctx, s.cache.BuildProductKey(id))
	s.cache.InvalidatePattern(ctx, "products:*")

	return nil
}

func (s *ProductService) UpdateStock(id int, quantity int) error {
	// Check if product exists
	_, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.productRepo.UpdateStock(id, quantity); err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.Delete(ctx, s.cache.BuildProductKey(id))
	s.cache.InvalidatePattern(ctx, "products:page:*")

	return nil
}

func (s *ProductService) AddProductImage(productID int, req *AddImageRequest) (*types.ProductImage, error) {
	// Check if product exists
	_, err := s.productRepo.GetByID(productID)
	if err != nil {
		return nil, err
	}

	image := &types.ProductImage{
		ProductID: productID,
		URL:       req.URL,
		AltText:   req.AltText,
		IsPrimary: req.IsPrimary,
	}

	if err := s.productRepo.AddProductImage(image); err != nil {
		return nil, fmt.Errorf("failed to add image: %w", err)
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.Delete(ctx, s.cache.BuildProductKey(productID))
	s.cache.InvalidatePattern(ctx, "products:page:*")

	return image, nil
}

func (s *ProductService) DeleteProductImage(productID, imageID int) error {
	if err := s.productRepo.DeleteProductImage(productID, imageID); err != nil {
		return err
	}

	// Invalidate cache
	ctx := context.Background()
	s.cache.Delete(ctx, s.cache.BuildProductKey(productID))
	s.cache.InvalidatePattern(ctx, "products:page:*")

	return nil
}

func (s *ProductService) GetCategories() ([]string, error) {
	ctx := context.Background()
	cacheKey := s.cache.BuildCategoryKey()

	// Try to get from cache
	var categories []string
	if err := s.cache.Get(ctx, cacheKey, &categories); err == nil {
		return categories, nil
	}

	// Get from database
	categories, err := s.productRepo.GetCategories()
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(ctx, cacheKey, categories)

	return categories, nil
}

func (s *ProductService) GetBrands() ([]string, error) {
	ctx := context.Background()
	cacheKey := s.cache.BuildBrandKey()

	// Try to get from cache
	var brands []string
	if err := s.cache.Get(ctx, cacheKey, &brands); err == nil {
		return brands, nil
	}

	// Get from database
	brands, err := s.productRepo.GetBrands()
	if err != nil {
		return nil, err
	}

	// Cache the result
	s.cache.Set(ctx, cacheKey, brands)

	return brands, nil
}

func (s *ProductService) GetProductsByIDs(ids []int) ([]*types.Product, error) {
	return s.productRepo.GetProductsByIDs(ids)
}

type AddImageRequest struct {
	URL       string  `json:"url" binding:"required"`
	AltText   *string `json:"alt_text,omitempty"`
	IsPrimary bool    `json:"is_primary"`
}

type UpdateStockRequest struct {
	Quantity int `json:"quantity" binding:"required"`
}