use crate::repository::ShippingRepository;
use rdkafka::config::ClientConfig;
use rdkafka::consumer::{Consumer, StreamConsumer};
use rdkafka::message::Message;
use serde_json::Value;
use std::sync::Arc;

pub struct KafkaConsumer {
    consumer: StreamConsumer,
    repository: Arc<ShippingRepository>,
}

impl KafkaConsumer {
    pub fn new(brokers: &str, repository: Arc<ShippingRepository>) -> Self {
        let consumer: StreamConsumer = ClientConfig::new()
            .set("bootstrap.servers", brokers)
            .set("group.id", "shipping-service-group")
            .set("enable.auto.commit", "true")
            .set("auto.offset.reset", "earliest")
            .create()
            .expect("Failed to create Kafka consumer");

        consumer
            .subscribe(&["order-events"])
            .expect("Failed to subscribe to topics");

        Self {
            consumer,
            repository,
        }
    }

    pub async fn start(self) {
        log::info!("Shipping Service Kafka consumer started");

        loop {
            match self.consumer.recv().await {
                Ok(message) => {
                    if let Some(payload) = message.payload() {
                        if let Ok(text) = std::str::from_utf8(payload) {
                            self.handle_message(text).await;
                        }
                    }
                }
                Err(e) => {
                    log::error!("Error receiving message: {}", e);
                }
            }
        }
    }

    async fn handle_message(&self, message: &str) {
        match serde_json::from_str::<Value>(message) {
            Ok(event) => {
                if let Some(event_type) = event.get("event_type").and_then(|v| v.as_str()) {
                    match event_type {
                        "order_created" => self.handle_order_created(event).await,
                        "order_shipped" => self.handle_order_shipped(event).await,
                        _ => log::debug!("Ignoring event type: {}", event_type),
                    }
                }
            }
            Err(e) => {
                log::error!("Failed to parse message: {}", e);
            }
        }
    }

    async fn handle_order_created(&self, event: Value) {
        log::info!("Processing order_created event");

        if let Some(order_id) = event.get("order_id").and_then(|v| v.as_str()) {
            // Parse order_id to i32 (assuming it's numeric)
            if let Ok(order_id) = order_id.parse::<i32>() {
                // Extract shipping address from event
                if let Some(shipping_address) = event.get("shipping_address") {
                    match self.repository.create_shipment_for_order(
                        order_id,
                        shipping_address.clone(),
                    ).await {
                        Ok(shipment) => {
                            log::info!("Created shipment {} for order {}", shipment.id, order_id);
                        }
                        Err(e) => {
                            log::error!("Failed to create shipment for order {}: {}", order_id, e);
                        }
                    }
                }
            }
        }
    }

    async fn handle_order_shipped(&self, event: Value) {
        log::info!("Processing order_shipped event");
        // Handle order shipped event if needed
    }
}