use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum NotificationType {
    Email,
    Sms,
    Push,
    InApp,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub enum NotificationPriority {
    Low,
    Normal,
    High,
    Urgent,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct NotificationRequest {
    pub recipient: Recipient,
    pub notification_type: NotificationType,
    pub template: String,
    pub data: HashMap<String, String>,
    pub priority: Option<NotificationPriority>,
    pub schedule_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Recipient {
    pub user_id: Option<i32>,
    pub email: Option<String>,
    pub phone: Option<String>,
    pub device_token: Option<String>,
    pub name: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct EmailRequest {
    pub to: String,
    pub subject: String,
    pub template: String,
    pub data: HashMap<String, String>,
    pub cc: Option<Vec<String>>,
    pub bcc: Option<Vec<String>>,
    pub attachments: Option<Vec<Attachment>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SmsRequest {
    pub to: String,
    pub message: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PushRequest {
    pub device_token: String,
    pub title: String,
    pub body: String,
    pub data: Option<HashMap<String, String>>,
    pub badge: Option<i32>,
    pub sound: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BulkNotificationRequest {
    pub recipients: Vec<Recipient>,
    pub notification_type: NotificationType,
    pub template: String,
    pub data: HashMap<String, String>,
    pub priority: Option<NotificationPriority>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Attachment {
    pub filename: String,
    pub content_type: String,
    pub content: Vec<u8>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct NotificationResponse {
    pub success: bool,
    pub message: String,
    pub notification_id: Option<String>,
    pub delivered_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Template {
    pub id: String,
    pub name: String,
    pub subject: Option<String>,
    pub content: String,
    pub notification_type: NotificationType,
    pub variables: Vec<String>,
}

// Event types for Kafka
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OrderEvent {
    pub event_type: String,
    pub order_id: String,
    pub user_id: i32,
    pub user_email: Option<String>,
    pub user_phone: Option<String>,
    pub total_price: String,
    pub items: Vec<OrderItem>,
    pub timestamp: DateTime<Utc>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OrderItem {
    pub product_id: i32,
    pub product_name: String,
    pub quantity: i32,
    pub price: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ShippingEvent {
    pub event_type: String,
    pub tracking_number: String,
    pub order_id: String,
    pub user_id: i32,
    pub status: String,
    pub carrier: String,
    pub estimated_delivery: Option<DateTime<Utc>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct StockEvent {
    pub event_type: String,
    pub product_id: i32,
    pub product_name: String,
    pub available_quantity: i32,
    pub reorder_point: i32,
}

impl NotificationRequest {
    pub fn new_email(email: String, template: String, data: HashMap<String, String>) -> Self {
        Self {
            recipient: Recipient {
                email: Some(email),
                user_id: None,
                phone: None,
                device_token: None,
                name: None,
            },
            notification_type: NotificationType::Email,
            template,
            data,
            priority: Some(NotificationPriority::Normal),
            schedule_at: None,
        }
    }

    pub fn new_sms(phone: String, template: String, data: HashMap<String, String>) -> Self {
        Self {
            recipient: Recipient {
                phone: Some(phone),
                user_id: None,
                email: None,
                device_token: None,
                name: None,
            },
            notification_type: NotificationType::Sms,
            template,
            data,
            priority: Some(NotificationPriority::Normal),
            schedule_at: None,
        }
    }
}