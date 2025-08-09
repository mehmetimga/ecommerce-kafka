use chrono::{DateTime, Utc};
use mongodb::bson::oid::ObjectId;
use serde::{Deserialize, Serialize};
use validator::Validate;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Cart {
    #[serde(rename = "_id", skip_serializing_if = "Option::is_none")]
    pub id: Option<ObjectId>,
    #[serde(rename = "userId")]
    pub user_id: Option<i32>,
    #[serde(rename = "sessionId")]
    pub session_id: Option<String>,
    pub items: Vec<CartItem>,
    #[serde(rename = "totalPrice")]
    pub total_price: f64,
    pub status: CartStatus,
    #[serde(rename = "createdAt")]
    pub created_at: DateTime<Utc>,
    #[serde(rename = "updatedAt")]
    pub updated_at: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CartItem {
    #[serde(rename = "productId")]
    pub product_id: i32,
    #[serde(rename = "productName")]
    pub product_name: String,
    #[serde(rename = "productSku")]
    pub product_sku: Option<String>,
    pub quantity: i32,
    pub price: f64,
    #[serde(rename = "totalPrice")]
    pub total_price: f64,
    #[serde(rename = "addedAt")]
    pub added_at: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "lowercase")]
pub enum CartStatus {
    Active,
    Abandoned,
    Converted,
    Expired,
}

#[derive(Debug, Deserialize, Validate)]
pub struct AddItemRequest {
    #[serde(rename = "productId")]
    #[validate(range(min = 1))]
    pub product_id: i32,
    #[serde(rename = "productName")]
    #[validate(length(min = 1))]
    pub product_name: String,
    #[serde(rename = "productSku")]
    pub product_sku: Option<String>,
    #[validate(range(min = 1))]
    pub quantity: i32,
    #[validate(range(min = 0.0))]
    pub price: f64,
}

#[derive(Debug, Deserialize, Validate)]
pub struct UpdateItemRequest {
    #[validate(range(min = 1))]
    pub quantity: i32,
}

#[derive(Debug, Deserialize)]
pub struct CreateCartRequest {
    #[serde(rename = "userId")]
    pub user_id: Option<i32>,
    #[serde(rename = "sessionId")]
    pub session_id: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct MergeCartsRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
    #[serde(rename = "userId")]
    pub user_id: i32,
}

#[derive(Debug, Serialize)]
pub struct CartResponse {
    pub cart: Cart,
    pub message: Option<String>,
}

#[derive(Debug, Serialize)]
pub struct CheckoutResponse {
    #[serde(rename = "orderId")]
    pub order_id: String,
    pub items: Vec<CartItem>,
    #[serde(rename = "totalPrice")]
    pub total_price: f64,
    pub message: String,
}

impl Cart {
    pub fn new(user_id: Option<i32>, session_id: Option<String>) -> Self {
        let now = Utc::now();
        Self {
            id: None,
            user_id,
            session_id,
            items: Vec::new(),
            total_price: 0.0,
            status: CartStatus::Active,
            created_at: now,
            updated_at: now,
        }
    }

    pub fn calculate_total(&mut self) {
        self.total_price = self.items.iter().map(|item| item.total_price).sum();
    }

    pub fn add_item(&mut self, item: CartItem) {
        // Check if item already exists
        if let Some(existing_item) = self.items.iter_mut().find(|i| i.product_id == item.product_id) {
            existing_item.quantity += item.quantity;
            existing_item.total_price = existing_item.price * existing_item.quantity as f64;
        } else {
            self.items.push(item);
        }
        self.calculate_total();
        self.updated_at = Utc::now();
    }

    pub fn update_item_quantity(&mut self, product_id: i32, quantity: i32) -> Result<(), String> {
        if let Some(item) = self.items.iter_mut().find(|i| i.product_id == product_id) {
            item.quantity = quantity;
            item.total_price = item.price * quantity as f64;
            self.calculate_total();
            self.updated_at = Utc::now();
            Ok(())
        } else {
            Err("Item not found in cart".to_string())
        }
    }

    pub fn remove_item(&mut self, product_id: i32) -> Result<(), String> {
        let original_len = self.items.len();
        self.items.retain(|item| item.product_id != product_id);
        
        if self.items.len() < original_len {
            self.calculate_total();
            self.updated_at = Utc::now();
            Ok(())
        } else {
            Err("Item not found in cart".to_string())
        }
    }

    pub fn clear(&mut self) {
        self.items.clear();
        self.total_price = 0.0;
        self.updated_at = Utc::now();
    }
}