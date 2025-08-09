use crate::models::{OrderEvent, ShippingEvent, StockEvent};
use crate::services::NotificationService;
use rdkafka::config::ClientConfig;
use rdkafka::consumer::{Consumer, StreamConsumer};
use rdkafka::message::Message;
use serde_json::Value;
use std::sync::Arc;

pub struct KafkaConsumer {
    consumer: StreamConsumer,
    notification_service: Arc<NotificationService>,
}

impl KafkaConsumer {
    pub fn new(brokers: &str, notification_service: Arc<NotificationService>) -> Self {
        let consumer: StreamConsumer = ClientConfig::new()
            .set("bootstrap.servers", brokers)
            .set("group.id", "notification-service-group")
            .set("enable.auto.commit", "true")
            .set("auto.offset.reset", "earliest")
            .create()
            .expect("Failed to create Kafka consumer");

        consumer
            .subscribe(&["order-events", "shipping-events", "stock-alerts"])
            .expect("Failed to subscribe to topics");

        Self {
            consumer,
            notification_service,
        }
    }

    pub async fn start(self) {
        log::info!("Notification Service Kafka consumer started");

        loop {
            match self.consumer.recv().await {
                Ok(message) => {
                    if let Some(payload) = message.payload() {
                        if let Ok(text) = std::str::from_utf8(payload) {
                            let topic = message.topic();
                            self.handle_message(topic, text).await;
                        }
                    }
                }
                Err(e) => {
                    log::error!("Error receiving message: {}", e);
                }
            }
        }
    }

    async fn handle_message(&self, topic: &str, message: &str) {
        match serde_json::from_str::<Value>(message) {
            Ok(event) => {
                match topic {
                    "order-events" => self.handle_order_event(event).await,
                    "shipping-events" => self.handle_shipping_event(event).await,
                    "stock-alerts" => self.handle_stock_event(event).await,
                    _ => log::debug!("Unknown topic: {}", topic),
                }
            }
            Err(e) => {
                log::error!("Failed to parse message: {}", e);
            }
        }
    }

    async fn handle_order_event(&self, event: Value) {
        if let Some(event_type) = event.get("event_type").and_then(|v| v.as_str()) {
            log::info!("Processing order event: {}", event_type);

            match event_type {
                "order_created" => {
                    if let Ok(order_event) = serde_json::from_value::<OrderEvent>(event) {
                        if let Err(e) = self.notification_service.handle_order_created(order_event).await {
                            log::error!("Failed to handle order_created: {}", e);
                        }
                    }
                }
                "order_cancelled" => {
                    // Send order cancellation notification
                    log::info!("Order cancelled notification");
                }
                "order_completed" => {
                    // Send order completion notification
                    log::info!("Order completed notification");
                }
                _ => log::debug!("Unhandled order event type: {}", event_type),
            }
        }
    }

    async fn handle_shipping_event(&self, event: Value) {
        if let Some(event_type) = event.get("event_type").and_then(|v| v.as_str()) {
            log::info!("Processing shipping event: {}", event_type);

            match event_type {
                "shipment_created" | "shipped" => {
                    if let Ok(shipping_event) = serde_json::from_value::<ShippingEvent>(event) {
                        if let Err(e) = self.notification_service.handle_order_shipped(shipping_event).await {
                            log::error!("Failed to handle shipping event: {}", e);
                        }
                    }
                }
                "delivered" => {
                    // Send delivery confirmation
                    log::info!("Delivery confirmation notification");
                }
                _ => log::debug!("Unhandled shipping event type: {}", event_type),
            }
        }
    }

    async fn handle_stock_event(&self, event: Value) {
        if let Some(event_type) = event.get("event_type").and_then(|v| v.as_str()) {
            log::info!("Processing stock event: {}", event_type);

            match event_type {
                "low_stock_alert" => {
                    if let Ok(stock_event) = serde_json::from_value::<StockEvent>(event) {
                        if let Err(e) = self.notification_service.handle_low_stock_alert(stock_event).await {
                            log::error!("Failed to handle low stock alert: {}", e);
                        }
                    }
                }
                _ => log::debug!("Unhandled stock event type: {}", event_type),
            }
        }
    }
}