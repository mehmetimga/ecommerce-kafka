use actix_web::{error::ResponseError, http::StatusCode, HttpResponse};
use serde_json::json;

#[derive(Debug, thiserror::Error)]
pub enum OrderError {
    #[error("Database error: {0}")]
    DatabaseError(#[from] sqlx::Error),
    
    #[error("Serialization error: {0}")]
    SerializationError(#[from] serde_json::Error),
    
    #[error("Bad request: {0}")]
    BadRequest(String),
    
    #[error("Not found: {0}")]
    NotFound(String),
    
    #[error("Internal server error: {0}")]
    InternalError(String),
    
    #[error("Unauthorized: {0}")]
    Unauthorized(String),
    
    #[error("Kafka error: {0}")]
    KafkaError(String),
    
    #[error("External service error: {0}")]
    ExternalServiceError(String),
}

impl ResponseError for OrderError {
    fn error_response(&self) -> HttpResponse {
        let (status, error_code, message) = match self {
            OrderError::BadRequest(msg) => (StatusCode::BAD_REQUEST, "BAD_REQUEST", msg.clone()),
            OrderError::NotFound(msg) => (StatusCode::NOT_FOUND, "NOT_FOUND", msg.clone()),
            OrderError::Unauthorized(msg) => (StatusCode::UNAUTHORIZED, "UNAUTHORIZED", msg.clone()),
            OrderError::DatabaseError(e) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "DATABASE_ERROR",
                format!("Database error: {}", e),
            ),
            OrderError::SerializationError(e) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "SERIALIZATION_ERROR",
                format!("Serialization error: {}", e),
            ),
            OrderError::KafkaError(msg) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "KAFKA_ERROR",
                msg.clone(),
            ),
            OrderError::ExternalServiceError(msg) => (
                StatusCode::SERVICE_UNAVAILABLE,
                "EXTERNAL_SERVICE_ERROR",
                msg.clone(),
            ),
            OrderError::InternalError(msg) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "INTERNAL_ERROR",
                msg.clone(),
            ),
        };

        HttpResponse::build(status).json(json!({
            "success": false,
            "error": {
                "code": error_code,
                "message": message
            }
        }))
    }

    fn status_code(&self) -> StatusCode {
        match self {
            OrderError::BadRequest(_) => StatusCode::BAD_REQUEST,
            OrderError::NotFound(_) => StatusCode::NOT_FOUND,
            OrderError::Unauthorized(_) => StatusCode::UNAUTHORIZED,
            OrderError::ExternalServiceError(_) => StatusCode::SERVICE_UNAVAILABLE,
            _ => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }
}