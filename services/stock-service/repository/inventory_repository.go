package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/ecommerce/stock-service/models"
	"github.com/lib/pq"
)

type InventoryRepository struct {
	db *sql.DB
}

func NewInventoryRepository(db *sql.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetByProductID(productID int) (*models.Inventory, error) {
	query := `
		SELECT id, product_id, available_quantity, reserved_quantity, total_quantity,
		       reorder_point, reorder_quantity, last_restock_date, created_at, updated_at
		FROM inventory 
		WHERE product_id = $1
	`
	
	var inv models.Inventory
	err := r.db.QueryRow(query, productID).Scan(
		&inv.ID,
		&inv.ProductID,
		&inv.AvailableQuantity,
		&inv.ReservedQuantity,
		&inv.TotalQuantity,
		&inv.ReorderPoint,
		&inv.ReorderQuantity,
		&inv.LastRestockDate,
		&inv.CreatedAt,
		&inv.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		// Create default inventory for new product
		return r.CreateDefault(productID)
	}
	if err != nil {
		return nil, err
	}
	
	return &inv, nil
}

func (r *InventoryRepository) GetByProductIDs(productIDs []int) ([]*models.Inventory, error) {
	query := `
		SELECT id, product_id, available_quantity, reserved_quantity, total_quantity,
		       reorder_point, reorder_quantity, last_restock_date, created_at, updated_at
		FROM inventory 
		WHERE product_id = ANY($1)
	`
	
	rows, err := r.db.Query(query, pq.Array(productIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventories []*models.Inventory
	for rows.Next() {
		var inv models.Inventory
		err := rows.Scan(
			&inv.ID,
			&inv.ProductID,
			&inv.AvailableQuantity,
			&inv.ReservedQuantity,
			&inv.TotalQuantity,
			&inv.ReorderPoint,
			&inv.ReorderQuantity,
			&inv.LastRestockDate,
			&inv.CreatedAt,
			&inv.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		inventories = append(inventories, &inv)
	}

	return inventories, nil
}

func (r *InventoryRepository) CreateDefault(productID int) (*models.Inventory, error) {
	inv := &models.Inventory{
		ProductID:         productID,
		AvailableQuantity: 0,
		ReservedQuantity:  0,
		TotalQuantity:     0,
		ReorderPoint:      10,
		ReorderQuantity:   50,
	}

	query := `
		INSERT INTO inventory (product_id, available_quantity, reserved_quantity, total_quantity,
		                      reorder_point, reorder_quantity)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.QueryRow(
		query,
		inv.ProductID,
		inv.AvailableQuantity,
		inv.ReservedQuantity,
		inv.TotalQuantity,
		inv.ReorderPoint,
		inv.ReorderQuantity,
	).Scan(&inv.ID, &inv.CreatedAt, &inv.UpdatedAt)
	
	return inv, err
}

func (r *InventoryRepository) ReserveStock(productID int, quantity int, orderID string, userID *int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock inventory row for update
	query := `
		SELECT available_quantity, reserved_quantity 
		FROM inventory 
		WHERE product_id = $1 
		FOR UPDATE
	`
	
	var available, reserved int
	err = tx.QueryRow(query, productID).Scan(&available, &reserved)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("inventory not found for product %d", productID)
		}
		return err
	}

	if available < quantity {
		return fmt.Errorf("insufficient stock: available=%d, requested=%d", available, quantity)
	}

	// Update inventory
	updateQuery := `
		UPDATE inventory 
		SET available_quantity = available_quantity - $2,
		    reserved_quantity = reserved_quantity + $2,
		    updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1
	`
	
	_, err = tx.Exec(updateQuery, productID, quantity)
	if err != nil {
		return err
	}

	// Record movement
	movementQuery := `
		INSERT INTO stock_movements (product_id, movement_type, quantity, reference_type, reference_id, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err = tx.Exec(movementQuery, productID, models.MovementTypeReserved, quantity, models.ReferenceTypeOrder, orderID, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *InventoryRepository) ReleaseStock(productID int, quantity int, orderID string, userID *int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock inventory row for update
	query := `
		SELECT reserved_quantity 
		FROM inventory 
		WHERE product_id = $1 
		FOR UPDATE
	`
	
	var reserved int
	err = tx.QueryRow(query, productID).Scan(&reserved)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("inventory not found for product %d", productID)
		}
		return err
	}

	if reserved < quantity {
		return fmt.Errorf("insufficient reserved stock: reserved=%d, requested=%d", reserved, quantity)
	}

	// Update inventory
	updateQuery := `
		UPDATE inventory 
		SET available_quantity = available_quantity + $2,
		    reserved_quantity = reserved_quantity - $2,
		    updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1
	`
	
	_, err = tx.Exec(updateQuery, productID, quantity)
	if err != nil {
		return err
	}

	// Record movement
	movementQuery := `
		INSERT INTO stock_movements (product_id, movement_type, quantity, reference_type, reference_id, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err = tx.Exec(movementQuery, productID, models.MovementTypeCancelled, quantity, models.ReferenceTypeOrder, orderID, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *InventoryRepository) AdjustStock(productID int, quantity int, reason string, userID int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update inventory
	updateQuery := `
		UPDATE inventory 
		SET available_quantity = available_quantity + $2,
		    total_quantity = total_quantity + $2,
		    updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1
	`
	
	result, err := tx.Exec(updateQuery, productID, quantity)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory not found for product %d", productID)
	}

	// Record movement
	movementType := models.MovementTypeIn
	if quantity < 0 {
		movementType = models.MovementTypeOut
		quantity = -quantity
	}

	movementQuery := `
		INSERT INTO stock_movements (product_id, movement_type, quantity, reference_type, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err = tx.Exec(movementQuery, productID, movementType, quantity, models.ReferenceTypeAdjustment, reason, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *InventoryRepository) Restock(productID int, quantity int, notes string, userID int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	
	// Update inventory
	updateQuery := `
		UPDATE inventory 
		SET available_quantity = available_quantity + $2,
		    total_quantity = total_quantity + $2,
		    last_restock_date = $3,
		    updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1
	`
	
	result, err := tx.Exec(updateQuery, productID, quantity, now)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory not found for product %d", productID)
	}

	// Record movement
	movementQuery := `
		INSERT INTO stock_movements (product_id, movement_type, quantity, reference_type, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	
	_, err = tx.Exec(movementQuery, productID, models.MovementTypeIn, quantity, models.ReferenceTypeRestock, notes, userID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *InventoryRepository) UpdateReorderLevels(productID, reorderPoint, reorderQuantity int) error {
	query := `
		UPDATE inventory 
		SET reorder_point = $2, reorder_quantity = $3, updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1
	`
	
	result, err := r.db.Exec(query, productID, reorderPoint, reorderQuantity)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("inventory not found for product %d", productID)
	}

	return nil
}

func (r *InventoryRepository) GetLowStockProducts() ([]*models.Inventory, error) {
	query := `
		SELECT id, product_id, available_quantity, reserved_quantity, total_quantity,
		       reorder_point, reorder_quantity, last_restock_date, created_at, updated_at
		FROM inventory 
		WHERE available_quantity <= reorder_point
		ORDER BY available_quantity ASC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventories []*models.Inventory
	for rows.Next() {
		var inv models.Inventory
		err := rows.Scan(
			&inv.ID,
			&inv.ProductID,
			&inv.AvailableQuantity,
			&inv.ReservedQuantity,
			&inv.TotalQuantity,
			&inv.ReorderPoint,
			&inv.ReorderQuantity,
			&inv.LastRestockDate,
			&inv.CreatedAt,
			&inv.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		inventories = append(inventories, &inv)
	}

	return inventories, nil
}

func (r *InventoryRepository) GetStockMovements(productID int, limit int) ([]*models.StockMovement, error) {
	query := `
		SELECT id, product_id, movement_type, quantity, reference_type, reference_id, 
		       notes, created_by, created_at
		FROM stock_movements 
		WHERE product_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	
	rows, err := r.db.Query(query, productID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []*models.StockMovement
	for rows.Next() {
		var mov models.StockMovement
		err := rows.Scan(
			&mov.ID,
			&mov.ProductID,
			&mov.MovementType,
			&mov.Quantity,
			&mov.ReferenceType,
			&mov.ReferenceID,
			&mov.Notes,
			&mov.CreatedBy,
			&mov.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		movements = append(movements, &mov)
	}

	return movements, nil
}

func (r *InventoryRepository) ConfirmStockReservation(productID int, quantity int, orderID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update inventory - move from reserved to sold
	updateQuery := `
		UPDATE inventory 
		SET reserved_quantity = reserved_quantity - $2,
		    total_quantity = total_quantity - $2,
		    updated_at = CURRENT_TIMESTAMP
		WHERE product_id = $1 AND reserved_quantity >= $2
	`
	
	result, err := tx.Exec(updateQuery, productID, quantity)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("insufficient reserved stock for product %d", productID)
	}

	// Record movement
	movementQuery := `
		INSERT INTO stock_movements (product_id, movement_type, quantity, reference_type, reference_id)
		VALUES ($1, $2, $3, $4, $5)
	`
	
	_, err = tx.Exec(movementQuery, productID, models.MovementTypeOut, quantity, models.ReferenceTypeOrder, orderID)
	if err != nil {
		return err
	}

	return tx.Commit()
}