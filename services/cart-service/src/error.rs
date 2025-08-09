use actix_web::{error::ResponseError, http::StatusCode, HttpResponse};
use mongodb::bson;
use serde_json::json;
use std::fmt;

#[derive(Debug, thiserror::Error)]
pub enum CartError {
    #[error("MongoDB error: {0}")]
    MongoError(#[from] mongodb::error::Error),
    
    #[error("BSON error: {0}")]
    BsonError(#[from] bson::ser::Error),
    
    #[error("Bad request: {0}")]
    BadRequest(String),
    
    #[error("Not found: {0}")]
    NotFound(String),
    
    #[error("Internal server error: {0}")]
    InternalError(String),
    
    #[error("Unauthorized: {0}")]
    Unauthorized(String),
}

impl ResponseError for CartError {
    fn error_response(&self) -> HttpResponse {
        let (status, error_code, message) = match self {
            CartError::BadRequest(msg) => (StatusCode::BAD_REQUEST, "BAD_REQUEST", msg.clone()),
            CartError::NotFound(msg) => (StatusCode::NOT_FOUND, "NOT_FOUND", msg.clone()),
            CartError::Unauthorized(msg) => (StatusCode::UNAUTHORIZED, "UNAUTHORIZED", msg.clone()),
            CartError::MongoError(e) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "DATABASE_ERROR",
                format!("Database error: {}", e),
            ),
            CartError::BsonError(e) => (
                StatusCode::INTERNAL_SERVER_ERROR,
                "SERIALIZATION_ERROR",
                format!("Serialization error: {}", e),
            ),
            CartError::InternalError(msg) => (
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
            CartError::BadRequest(_) => StatusCode::BAD_REQUEST,
            CartError::NotFound(_) => StatusCode::NOT_FOUND,
            CartError::Unauthorized(_) => StatusCode::UNAUTHORIZED,
            _ => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }
}