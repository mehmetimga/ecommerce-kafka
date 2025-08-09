use crate::error::OrderError;
use crate::kafka::KafkaProducer;
use crate::models::*;
use crate::repository::OrderRepository;
use bigdecimal::BigDecimal;
use chrono::Utc;
use reqwest;
use serde_json::json;
use std::sync::Arc;
use tokio::sync::RwLock;

pub struct OrderService {
    repository: Arc<OrderRepository>,
    kafka_producer: Arc<RwLock<KafkaProducer>>,
}

impl OrderService {
    pub fn new(repository: Arc<OrderRepository>, kafka_producer: Arc<RwLock<KafkaProducer>>) -> Self {
        Self {
            repository,
            kafka_producer,
        }
    }

    pub async fn create_order(&self, request: CreateOrderRequest) -> Result<OrderResponse, OrderError> {
        // Fetch product information
        let product_infos = self.fetch_product_info(&request.items).await?;
        
        // Check stock availability
        self.check_stock_availability(&request.items).await?;

        // Create order
        let mut order = Order {
            id: 0,
            user_id: request.user_id,
            order_number: Order::generate_order_number(),
            total_price: BigDecimal::from(0),
            subtotal: BigDecimal::from(0),
            tax_amount: BigDecimal::from(0),
            shipping_cost: BigDecimal::from(10), // Fixed shipping cost
            discount_amount: BigDecimal::from(0),
            status: OrderStatus::Pending,
            payment_status: PaymentStatus::Pending,
            payment_method: Some(request.payment_method),
            shipping_address: serde_json::to_value(&request.shipping_address)?,
            billing_address: serde_json::to_value(&request.billing_address)?,
            notes: request.notes,
            created_at: Utc::now(),
            updated_at: Utc::now(),
            completed_at: None,
            cancelled_at: None,
        };

        // Create order items
        let mut order_items = Vec::new();
        for (item_req, product_info) in request.items.iter().zip(product_infos.iter()) {
            let unit_price = BigDecimal::from(product_info.price as i64);
            let total_price = &unit_price * BigDecimal::from(item_req.quantity);
            
            order_items.push(OrderItem {
                id: 0,
                order_id: 0,
                product_id: item_req.product_id,
                product_name: product_info.name.clone(),
                product_sku: product_info.sku.clone(),
                quantity: item_req.quantity,
                unit_price,
                total_price,
                discount_amount: BigDecimal::from(0),
                created_at: Utc::now(),
            });
        }

        // Calculate totals
        order.calculate_totals(&order_items);

        // Save to database
        let created_order = self.repository.create_order(&order).await?;
        
        // Update order_id in items and save
        for item in &mut order_items {
            item.order_id = created_order.id;
        }
        let created_items = self.repository.create_order_items(&order_items).await?;

        // Reserve stock
        self.reserve_stock(&created_order, &created_items).await?;

        // Publish order created event
        self.publish_order_event("order_created", &created_order, &created_items).await?;

        Ok(OrderResponse {
            order: created_order,
            items: created_items,
        })
    }

    pub async fn get_order(&self, id: i32) -> Result<OrderResponse, OrderError> {
        let order = self.repository.get_order_by_id(id).await?;
        let items = self.repository.get_order_items(id).await?;

        Ok(OrderResponse { order, items })
    }

    pub async fn list_orders(&self, filter: OrderFilter) -> Result<OrderListResponse, OrderError> {
        let (orders, total) = self.repository.list_orders(&filter).await?;
        
        let mut order_responses = Vec::new();
        for order in orders {
            let items = self.repository.get_order_items(order.id).await?;
            order_responses.push(OrderResponse { order, items });
        }

        Ok(OrderListResponse {
            orders: order_responses,
            total,
            page: filter.page.unwrap_or(1),
            limit: filter.limit.unwrap_or(20),
        })
    }

    pub async fn update_order(&self, id: i32, request: UpdateOrderRequest) -> Result<OrderResponse, OrderError> {
        let mut order = self.repository.get_order_by_id(id).await?;

        if let Some(status) = request.status {
            order.status = status;
        }
        if let Some(payment_status) = request.payment_status {
            order.payment_status = payment_status;
        }
        if let Some(notes) = request.notes {
            order.notes = Some(notes);
        }

        let updated_order = self.repository.update_order(id, &order).await?;
        let items = self.repository.get_order_items(id).await?;

        Ok(OrderResponse {
            order: updated_order,
            items,
        })
    }

    pub async fn update_order_status(&self, id: i32, status: OrderStatus) -> Result<OrderResponse, OrderError> {
        let updated_order = self.repository.update_order_status(id, status.clone()).await?;
        let items = self.repository.get_order_items(id).await?;

        // Publish status update event
        let event_type = match status {
            OrderStatus::Processing => "order_processing",
            OrderStatus::Shipped => "order_shipped",
            OrderStatus::Delivered => "order_completed",
            OrderStatus::Cancelled => "order_cancelled",
            _ => "order_updated",
        };

        self.publish_order_event(event_type, &updated_order, &items).await?;

        Ok(OrderResponse {
            order: updated_order,
            items,
        })
    }

    pub async fn cancel_order(&self, id: i32) -> Result<OrderResponse, OrderError> {
        let order = self.repository.get_order_by_id(id).await?;
        
        // Check if order can be cancelled
        if order.status == OrderStatus::Delivered || order.status == OrderStatus::Cancelled {
            return Err(OrderError::BadRequest(
                format!("Order cannot be cancelled in {} status", 
                    serde_json::to_string(&order.status).unwrap())
            ));
        }

        let updated_order = self.repository.update_order_status(id, OrderStatus::Cancelled).await?;
        let items = self.repository.get_order_items(id).await?;

        // Release stock reservation
        self.release_stock(&updated_order, &items).await?;

        // Publish cancellation event
        self.publish_order_event("order_cancelled", &updated_order, &items).await?;

        Ok(OrderResponse {
            order: updated_order,
            items,
        })
    }

    pub async fn get_user_orders(&self, user_id: i32) -> Result<Vec<OrderResponse>, OrderError> {
        let orders = self.repository.get_user_orders(user_id).await?;
        
        let mut order_responses = Vec::new();
        for order in orders {
            let items = self.repository.get_order_items(order.id).await?;
            order_responses.push(OrderResponse { order, items });
        }

        Ok(order_responses)
    }

    // Helper methods
    async fn fetch_product_info(&self, items: &[OrderItemRequest]) -> Result<Vec<ProductInfo>, OrderError> {
        // In production, this would call the products service
        // For now, return mock data
        let mut product_infos = Vec::new();
        for item in items {
            product_infos.push(ProductInfo {
                id: item.product_id,
                name: format!("Product {}", item.product_id),
                price: 29.99,
                sku: Some(format!("SKU-{}", item.product_id)),
                stock: 100,
            });
        }
        Ok(product_infos)
    }

    async fn check_stock_availability(&self, items: &[OrderItemRequest]) -> Result<(), OrderError> {
        // In production, this would call the stock service
        // For now, assume stock is available
        Ok(())
    }

    async fn reserve_stock(&self, order: &Order, items: &[OrderItem]) -> Result<(), OrderError> {
        // In production, this would call the stock service to reserve stock
        Ok(())
    }

    async fn release_stock(&self, order: &Order, items: &[OrderItem]) -> Result<(), OrderError> {
        // In production, this would call the stock service to release stock
        Ok(())
    }

    async fn publish_order_event(
        &self,
        event_type: &str,
        order: &Order,
        items: &[OrderItem],
    ) -> Result<(), OrderError> {
        let event = json!({
            "event_type": event_type,
            "order_id": order.order_number,
            "user_id": order.user_id,
            "status": order.status,
            "total_price": order.total_price.to_string(),
            "items": items.iter().map(|item| {
                json!({
                    "product_id": item.product_id,
                    "quantity": item.quantity,
                    "price": item.unit_price.to_string()
                })
            }).collect::<Vec<_>>(),
            "timestamp": Utc::now()
        });

        let producer = self.kafka_producer.write().await;
        producer.send_message("order-events", &serde_json::to_string(&event)?).await?;

        Ok(())
    }
}