package models

import "time"

type Inventory struct {
	ID               int       `json:"id" db:"id"`
	ProductID        int       `json:"product_id" db:"product_id"`
	AvailableQuantity int      `json:"available_quantity" db:"available_quantity"`
	ReservedQuantity int       `json:"reserved_quantity" db:"reserved_quantity"`
	TotalQuantity    int       `json:"total_quantity" db:"total_quantity"`
	ReorderPoint     int       `json:"reorder_point" db:"reorder_point"`
	ReorderQuantity  int       `json:"reorder_quantity" db:"reorder_quantity"`
	LastRestockDate  *time.Time `json:"last_restock_date,omitempty" db:"last_restock_date"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

type StockMovement struct {
	ID            int       `json:"id" db:"id"`
	ProductID     int       `json:"product_id" db:"product_id"`
	MovementType  string    `json:"movement_type" db:"movement_type"`
	Quantity      int       `json:"quantity" db:"quantity"`
	ReferenceType *string   `json:"reference_type,omitempty" db:"reference_type"`
	ReferenceID   *string   `json:"reference_id,omitempty" db:"reference_id"`
	Notes         *string   `json:"notes,omitempty" db:"notes"`
	CreatedBy     *int      `json:"created_by,omitempty" db:"created_by"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

const (
	MovementTypeIn        = "in"
	MovementTypeOut       = "out"
	MovementTypeReserved  = "reserved"
	MovementTypeCancelled = "cancelled"
	MovementTypeAdjustment = "adjustment"

	ReferenceTypeOrder      = "order"
	ReferenceTypeReturn     = "return"
	ReferenceTypeAdjustment = "adjustment"
	ReferenceTypeRestock    = "restock"
)

type ReserveStockRequest struct {
	ProductID   int    `json:"product_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	OrderID     string `json:"order_id" binding:"required"`
}

type ReleaseStockRequest struct {
	ProductID   int    `json:"product_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	OrderID     string `json:"order_id" binding:"required"`
}

type AdjustStockRequest struct {
	ProductID int    `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required"`
	Reason    string `json:"reason" binding:"required"`
}

type RestockRequest struct {
	ProductID int    `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
	Notes     string `json:"notes,omitempty"`
}

type UpdateReorderLevelsRequest struct {
	ProductID       int `json:"product_id" binding:"required"`
	ReorderPoint    int `json:"reorder_point" binding:"required,min=0"`
	ReorderQuantity int `json:"reorder_quantity" binding:"required,min=1"`
}

type BatchStockRequest struct {
	ProductIDs []int `json:"product_ids" binding:"required"`
}

type StockInfo struct {
	ProductID        int  `json:"product_id"`
	AvailableQuantity int `json:"available_quantity"`
	ReservedQuantity  int `json:"reserved_quantity"`
	TotalQuantity     int `json:"total_quantity"`
	IsLowStock        bool `json:"is_low_stock"`
}