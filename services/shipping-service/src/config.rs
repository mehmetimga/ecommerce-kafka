use std::env;

#[derive(Debug, Clone)]
pub struct Config {
    pub port: u16,
    pub database_url: String,
    pub jwt_secret: String,
    pub kafka_brokers: String,
}

impl Config {
    pub fn from_env() -> Self {
        Self {
            port: env::var("SHIPPING_PORT")
                .unwrap_or_else(|_| "3012".to_string())
                .parse()
                .expect("SHIPPING_PORT must be a valid port number"),
            database_url: env::var("DATABASE_URL")
                .unwrap_or_else(|_| "postgres://postgres:postgres123@localhost:5432/shipping_db".to_string()),
            jwt_secret: env::var("JWT_SECRET")
                .unwrap_or_else(|_| "your_super_secret_jwt_key".to_string()),
            kafka_brokers: env::var("KAFKA_BROKER")
                .unwrap_or_else(|_| "localhost:9092".to_string()),
        }
    }
}