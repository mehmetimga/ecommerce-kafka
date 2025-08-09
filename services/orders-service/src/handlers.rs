use crate::error::OrderError;
use crate::models::*;
use crate::services::OrderService;
use actix_web::{web, HttpRequest, HttpResponse};
use serde_json::json;
use std::sync::Arc;
use validator::Validate;

pub async fn health_check() -> HttpResponse {
    HttpResponse::Ok().json(json!({
        "status": "healthy",
        "service": "orders-service",
        "timestamp": chrono::Utc::now()
    }))
}

pub async fn create_order(
    body: web::Json<CreateOrderRequest>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    body.validate()
        .map_err(|e| OrderError::BadRequest(format!("Validation error: {}", e)))?;

    let order_response = service.create_order(body.into_inner()).await?;

    Ok(HttpResponse::Created().json(json!({
        "success": true,
        "data": order_response
    })))
}

pub async fn get_order(
    path: web::Path<i32>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let order_id = path.into_inner();
    let order_response = service.get_order(order_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": order_response
    })))
}

pub async fn list_orders(
    query: web::Query<OrderFilter>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let filter = query.into_inner();
    let response = service.list_orders(filter).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": response
    })))
}

pub async fn update_order(
    path: web::Path<i32>,
    body: web::Json<UpdateOrderRequest>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let order_id = path.into_inner();
    let order_response = service.update_order(order_id, body.into_inner()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": order_response,
        "message": "Order updated successfully"
    })))
}

pub async fn update_order_status(
    path: web::Path<i32>,
    body: web::Json<UpdateOrderStatusRequest>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let order_id = path.into_inner();
    let order_response = service.update_order_status(order_id, body.status.clone()).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": order_response,
        "message": format!("Order status updated to {:?}", body.status)
    })))
}

pub async fn cancel_order(
    path: web::Path<i32>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let order_id = path.into_inner();
    let order_response = service.cancel_order(order_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": order_response,
        "message": "Order cancelled successfully"
    })))
}

pub async fn get_user_orders(
    path: web::Path<i32>,
    service: web::Data<Arc<OrderService>>,
) -> Result<HttpResponse, OrderError> {
    let user_id = path.into_inner();
    let orders = service.get_user_orders(user_id).await?;

    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": {
            "orders": orders,
            "total": orders.len()
        }
    })))
}