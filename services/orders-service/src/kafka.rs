use crate::error::OrderError;
use rdkafka::config::ClientConfig;
use rdkafka::producer::{FutureProducer, FutureRecord};
use rdkafka::util::Timeout;
use std::time::Duration;

pub struct KafkaProducer {
    producer: FutureProducer,
}

impl KafkaProducer {
    pub fn new(brokers: &str) -> Result<Self, OrderError> {
        let producer: FutureProducer = ClientConfig::new()
            .set("bootstrap.servers", brokers)
            .set("message.timeout.ms", "5000")
            .create()
            .map_err(|e| OrderError::KafkaError(format!("Failed to create producer: {}", e)))?;

        Ok(Self { producer })
    }

    pub async fn send_message(&self, topic: &str, message: &str) -> Result<(), OrderError> {
        let record = FutureRecord::to(topic)
            .payload(message)
            .key("");

        let timeout = Timeout::After(Duration::from_secs(5));
        
        self.producer
            .send(record, timeout)
            .await
            .map_err(|(e, _)| OrderError::KafkaError(format!("Failed to send message: {}", e)))?;

        Ok(())
    }
}