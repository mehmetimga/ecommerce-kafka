use crate::error::ShippingError;
use crate::models::*;
use crate::services::ShippingService;
use actix_web::{web, HttpResponse};
use serde_json::json;
use std::sync::Arc;
use validator::Validate;

pub async fn health_check() -> HttpResponse {
    HttpResponse::Ok().json(json!({
        "status": "healthy",
        "service": "shipping-service",
        "timestamp": chrono::Utc::now()
    }))
}

pub async fn create_shipment(
    body: web::Json<CreateShipmentRequest>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    body.validate()
        .map_err(|e| ShippingError::BadRequest(format!("Validation error: {}", e)))?;

    let shipment = service.create_shipment(body.into_inner()).await?;

    Ok(HttpResponse::Created().json(json!({
        "success": true,
        "data": shipment
    })))
}

pub async fn get_shipment(
    path: web::Path<i32>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    let shipment_id = path.into_inner();
    let shipment = service.get_shipment(shipment_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": shipment
    })))
}

pub async fn get_shipment_by_order(
    path: web::Path<i32>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    let order_id = path.into_inner();
    let shipment = service.get_shipment_by_order(order_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": shipment
    })))
}

pub async fn update_shipment(
    path: web::Path<i32>,
    body: web::Json<UpdateShipmentRequest>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    let shipment_id = path.into_inner();
    let shipment = service.update_shipment(shipment_id, body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": shipment,
        "message": "Shipment updated successfully"
    })))
}

pub async fn update_shipment_status(
    path: web::Path<i32>,
    body: web::Json<UpdateShipmentStatusRequest>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    let shipment_id = path.into_inner();
    let shipment = service.update_shipment_status(shipment_id, body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": shipment,
        "message": "Shipment status updated successfully"
    })))
}

pub async fn track_shipment(
    path: web::Path<i32>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    let shipment_id = path.into_inner();
    let tracking_info = service.track_shipment(shipment_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": tracking_info
    })))
}

pub async fn add_shipping_event(
    path: web::Path<i32>,
    body: web::Json<AddShippingEventRequest>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    body.validate()
        .map_err(|e| ShippingError::BadRequest(format!("Validation error: {}", e)))?;

    let shipment_id = path.into_inner();
    let event = service.add_shipping_event(shipment_id, body.into_inner()).await?;

    Ok(HttpResponse::Created().json(json!({
        "success": true,
        "data": event,
        "message": "Shipping event added successfully"
    })))
}

pub async fn calculate_shipping(
    body: web::Json<CalculateShippingRequest>,
    service: web::Data<Arc<ShippingService>>,
) -> Result<HttpResponse, ShippingError> {
    body.validate()
        .map_err(|e| ShippingError::BadRequest(format!("Validation error: {}", e)))?;

    let rates = service.calculate_shipping(body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "rates": rates,
            "total": rates.len()
        }
    })))
}

pub async fn get_carriers() -> Result<HttpResponse, ShippingError> {
    let carriers = ShippingService::get_carriers();

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "carriers": carriers,
            "total": carriers.len()
        }
    })))
}

pub async fn get_shipping_methods() -> Result<HttpResponse, ShippingError> {
    let methods = ShippingService::get_shipping_methods();

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "methods": methods,
            "total": methods.len()
        }
    })))
}