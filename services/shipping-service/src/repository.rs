use crate::error::ShippingError;
use crate::models::*;
use chrono::Utc;
use sqlx::PgPool;

pub struct ShippingRepository {
    pool: PgPool,
}

impl ShippingRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    pub async fn create_shipment(&self, shipment: &Shipment) -> Result<Shipment, ShippingError> {
        let shipment = sqlx::query_as::<_, Shipment>(
            r#"
            INSERT INTO shipments (order_id, tracking_number, carrier, service_type, status,
                                  estimated_delivery, shipping_address, shipping_cost, weight, dimensions)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
            RETURNING *
            "#,
        )
        .bind(&shipment.order_id)
        .bind(&shipment.tracking_number)
        .bind(&shipment.carrier)
        .bind(&shipment.service_type)
        .bind(&shipment.status)
        .bind(&shipment.estimated_delivery)
        .bind(&shipment.shipping_address)
        .bind(&shipment.shipping_cost)
        .bind(&shipment.weight)
        .bind(&shipment.dimensions)
        .fetch_one(&self.pool)
        .await?;

        Ok(shipment)
    }

    pub async fn get_shipment_by_id(&self, id: i32) -> Result<Shipment, ShippingError> {
        let shipment = sqlx::query_as::<_, Shipment>(
            "SELECT * FROM shipments WHERE id = $1"
        )
        .bind(id)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(ShippingError::NotFound(format!("Shipment {} not found", id)))?;

        Ok(shipment)
    }

    pub async fn get_shipment_by_order(&self, order_id: i32) -> Result<Shipment, ShippingError> {
        let shipment = sqlx::query_as::<_, Shipment>(
            "SELECT * FROM shipments WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1"
        )
        .bind(order_id)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(ShippingError::NotFound(format!("Shipment for order {} not found", order_id)))?;

        Ok(shipment)
    }

    pub async fn get_shipment_by_tracking(&self, tracking_number: &str) -> Result<Shipment, ShippingError> {
        let shipment = sqlx::query_as::<_, Shipment>(
            "SELECT * FROM shipments WHERE tracking_number = $1"
        )
        .bind(tracking_number)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(ShippingError::NotFound(format!("Shipment with tracking {} not found", tracking_number)))?;

        Ok(shipment)
    }

    pub async fn update_shipment(&self, id: i32, shipment: &Shipment) -> Result<Shipment, ShippingError> {
        let updated = sqlx::query_as::<_, Shipment>(
            r#"
            UPDATE shipments 
            SET carrier = $2, service_type = $3, tracking_number = $4,
                estimated_delivery = $5, status = $6, updated_at = $7
            WHERE id = $1
            RETURNING *
            "#,
        )
        .bind(id)
        .bind(&shipment.carrier)
        .bind(&shipment.service_type)
        .bind(&shipment.tracking_number)
        .bind(&shipment.estimated_delivery)
        .bind(&shipment.status)
        .bind(Utc::now())
        .fetch_optional(&self.pool)
        .await?
        .ok_or(ShippingError::NotFound(format!("Shipment {} not found", id)))?;

        Ok(updated)
    }

    pub async fn update_shipment_status(
        &self,
        id: i32,
        status: ShipmentStatus,
    ) -> Result<Shipment, ShippingError> {
        let mut shipped_at = None;
        let mut delivered_at = None;
        let mut actual_delivery = None;

        match status {
            ShipmentStatus::Shipped => shipped_at = Some(Utc::now()),
            ShipmentStatus::Delivered => {
                delivered_at = Some(Utc::now());
                actual_delivery = Some(Utc::now());
            }
            _ => {}
        }

        let updated = sqlx::query_as::<_, Shipment>(
            r#"
            UPDATE shipments 
            SET status = $2, updated_at = $3, shipped_at = COALESCE($4, shipped_at),
                delivered_at = $5, actual_delivery = $6
            WHERE id = $1
            RETURNING *
            "#,
        )
        .bind(id)
        .bind(&status)
        .bind(Utc::now())
        .bind(shipped_at)
        .bind(delivered_at)
        .bind(actual_delivery)
        .fetch_optional(&self.pool)
        .await?
        .ok_or(ShippingError::NotFound(format!("Shipment {} not found", id)))?;

        Ok(updated)
    }

    pub async fn create_shipping_event(&self, event: &ShippingEvent) -> Result<ShippingEvent, ShippingError> {
        let event = sqlx::query_as::<_, ShippingEvent>(
            r#"
            INSERT INTO shipping_events (shipment_id, event_type, event_description,
                                        location, event_timestamp)
            VALUES ($1, $2, $3, $4, $5)
            RETURNING *
            "#,
        )
        .bind(&event.shipment_id)
        .bind(&event.event_type)
        .bind(&event.event_description)
        .bind(&event.location)
        .bind(&event.event_timestamp)
        .fetch_one(&self.pool)
        .await?;

        Ok(event)
    }

    pub async fn get_shipping_events(&self, shipment_id: i32) -> Result<Vec<ShippingEvent>, ShippingError> {
        let events = sqlx::query_as::<_, ShippingEvent>(
            "SELECT * FROM shipping_events WHERE shipment_id = $1 ORDER BY event_timestamp DESC"
        )
        .bind(shipment_id)
        .fetch_all(&self.pool)
        .await?;

        Ok(events)
    }

    pub async fn create_shipment_for_order(&self, order_id: i32, address: serde_json::Value) -> Result<Shipment, ShippingError> {
        let tracking_number = Shipment::generate_tracking_number("STD");
        let estimated_delivery = Shipment::calculate_estimated_delivery("standard");
        
        let shipment = Shipment {
            id: 0,
            order_id,
            tracking_number: Some(tracking_number),
            carrier: Some("Standard Carrier".to_string()),
            service_type: Some("standard".to_string()),
            status: ShipmentStatus::Pending,
            estimated_delivery: Some(estimated_delivery),
            actual_delivery: None,
            shipping_address: address,
            shipping_cost: Some(BigDecimal::from(10)),
            weight: None,
            dimensions: None,
            created_at: Utc::now(),
            updated_at: Utc::now(),
            shipped_at: None,
            delivered_at: None,
        };

        self.create_shipment(&shipment).await
    }
}