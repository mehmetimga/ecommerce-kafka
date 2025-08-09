use bigdecimal::BigDecimal;
use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use sqlx::FromRow;
use validator::Validate;

#[derive(Debug, Clone, Serialize, Deserialize, FromRow)]
pub struct Shipment {
    pub id: i32,
    pub order_id: i32,
    pub tracking_number: Option<String>,
    pub carrier: Option<String>,
    pub service_type: Option<String>,
    pub status: ShipmentStatus,
    pub estimated_delivery: Option<DateTime<Utc>>,
    pub actual_delivery: Option<DateTime<Utc>>,
    pub shipping_address: serde_json::Value,
    pub shipping_cost: Option<BigDecimal>,
    pub weight: Option<BigDecimal>,
    pub dimensions: Option<serde_json::Value>,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
    pub shipped_at: Option<DateTime<Utc>>,
    pub delivered_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize, FromRow)]
pub struct ShippingEvent {
    pub id: i32,
    pub shipment_id: i32,
    pub event_type: String,
    pub event_description: Option<String>,
    pub location: Option<String>,
    pub event_timestamp: DateTime<Utc>,
    pub created_at: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize, sqlx::Type)]
#[sqlx(type_name = "shipment_status", rename_all = "snake_case")]
pub enum ShipmentStatus {
    Pending,
    Processing,
    Shipped,
    InTransit,
    OutForDelivery,
    Delivered,
    Failed,
    Returned,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Address {
    pub street: String,
    pub city: String,
    pub state: String,
    pub country: String,
    pub postal_code: String,
    pub phone: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Dimensions {
    pub length: f64,
    pub width: f64,
    pub height: f64,
    pub unit: String, // "cm" or "in"
}

#[derive(Debug, Deserialize, Validate)]
pub struct CreateShipmentRequest {
    pub order_id: i32,
    pub carrier: String,
    pub service_type: String,
    pub shipping_address: Address,
    pub weight: Option<f64>,
    pub dimensions: Option<Dimensions>,
}

#[derive(Debug, Deserialize)]
pub struct UpdateShipmentRequest {
    pub carrier: Option<String>,
    pub service_type: Option<String>,
    pub tracking_number: Option<String>,
    pub estimated_delivery: Option<DateTime<Utc>>,
    pub status: Option<ShipmentStatus>,
}

#[derive(Debug, Deserialize)]
pub struct UpdateShipmentStatusRequest {
    pub status: ShipmentStatus,
    pub location: Option<String>,
    pub notes: Option<String>,
}

#[derive(Debug, Deserialize, Validate)]
pub struct AddShippingEventRequest {
    pub event_type: String,
    pub event_description: Option<String>,
    pub location: Option<String>,
    pub event_timestamp: Option<DateTime<Utc>>,
}

#[derive(Debug, Deserialize, Validate)]
pub struct CalculateShippingRequest {
    pub from_address: Address,
    pub to_address: Address,
    pub weight: f64,
    pub dimensions: Option<Dimensions>,
    pub service_type: Option<String>,
}

#[derive(Debug, Serialize)]
pub struct ShippingRate {
    pub carrier: String,
    pub service_type: String,
    pub cost: BigDecimal,
    pub estimated_days: i32,
    pub guaranteed: bool,
}

#[derive(Debug, Serialize)]
pub struct Carrier {
    pub id: String,
    pub name: String,
    pub code: String,
    pub tracking_url: String,
    pub active: bool,
}

#[derive(Debug, Serialize)]
pub struct ShippingMethod {
    pub id: String,
    pub name: String,
    pub carrier: String,
    pub service_type: String,
    pub estimated_days_min: i32,
    pub estimated_days_max: i32,
    pub base_cost: BigDecimal,
    pub active: bool,
}

#[derive(Debug, Serialize)]
pub struct TrackingInfo {
    pub tracking_number: String,
    pub carrier: String,
    pub status: ShipmentStatus,
    pub current_location: Option<String>,
    pub estimated_delivery: Option<DateTime<Utc>>,
    pub events: Vec<ShippingEvent>,
}

impl Shipment {
    pub fn generate_tracking_number(carrier: &str) -> String {
        use rand::Rng;
        let mut rng = rand::thread_rng();
        let random_number: u32 = rng.gen_range(100000000..999999999);
        format!("{}{}", carrier.to_uppercase(), random_number)
    }

    pub fn calculate_estimated_delivery(service_type: &str) -> DateTime<Utc> {
        let days_to_add = match service_type {
            "express" | "overnight" => 1,
            "priority" => 2,
            "standard" => 5,
            "economy" => 7,
            _ => 5,
        };
        Utc::now() + chrono::Duration::days(days_to_add)
    }

    pub fn calculate_shipping_cost(
        weight: f64,
        dimensions: Option<&Dimensions>,
        service_type: &str,
        distance: f64,
    ) -> BigDecimal {
        let base_rate = match service_type {
            "express" | "overnight" => 25.0,
            "priority" => 15.0,
            "standard" => 10.0,
            "economy" => 5.0,
            _ => 10.0,
        };

        let weight_multiplier = weight * 0.5;
        let distance_multiplier = distance * 0.001;
        
        let dimensional_weight = if let Some(dims) = dimensions {
            (dims.length * dims.width * dims.height) / 5000.0
        } else {
            0.0
        };

        let total = base_rate + weight_multiplier + distance_multiplier + dimensional_weight;
        BigDecimal::from(total as i64)
    }
}