package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type ProductStatus string

const (
	ProductStatusActive   ProductStatus = "active"
	ProductStatusInactive ProductStatus = "inactive"
	ProductStatusDraft    ProductStatus = "draft"
)

type Dimensions struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Unit   string  `json:"unit"`
}

func (d Dimensions) Value() (driver.Value, error) {
	return json.Marshal(d)
}

func (d *Dimensions) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, d)
}

type Product struct {
	ID          int            `json:"id" db:"id"`
	Name        string         `json:"name" db:"name"`
	Description *string        `json:"description,omitempty" db:"description"`
	Price       float64        `json:"price" db:"price"`
	SKU         *string        `json:"sku,omitempty" db:"sku"`
	Stock       int            `json:"stock" db:"stock"`
	Category    *string        `json:"category,omitempty" db:"category"`
	Brand       *string        `json:"brand,omitempty" db:"brand"`
	Status      ProductStatus  `json:"status" db:"status"`
	Weight      *float64       `json:"weight,omitempty" db:"weight"`
	Dimensions  *Dimensions    `json:"dimensions,omitempty" db:"dimensions"`
	Images      []ProductImage `json:"images,omitempty"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty" db:"deleted_at"`
}

type ProductImage struct {
	ID        int       `json:"id" db:"id"`
	ProductID int       `json:"product_id" db:"product_id"`
	URL       string    `json:"url" db:"url"`
	AltText   *string   `json:"alt_text,omitempty" db:"alt_text"`
	IsPrimary bool      `json:"is_primary" db:"is_primary"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateProductRequest struct {
	Name        string         `json:"name" validate:"required"`
	Description *string        `json:"description,omitempty"`
	Price       float64        `json:"price" validate:"required,min=0"`
	SKU         *string        `json:"sku,omitempty"`
	Stock       int            `json:"stock" validate:"min=0"`
	Category    *string        `json:"category,omitempty"`
	Brand       *string        `json:"brand,omitempty"`
	Weight      *float64       `json:"weight,omitempty"`
	Dimensions  *Dimensions    `json:"dimensions,omitempty"`
	Images      []ProductImage `json:"images,omitempty"`
}

type UpdateProductRequest struct {
	Name        *string        `json:"name,omitempty"`
	Description *string        `json:"description,omitempty"`
	Price       *float64       `json:"price,omitempty" validate:"omitempty,min=0"`
	SKU         *string        `json:"sku,omitempty"`
	Stock       *int           `json:"stock,omitempty" validate:"omitempty,min=0"`
	Category    *string        `json:"category,omitempty"`
	Brand       *string        `json:"brand,omitempty"`
	Status      *ProductStatus `json:"status,omitempty"`
	Weight      *float64       `json:"weight,omitempty"`
	Dimensions  *Dimensions    `json:"dimensions,omitempty"`
}

type ProductFilter struct {
	Category  *string        `json:"category,omitempty"`
	Brand     *string        `json:"brand,omitempty"`
	MinPrice  *float64       `json:"min_price,omitempty"`
	MaxPrice  *float64       `json:"max_price,omitempty"`
	Status    *ProductStatus `json:"status,omitempty"`
	InStock   *bool          `json:"in_stock,omitempty"`
	Search    *string        `json:"search,omitempty"`
	Page      int            `json:"page"`
	Limit     int            `json:"limit"`
	SortBy    string         `json:"sort_by"`
	SortOrder string         `json:"sort_order"`
}