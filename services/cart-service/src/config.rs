use std::env;

#[derive(Debug, Clone)]
pub struct Config {
    pub port: u16,
    pub mongo_uri: String,
    pub jwt_secret: String,
}

impl Config {
    pub fn from_env() -> Self {
        Self {
            port: env::var("CART_PORT")
                .unwrap_or_else(|_| "3005".to_string())
                .parse()
                .expect("CART_PORT must be a valid port number"),
            mongo_uri: env::var("MONGO_CONNECTION_STRING")
                .unwrap_or_else(|_| "mongodb://mongo:mongo123@localhost:27017/cart?authSource=admin".to_string()),
            jwt_secret: env::var("JWT_SECRET")
                .unwrap_or_else(|_| "your_super_secret_jwt_key".to_string()),
        }
    }
}