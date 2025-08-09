use crate::error::OrderError;
use crate::models::*;
use bigdecimal::BigDecimal;
use chrono::Utc;
use sqlx::{PgPool, Row};

pub struct OrderRepository {
    pool: PgPool,
}

impl OrderRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    pub async fn create_order(&self, order: &Order) -> Result<Order, OrderError> {
        let order = sqlx::query_as::<_, Order>(
            r#"
            INSERT INTO orders (user_id, order_number, total_price, subtotal, tax_amount,
                              shipping_cost, discount_amount, status, payment_status,
                              payment_method, shipping_address, billing_address, notes)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
            RETURNING *
            "#,
        )
        .bind(&order.user_id)
        .bind(&order.order_number)
        .bind(&order.total_price)
        .bind(&order.subtotal)
        .bind(&order.tax_amount)
        .bind(&order.shipping_cost)
        .bind(&order.discount_amount)
        .bind(&order.status)
        .bind(&order.payment_status)
        .bind(&order.payment_method)
        .bind(&order.shipping_address)
        .bind(&order.billing_address)
        .bind(&order.notes)
        .fetch_one(&self.pool)
        .await?;

        Ok(order)
    }

    pub async fn create_order_items(&self, items: &[OrderItem]) -> Result<Vec<OrderItem>, OrderError> {
        let mut created_items = Vec::new();

        for item in items {
            let created_item = sqlx::query_as::<_, OrderItem>(
                r#"
                INSERT INTO order_items (order_id, product_id, product_name, product_sku,
                                        quantity, unit_price, total_price, discount_amount)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
                RETURNING *
                "#,
            )
            .bind(&item.order_id)
            .bind(&item.product_id)
            .bind(&item.product_name)
            .bind(&item.product_sku)
            .bind(&item.quantity)
            .bind(&item.unit_price)
            .bind(&item.total_price)
            .bind(&item.discount_amount)
            .fetch_one(&self.pool)
            .await?;

            created_items.push(created_item);
        }

        Ok(created_items)
    }

    pub async fn get_order_by_id(&self, id: i32) -> Result<Order, OrderError> {
        let order = sqlx::query_as::<_, Order>(
            "SELECT * FROM orders WHERE id = $1"
        )
        .bind(id)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(OrderError::NotFound(format!("Order {} not found", id)))?;

        Ok(order)
    }

    pub async fn get_order_items(&self, order_id: i32) -> Result<Vec<OrderItem>, OrderError> {
        let items = sqlx::query_as::<_, OrderItem>(
            "SELECT * FROM order_items WHERE order_id = $1 ORDER BY id"
        )
        .bind(order_id)
        .fetch_all(&self.pool)
        .await?;

        Ok(items)
    }

    pub async fn list_orders(&self, filter: &OrderFilter) -> Result<(Vec<Order>, i64), OrderError> {
        let mut query = String::from("SELECT * FROM orders WHERE 1=1");
        let mut count_query = String::from("SELECT COUNT(*) FROM orders WHERE 1=1");
        let mut params: Vec<String> = Vec::new();

        if let Some(user_id) = filter.user_id {
            let param = format!(" AND user_id = {}", user_id);
            query.push_str(&param);
            count_query.push_str(&param);
        }

        if let Some(ref status) = filter.status {
            let param = format!(" AND status = '{:?}'", status);
            query.push_str(&param);
            count_query.push_str(&param);
        }

        if let Some(ref payment_status) = filter.payment_status {
            let param = format!(" AND payment_status = '{:?}'", payment_status);
            query.push_str(&param);
            count_query.push_str(&param);
        }

        if let Some(from_date) = filter.from_date {
            let param = format!(" AND created_at >= '{}'", from_date);
            query.push_str(&param);
            count_query.push_str(&param);
        }

        if let Some(to_date) = filter.to_date {
            let param = format!(" AND created_at <= '{}'", to_date);
            query.push_str(&param);
            count_query.push_str(&param);
        }

        // Get total count
        let count: i64 = sqlx::query(&count_query)
            .fetch_one(&self.pool)
            .await?
            .get(0);

        // Add pagination
        let page = filter.page.unwrap_or(1);
        let limit = filter.limit.unwrap_or(20);
        let offset = (page - 1) * limit;
        
        query.push_str(&format!(" ORDER BY created_at DESC LIMIT {} OFFSET {}", limit, offset));

        let orders = sqlx::query_as::<_, Order>(&query)
            .fetch_all(&self.pool)
            .await?;

        Ok((orders, count))
    }

    pub async fn update_order(&self, id: i32, order: &Order) -> Result<Order, OrderError> {
        let updated = sqlx::query_as::<_, Order>(
            r#"
            UPDATE orders 
            SET status = $2, payment_status = $3, notes = $4, updated_at = $5
            WHERE id = $1
            RETURNING *
            "#,
        )
        .bind(id)
        .bind(&order.status)
        .bind(&order.payment_status)
        .bind(&order.notes)
        .bind(Utc::now())
        .fetch_optional(&self.pool)
        .await?
        .ok_or(OrderError::NotFound(format!("Order {} not found", id)))?;

        Ok(updated)
    }

    pub async fn update_order_status(&self, id: i32, status: OrderStatus) -> Result<Order, OrderError> {
        let mut completed_at = None;
        let mut cancelled_at = None;

        match status {
            OrderStatus::Delivered => completed_at = Some(Utc::now()),
            OrderStatus::Cancelled => cancelled_at = Some(Utc::now()),
            _ => {}
        }

        let updated = sqlx::query_as::<_, Order>(
            r#"
            UPDATE orders 
            SET status = $2, updated_at = $3, completed_at = $4, cancelled_at = $5
            WHERE id = $1
            RETURNING *
            "#,
        )
        .bind(id)
        .bind(&status)
        .bind(Utc::now())
        .bind(completed_at)
        .bind(cancelled_at)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(OrderError::NotFound(format!("Order {} not found", id)))?;

        Ok(updated)
    }

    pub async fn get_user_orders(&self, user_id: i32) -> Result<Vec<Order>, OrderError> {
        let orders = sqlx::query_as::<_, Order>(
            "SELECT * FROM orders WHERE user_id = $1 ORDER BY created_at DESC"
        )
        .bind(user_id)
        .fetch_all(&self.pool)
        .await?;

        Ok(orders)
    }
}