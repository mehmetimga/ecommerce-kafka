package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/ecommerce/shared/types"
	"github.com/lib/pq"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) GetByID(id int) (*types.Product, error) {
	query := `
		SELECT id, name, description, price, sku, stock, category, brand, 
		       status, weight, dimensions, created_at, updated_at, deleted_at
		FROM products 
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	var product types.Product
	err := r.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.SKU,
		&product.Stock,
		&product.Category,
		&product.Brand,
		&product.Status,
		&product.Weight,
		&product.Dimensions,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product not found")
	}
	if err != nil {
		return nil, err
	}
	
	// Load images
	product.Images, err = r.GetProductImages(id)
	if err != nil {
		return nil, err
	}
	
	return &product, nil
}

func (r *ProductRepository) GetBySKU(sku string) (*types.Product, error) {
	query := `
		SELECT id, name, description, price, sku, stock, category, brand, 
		       status, weight, dimensions, created_at, updated_at, deleted_at
		FROM products 
		WHERE sku = $1 AND deleted_at IS NULL
	`
	
	var product types.Product
	err := r.db.QueryRow(query, sku).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.SKU,
		&product.Stock,
		&product.Category,
		&product.Brand,
		&product.Status,
		&product.Weight,
		&product.Dimensions,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product not found")
	}
	if err != nil {
		return nil, err
	}
	
	return &product, nil
}

func (r *ProductRepository) List(filter *types.ProductFilter) ([]*types.Product, int, error) {
	// Build query with filters
	query := `
		SELECT id, name, description, price, sku, stock, category, brand, 
		       status, weight, dimensions, created_at, updated_at, deleted_at
		FROM products 
		WHERE deleted_at IS NULL
	`
	countQuery := `SELECT COUNT(*) FROM products WHERE deleted_at IS NULL`
	
	var conditions []string
	var args []interface{}
	argCount := 1

	if filter.Category != nil && *filter.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argCount))
		args = append(args, *filter.Category)
		argCount++
	}

	if filter.Brand != nil && *filter.Brand != "" {
		conditions = append(conditions, fmt.Sprintf("brand = $%d", argCount))
		args = append(args, *filter.Brand)
		argCount++
	}

	if filter.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price >= $%d", argCount))
		args = append(args, *filter.MinPrice)
		argCount++
	}

	if filter.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price <= $%d", argCount))
		args = append(args, *filter.MaxPrice)
		argCount++
	}

	if filter.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
		argCount++
	}

	if filter.InStock != nil && *filter.InStock {
		conditions = append(conditions, "stock > 0")
	}

	if filter.Search != nil && *filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", argCount, argCount))
		args = append(args, "%"+*filter.Search+"%")
		argCount++
	}

	if len(conditions) > 0 {
		whereClause := " AND " + strings.Join(conditions, " AND ")
		query += whereClause
		countQuery += whereClause
	}

	// Get total count
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add sorting
	switch filter.SortBy {
	case "name":
		query += " ORDER BY name"
	case "price":
		query += " ORDER BY price"
	case "created_at":
		query += " ORDER BY created_at"
	case "stock":
		query += " ORDER BY stock"
	default:
		query += " ORDER BY id"
	}

	if filter.SortOrder == "desc" {
		query += " DESC"
	} else {
		query += " ASC"
	}

	// Add pagination
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)

	// Execute query
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []*types.Product
	for rows.Next() {
		var product types.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.SKU,
			&product.Stock,
			&product.Category,
			&product.Brand,
			&product.Status,
			&product.Weight,
			&product.Dimensions,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.DeletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		
		// Load images for each product
		product.Images, _ = r.GetProductImages(product.ID)
		products = append(products, &product)
	}

	return products, total, nil
}

func (r *ProductRepository) Create(product *types.Product) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO products (name, description, price, sku, stock, category, brand, status, weight, dimensions)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	
	err = tx.QueryRow(
		query,
		product.Name,
		product.Description,
		product.Price,
		product.SKU,
		product.Stock,
		product.Category,
		product.Brand,
		product.Status,
		product.Weight,
		product.Dimensions,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)
	
	if err != nil {
		return err
	}

	// Insert images if provided
	if len(product.Images) > 0 {
		for _, img := range product.Images {
			imgQuery := `
				INSERT INTO product_images (product_id, url, alt_text, is_primary)
				VALUES ($1, $2, $3, $4)
			`
			_, err = tx.Exec(imgQuery, product.ID, img.URL, img.AltText, img.IsPrimary)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (r *ProductRepository) Update(product *types.Product) error {
	query := `
		UPDATE products 
		SET name = $2, description = $3, price = $4, sku = $5, stock = $6,
		    category = $7, brand = $8, status = $9, weight = $10, dimensions = $11,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at
	`
	
	err := r.db.QueryRow(
		query,
		product.ID,
		product.Name,
		product.Description,
		product.Price,
		product.SKU,
		product.Stock,
		product.Category,
		product.Brand,
		product.Status,
		product.Weight,
		product.Dimensions,
	).Scan(&product.UpdatedAt)
	
	if err == sql.ErrNoRows {
		return fmt.Errorf("product not found")
	}
	
	return err
}

func (r *ProductRepository) UpdateStock(id int, quantity int) error {
	query := `
		UPDATE products 
		SET stock = stock + $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	result, err := r.db.Exec(query, id, quantity)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

func (r *ProductRepository) Delete(id int) error {
	query := `
		UPDATE products 
		SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND deleted_at IS NULL
	`
	
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

func (r *ProductRepository) GetProductImages(productID int) ([]types.ProductImage, error) {
	query := `
		SELECT id, product_id, url, alt_text, is_primary, created_at
		FROM product_images
		WHERE product_id = $1
		ORDER BY is_primary DESC, id ASC
	`
	
	rows, err := r.db.Query(query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []types.ProductImage
	for rows.Next() {
		var img types.ProductImage
		err := rows.Scan(&img.ID, &img.ProductID, &img.URL, &img.AltText, &img.IsPrimary, &img.CreatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, img)
	}

	return images, nil
}

func (r *ProductRepository) AddProductImage(image *types.ProductImage) error {
	query := `
		INSERT INTO product_images (product_id, url, alt_text, is_primary)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	
	return r.db.QueryRow(
		query,
		image.ProductID,
		image.URL,
		image.AltText,
		image.IsPrimary,
	).Scan(&image.ID, &image.CreatedAt)
}

func (r *ProductRepository) DeleteProductImage(productID, imageID int) error {
	query := `DELETE FROM product_images WHERE id = $1 AND product_id = $2`
	
	result, err := r.db.Exec(query, imageID, productID)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("image not found")
	}
	
	return nil
}

func (r *ProductRepository) GetCategories() ([]string, error) {
	query := `
		SELECT DISTINCT category 
		FROM products 
		WHERE category IS NOT NULL AND deleted_at IS NULL
		ORDER BY category
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category sql.NullString
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		if category.Valid {
			categories = append(categories, category.String)
		}
	}

	return categories, nil
}

func (r *ProductRepository) GetBrands() ([]string, error) {
	query := `
		SELECT DISTINCT brand 
		FROM products 
		WHERE brand IS NOT NULL AND deleted_at IS NULL
		ORDER BY brand
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var brands []string
	for rows.Next() {
		var brand sql.NullString
		if err := rows.Scan(&brand); err != nil {
			return nil, err
		}
		if brand.Valid {
			brands = append(brands, brand.String)
		}
	}

	return brands, nil
}

func (r *ProductRepository) SKUExists(sku string, excludeID *int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE sku = $1 AND deleted_at IS NULL`
	args := []interface{}{sku}
	
	if excludeID != nil {
		query += ` AND id != $2`
		args = append(args, *excludeID)
	}
	
	query += `)`
	
	var exists bool
	err := r.db.QueryRow(query, args...).Scan(&exists)
	return exists, err
}

func (r *ProductRepository) GetProductsByIDs(ids []int) ([]*types.Product, error) {
	query := `
		SELECT id, name, description, price, sku, stock, category, brand, 
		       status, weight, dimensions, created_at, updated_at, deleted_at
		FROM products 
		WHERE id = ANY($1) AND deleted_at IS NULL
	`
	
	rows, err := r.db.Query(query, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*types.Product
	for rows.Next() {
		var product types.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.SKU,
			&product.Stock,
			&product.Category,
			&product.Brand,
			&product.Status,
			&product.Weight,
			&product.Dimensions,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, &product)
	}

	return products, nil
}