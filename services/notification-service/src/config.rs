use std::env;

#[derive(Debug, Clone)]
pub struct Config {
    pub port: u16,
    pub kafka_brokers: String,
    
    // Email configuration
    pub smtp_host: String,
    pub smtp_port: u16,
    pub smtp_username: String,
    pub smtp_password: String,
    pub smtp_from_email: String,
    pub smtp_from_name: String,
    
    // SMS configuration (Twilio)
    pub twilio_account_sid: String,
    pub twilio_auth_token: String,
    pub twilio_from_number: String,
    
    // Push notification configuration
    pub fcm_server_key: String,
    pub apns_key_path: String,
    pub apns_team_id: String,
}

impl Config {
    pub fn from_env() -> Self {
        Self {
            port: env::var("NOTIFICATION_PORT")
                .unwrap_or_else(|_| "3007".to_string())
                .parse()
                .expect("NOTIFICATION_PORT must be a valid port number"),
            kafka_brokers: env::var("KAFKA_BROKER")
                .unwrap_or_else(|_| "localhost:9092".to_string()),
            
            // Email
            smtp_host: env::var("SMTP_HOST")
                .unwrap_or_else(|_| "smtp.gmail.com".to_string()),
            smtp_port: env::var("SMTP_PORT")
                .unwrap_or_else(|_| "587".to_string())
                .parse()
                .unwrap_or(587),
            smtp_username: env::var("SMTP_USERNAME")
                .unwrap_or_else(|_| "noreply@example.com".to_string()),
            smtp_password: env::var("SMTP_PASSWORD")
                .unwrap_or_else(|_| "password".to_string()),
            smtp_from_email: env::var("SMTP_FROM_EMAIL")
                .unwrap_or_else(|_| "noreply@example.com".to_string()),
            smtp_from_name: env::var("SMTP_FROM_NAME")
                .unwrap_or_else(|_| "E-Commerce Platform".to_string()),
            
            // SMS
            twilio_account_sid: env::var("TWILIO_ACCOUNT_SID")
                .unwrap_or_else(|_| "".to_string()),
            twilio_auth_token: env::var("TWILIO_AUTH_TOKEN")
                .unwrap_or_else(|_| "".to_string()),
            twilio_from_number: env::var("TWILIO_FROM_NUMBER")
                .unwrap_or_else(|_| "".to_string()),
            
            // Push
            fcm_server_key: env::var("FCM_SERVER_KEY")
                .unwrap_or_else(|_| "".to_string()),
            apns_key_path: env::var("APNS_KEY_PATH")
                .unwrap_or_else(|_| "".to_string()),
            apns_team_id: env::var("APNS_TEAM_ID")
                .unwrap_or_else(|_| "".to_string()),
        }
    }
}