use crate::error::NotificationError;
use crate::models::*;
use crate::services::NotificationService;
use actix_web::{web, HttpResponse};
use serde_json::json;
use std::sync::Arc;

pub async fn health_check() -> HttpResponse {
    HttpResponse::Ok().json(json!({
        "status": "healthy",
        "service": "notification-service",
        "timestamp": chrono::Utc::now()
    }))
}

pub async fn send_notification(
    body: web::Json<NotificationRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let response = service.send_notification(body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": response
    })))
}

pub async fn send_email(
    body: web::Json<EmailRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let response = service.email_service.send_email(body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": response
    })))
}

pub async fn send_sms(
    body: web::Json<SmsRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let response = service.sms_service.send_sms(body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": response
    })))
}

pub async fn send_push(
    body: web::Json<PushRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let response = service.push_service.send_push(body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": response
    })))
}

pub async fn send_bulk(
    body: web::Json<BulkNotificationRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let responses = service.send_bulk(body.into_inner()).await?;

    let successful = responses.iter().filter(|r| r.success).count();
    let failed = responses.len() - successful;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "results": responses,
            "summary": {
                "total": responses.len(),
                "successful": successful,
                "failed": failed
            }
        }
    })))
}

pub async fn list_templates(
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    let templates = service.template_service.list_templates();

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "templates": templates,
            "total": templates.len()
        }
    })))
}

pub async fn test_notification(
    body: web::Json<NotificationRequest>,
    service: web::Data<Arc<NotificationService>>,
) -> Result<HttpResponse, NotificationError> {
    // Test mode - log but don't actually send
    log::info!("Test notification: {:?}", body);

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "message": "Test notification validated successfully",
        "data": {
            "template": body.template.clone(),
            "notification_type": body.notification_type.clone(),
            "recipient": body.recipient.clone()
        }
    })))
}