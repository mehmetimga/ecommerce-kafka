use crate::error::CartError;
use crate::models::*;
use crate::services::CartService;
use actix_web::{web, HttpRequest, HttpResponse};
use serde_json::json;
use std::sync::Arc;
use validator::Validate;

fn extract_auth(req: &HttpRequest) -> (Option<i32>, Option<String>) {
    let user_id = req
        .headers()
        .get("X-User-Id")
        .and_then(|v| v.to_str().ok())
        .and_then(|s| s.parse::<i32>().ok());
    
    let session_id = req
        .headers()
        .get("X-Session-Id")
        .and_then(|v| v.to_str().ok())
        .map(|s| s.to_string())
        .or_else(|| {
            req.cookie("session_id")
                .map(|c| c.value().to_string())
        });
    
    (user_id, session_id)
}

pub async fn health_check() -> HttpResponse {
    HttpResponse::Ok().json(json!({
        "status": "healthy",
        "service": "cart-service",
        "timestamp": chrono::Utc::now()
    }))
}

pub async fn get_cart(
    req: HttpRequest,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let cart = service.get_cart(user_id, session_id).await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart
    })))
}

pub async fn create_cart(
    req: HttpRequest,
    body: web::Json<CreateCartRequest>,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let cart = Cart::new(body.user_id, body.session_id.clone());
    let created_cart = service.create_cart(cart).await?;
    
    Ok(HttpResponse::Created().json(json!({
        "success": true,
        "data": created_cart
    })))
}

pub async fn add_item(
    req: HttpRequest,
    body: web::Json<AddItemRequest>,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    body.validate()
        .map_err(|e| CartError::BadRequest(format!("Validation error: {}", e)))?;
    
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let cart = service.add_item(user_id, session_id, body.into_inner()).await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart,
        "message": "Item added to cart"
    })))
}

pub async fn update_item(
    req: HttpRequest,
    path: web::Path<i32>,
    body: web::Json<UpdateItemRequest>,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    body.validate()
        .map_err(|e| CartError::BadRequest(format!("Validation error: {}", e)))?;
    
    let product_id = path.into_inner();
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let cart = service
        .update_item(user_id, session_id, product_id, body.quantity)
        .await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart,
        "message": "Item quantity updated"
    })))
}

pub async fn remove_item(
    req: HttpRequest,
    path: web::Path<i32>,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let product_id = path.into_inner();
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let cart = service.remove_item(user_id, session_id, product_id).await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart,
        "message": "Item removed from cart"
    })))
}

pub async fn clear_cart(
    req: HttpRequest,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let cart = service.clear_cart(user_id, session_id).await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart,
        "message": "Cart cleared"
    })))
}

pub async fn merge_carts(
    body: web::Json<MergeCartsRequest>,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let cart = service
        .merge_carts(body.session_id.clone(), body.user_id)
        .await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": cart,
        "message": "Carts merged successfully"
    })))
}

pub async fn checkout(
    req: HttpRequest,
    service: web::Data<Arc<CartService>>,
) -> Result<HttpResponse, CartError> {
    let (user_id, session_id) = extract_auth(&req);
    
    if user_id.is_none() && session_id.is_none() {
        return Err(CartError::BadRequest(
            "User ID or Session ID required".to_string(),
        ));
    }
    
    let checkout_response = service.checkout(user_id, session_id).await?;
    
    Ok(HttpResponse::Ok().json(json!({
        "success": true,
        "data": checkout_response
    })))
}