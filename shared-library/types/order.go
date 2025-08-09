package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type OrderStatus string
type PaymentStatus string
type PaymentMethod string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"

	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"

	PaymentMethodCard   PaymentMethod = "card"
	PaymentMethodPaypal PaymentMethod = "paypal"
	PaymentMethodCash   PaymentMethod = "cash"
)

type Address struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code"`
	Phone      string `json:"phone,omitempty"`
}

func (a Address) Value() (driver.Value, error) {
	return json.Marshal(a)
}

func (a *Address) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(b, a)
}

type Order struct {
	ID              int           `json:"id" db:"id"`
	UserID          int           `json:"user_id" db:"user_id"`
	OrderNumber     string        `json:"order_number" db:"order_number"`
	TotalPrice      float64       `json:"total_price" db:"total_price"`
	Subtotal        float64       `json:"subtotal" db:"subtotal"`
	TaxAmount       float64       `json:"tax_amount" db:"tax_amount"`
	ShippingCost    float64       `json:"shipping_cost" db:"shipping_cost"`
	DiscountAmount  float64       `json:"discount_amount" db:"discount_amount"`
	Status          OrderStatus   `json:"status" db:"status"`
	PaymentStatus   PaymentStatus `json:"payment_status" db:"payment_status"`
	PaymentMethod   *PaymentMethod `json:"payment_method,omitempty" db:"payment_method"`
	ShippingAddress Address       `json:"shipping_address" db:"shipping_address"`
	BillingAddress  Address       `json:"billing_address" db:"billing_address"`
	Notes           *string       `json:"notes,omitempty" db:"notes"`
	Items           []OrderItem   `json:"items,omitempty"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
	CompletedAt     *time.Time    `json:"completed_at,omitempty" db:"completed_at"`
	CancelledAt     *time.Time    `json:"cancelled_at,omitempty" db:"cancelled_at"`
}

type OrderItem struct {
	ID             int     `json:"id" db:"id"`
	OrderID        int     `json:"order_id" db:"order_id"`
	ProductID      int     `json:"product_id" db:"product_id"`
	ProductName    string  `json:"product_name" db:"product_name"`
	ProductSKU     *string `json:"product_sku,omitempty" db:"product_sku"`
	Quantity       int     `json:"quantity" db:"quantity"`
	UnitPrice      float64 `json:"unit_price" db:"unit_price"`
	TotalPrice     float64 `json:"total_price" db:"total_price"`
	DiscountAmount float64 `json:"discount_amount" db:"discount_amount"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type CreateOrderRequest struct {
	UserID          int           `json:"user_id" validate:"required"`
	Items           []OrderItemRequest `json:"items" validate:"required,min=1"`
	ShippingAddress Address       `json:"shipping_address" validate:"required"`
	BillingAddress  Address       `json:"billing_address" validate:"required"`
	PaymentMethod   PaymentMethod `json:"payment_method" validate:"required"`
	Notes           *string       `json:"notes,omitempty"`
}

type OrderItemRequest struct {
	ProductID int `json:"product_id" validate:"required"`
	Quantity  int `json:"quantity" validate:"required,min=1"`
}

type UpdateOrderStatusRequest struct {
	Status        *OrderStatus   `json:"status,omitempty"`
	PaymentStatus *PaymentStatus `json:"payment_status,omitempty"`
}