use actix_web::{error::ResponseError, http::StatusCode, HttpResponse};
use serde_json::json;

#[derive(Debug, thiserror::Error)]
pub enum NotificationError {
    #[error("Bad request: {0}")]
    BadRequest(String),
    
    #[error("Not found: {0}")]
    NotFound(String),
    
    #[error("Internal server error: {0}")]
    InternalError(String),
    
    #[error("Unauthorized: {0}")]
    Unauthorized(String),
    
    #[error("Service unavailable: {0}")]
    ServiceUnavailable(String),
}

impl ResponseError for NotificationError {
    fn error_response(&self) -> HttpResponse {
        let (status, error_code, message) = match self {
            NotificationError::BadRequest(msg) => (StatusCode::BAD_REQUEST, "BAD_REQUEST", msg.clone()),
            NotificationError::NotFound(msg) => (StatusCode::NOT_FOUND, "NOT_FOUND", msg.clone()),
            NotificationError::Unauthorized(msg) => (StatusCode::UNAUTHORIZED, "UNAUTHORIZED", msg.clone()),
            NotificationError::ServiceUnavailable(msg) => (StatusCode::SERVICE_UNAVAILABLE, "SERVICE_UNAVAILABLE", msg.clone()),
            NotificationError::InternalError(msg) => (StatusCode::INTERNAL_SERVER_ERROR, "INTERNAL_ERROR", msg.clone()),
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
            NotificationError::BadRequest(_) => StatusCode::BAD_REQUEST,
            NotificationError::NotFound(_) => StatusCode::NOT_FOUND,
            NotificationError::Unauthorized(_) => StatusCode::UNAUTHORIZED,
            NotificationError::ServiceUnavailable(_) => StatusCode::SERVICE_UNAVAILABLE,
            NotificationError::InternalError(_) => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }
}