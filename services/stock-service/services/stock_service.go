package services

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/ecommerce/stock-service/kafka"
	"github.com/ecommerce/stock-service/models"
	"github.com/ecommerce/stock-service/repository"
)

type StockService struct {
	inventoryRepo *repository.InventoryRepository
	producer      *kafka.Producer
}

func NewStockService(inventoryRepo *repository.InventoryRepository) *StockService {
	return &StockService{
		inventoryRepo: inventoryRepo,
	}
}

func (s *StockService) SetProducer(producer *kafka.Producer) {
	s.producer = producer
}

func (s *StockService) GetStock(productID int) (*models.StockInfo, error) {
	inventory, err := s.inventoryRepo.GetByProductID(productID)
	if err != nil {
		return nil, err
	}

	return &models.StockInfo{
		ProductID:         inventory.ProductID,
		AvailableQuantity: inventory.AvailableQuantity,
		ReservedQuantity:  inventory.ReservedQuantity,
		TotalQuantity:     inventory.TotalQuantity,
		IsLowStock:        inventory.AvailableQuantity <= inventory.ReorderPoint,
	}, nil
}

func (s *StockService) GetBatchStock(productIDs []int) ([]*models.StockInfo, error) {
	inventories, err := s.inventoryRepo.GetByProductIDs(productIDs)
	if err != nil {
		return nil, err
	}

	// Create a map for existing inventories
	invMap := make(map[int]*models.Inventory)
	for _, inv := range inventories {
		invMap[inv.ProductID] = inv
	}

	// Build response including products without inventory
	var stockInfos []*models.StockInfo
	for _, productID := range productIDs {
		if inv, exists := invMap[productID]; exists {
			stockInfos = append(stockInfos, &models.StockInfo{
				ProductID:         inv.ProductID,
				AvailableQuantity: inv.AvailableQuantity,
				ReservedQuantity:  inv.ReservedQuantity,
				TotalQuantity:     inv.TotalQuantity,
				IsLowStock:        inv.AvailableQuantity <= inv.ReorderPoint,
			})
		} else {
			// Product without inventory record
			stockInfos = append(stockInfos, &models.StockInfo{
				ProductID:         productID,
				AvailableQuantity: 0,
				ReservedQuantity:  0,
				TotalQuantity:     0,
				IsLowStock:        true,
			})
		}
	}

	return stockInfos, nil
}

func (s *StockService) ReserveStock(req *models.ReserveStockRequest, userID *int) error {
	err := s.inventoryRepo.ReserveStock(req.ProductID, req.Quantity, req.OrderID, userID)
	if err != nil {
		return err
	}

	// Publish stock reserved event
	if s.producer != nil {
		event := map[string]interface{}{
			"event_type": "stock_reserved",
			"product_id": req.ProductID,
			"quantity":   req.Quantity,
			"order_id":   req.OrderID,
		}
		s.publishEvent("stock-events", event)
	}

	return nil
}

func (s *StockService) ReleaseStock(req *models.ReleaseStockRequest, userID *int) error {
	err := s.inventoryRepo.ReleaseStock(req.ProductID, req.Quantity, req.OrderID, userID)
	if err != nil {
		return err
	}

	// Publish stock released event
	if s.producer != nil {
		event := map[string]interface{}{
			"event_type": "stock_released",
			"product_id": req.ProductID,
			"quantity":   req.Quantity,
			"order_id":   req.OrderID,
		}
		s.publishEvent("stock-events", event)
	}

	return nil
}

func (s *StockService) AdjustStock(req *models.AdjustStockRequest, userID int) error {
	err := s.inventoryRepo.AdjustStock(req.ProductID, req.Quantity, req.Reason, userID)
	if err != nil {
		return err
	}

	// Check if low stock alert needed
	inventory, _ := s.inventoryRepo.GetByProductID(req.ProductID)
	if inventory != nil && inventory.AvailableQuantity <= inventory.ReorderPoint {
		s.publishLowStockAlert(inventory)
	}

	return nil
}

func (s *StockService) Restock(req *models.RestockRequest, userID int) error {
	notes := req.Notes
	if notes == "" {
		notes = "Manual restock"
	}

	err := s.inventoryRepo.Restock(req.ProductID, req.Quantity, notes, userID)
	if err != nil {
		return err
	}

	// Publish restock event
	if s.producer != nil {
		event := map[string]interface{}{
			"event_type": "product_restocked",
			"product_id": req.ProductID,
			"quantity":   req.Quantity,
			"notes":      notes,
		}
		s.publishEvent("stock-events", event)
	}

	return nil
}

func (s *StockService) UpdateReorderLevels(req *models.UpdateReorderLevelsRequest) error {
	return s.inventoryRepo.UpdateReorderLevels(req.ProductID, req.ReorderPoint, req.ReorderQuantity)
}

func (s *StockService) GetLowStockProducts() ([]*models.Inventory, error) {
	return s.inventoryRepo.GetLowStockProducts()
}

func (s *StockService) GetStockMovements(productID int, limit int) ([]*models.StockMovement, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.inventoryRepo.GetStockMovements(productID, limit)
}

// HandleOrderCreated processes order created events from Kafka
func (s *StockService) HandleOrderCreated(event map[string]interface{}) error {
	// Extract order details
	orderID, ok := event["order_id"].(string)
	if !ok {
		return fmt.Errorf("invalid order_id in event")
	}

	items, ok := event["items"].([]interface{})
	if !ok {
		return fmt.Errorf("invalid items in event")
	}

	// Reserve stock for each item
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		productID, _ := itemMap["product_id"].(float64)
		quantity, _ := itemMap["quantity"].(float64)

		if productID > 0 && quantity > 0 {
			req := &models.ReserveStockRequest{
				ProductID: int(productID),
				Quantity:  int(quantity),
				OrderID:   orderID,
			}

			if err := s.ReserveStock(req, nil); err != nil {
				log.Printf("Failed to reserve stock for product %d: %v", int(productID), err)
				// Continue with other items even if one fails
			}
		}
	}

	return nil
}

// HandleOrderCancelled processes order cancelled events from Kafka
func (s *StockService) HandleOrderCancelled(event map[string]interface{}) error {
	// Extract order details
	orderID, ok := event["order_id"].(string)
	if !ok {
		return fmt.Errorf("invalid order_id in event")
	}

	items, ok := event["items"].([]interface{})
	if !ok {
		return fmt.Errorf("invalid items in event")
	}

	// Release stock for each item
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		productID, _ := itemMap["product_id"].(float64)
		quantity, _ := itemMap["quantity"].(float64)

		if productID > 0 && quantity > 0 {
			req := &models.ReleaseStockRequest{
				ProductID: int(productID),
				Quantity:  int(quantity),
				OrderID:   orderID,
			}

			if err := s.ReleaseStock(req, nil); err != nil {
				log.Printf("Failed to release stock for product %d: %v", int(productID), err)
				// Continue with other items even if one fails
			}
		}
	}

	return nil
}

// HandleOrderCompleted processes order completed events from Kafka
func (s *StockService) HandleOrderCompleted(event map[string]interface{}) error {
	// Extract order details
	orderID, ok := event["order_id"].(string)
	if !ok {
		return fmt.Errorf("invalid order_id in event")
	}

	items, ok := event["items"].([]interface{})
	if !ok {
		return fmt.Errorf("invalid items in event")
	}

	// Confirm stock reservation for each item
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		productID, _ := itemMap["product_id"].(float64)
		quantity, _ := itemMap["quantity"].(float64)

		if productID > 0 && quantity > 0 {
			if err := s.inventoryRepo.ConfirmStockReservation(int(productID), int(quantity), orderID); err != nil {
				log.Printf("Failed to confirm stock for product %d: %v", int(productID), err)
				// Continue with other items even if one fails
			}
		}
	}

	return nil
}

func (s *StockService) publishEvent(topic string, event map[string]interface{}) {
	if s.producer == nil {
		return
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Printf("Failed to marshal event: %v", err)
		return
	}

	if err := s.producer.Produce(topic, string(data)); err != nil {
		log.Printf("Failed to publish event to %s: %v", topic, err)
	}
}

func (s *StockService) publishLowStockAlert(inventory *models.Inventory) {
	if s.producer != nil {
		event := map[string]interface{}{
			"event_type":         "low_stock_alert",
			"product_id":         inventory.ProductID,
			"available_quantity": inventory.AvailableQuantity,
			"reorder_point":      inventory.ReorderPoint,
			"reorder_quantity":   inventory.ReorderQuantity,
		}
		s.publishEvent("stock-alerts", event)
	}
}