use std::env;

#[derive(Debug, Clone)]
pub struct Config {
    pub port: u16,
    pub database_url: String,
    pub jwt_secret: String,
    pub kafka_brokers: String,
    pub cart_service_url: String,
    pub stock_service_url: String,
    pub products_service_url: String,
}

impl Config {
    pub fn from_env() -> Self {
        Self {
            port: env::var("ORDERS_PORT")
                .unwrap_or_else(|_| "3006".to_string())
                .parse()
                .expect("ORDERS_PORT must be a valid port number"),
            database_url: env::var("DATABASE_URL")
                .unwrap_or_else(|_| "postgres://postgres:postgres123@localhost:5432/orders_db".to_string()),
            jwt_secret: env::var("JWT_SECRET")
                .unwrap_or_else(|_| "your_super_secret_jwt_key".to_string()),
            kafka_brokers: env::var("KAFKA_BROKER")
                .unwrap_or_else(|_| "localhost:9092".to_string()),
            cart_service_url: env::var("CART_SERVICE_URL")
                .unwrap_or_else(|_| "http://localhost:3005".to_string()),
            stock_service_url: env::var("STOCK_SERVICE_URL")
                .unwrap_or_else(|_| "http://localhost:3008".to_string()),
            products_service_url: env::var("PRODUCTS_SERVICE_URL")
                .unwrap_or_else(|_| "http://localhost:3009".to_string()),
        }
    }
}