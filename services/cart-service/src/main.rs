mod config;
mod models;
mod handlers;
mod services;
mod middleware;
mod error;

use actix_cors::Cors;
use actix_web::{middleware::Logger, web, App, HttpServer};
use mongodb::{Client, options::ClientOptions};
use std::sync::Arc;

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    dotenv::dotenv().ok();
    env_logger::init_from_env(env_logger::Env::new().default_filter_or("info"));

    let config = config::Config::from_env();
    let port = config.port;

    // Initialize MongoDB connection
    let mongo_client = initialize_mongodb(&config).await;
    let db = mongo_client.database("cart_db");
    
    // Initialize services
    let cart_service = Arc::new(services::CartService::new(db.clone()));

    log::info!("Cart Service starting on port {}", port);

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(cart_service.clone()))
            .wrap(Logger::default())
            .wrap(
                Cors::default()
                    .allow_any_origin()
                    .allow_any_header()
                    .allow_any_method()
                    .max_age(3600),
            )
            .service(
                web::scope("/api/v1")
                    .service(
                        web::scope("/cart")
                            .route("", web::get().to(handlers::get_cart))
                            .route("", web::post().to(handlers::create_cart))
                            .route("/items", web::post().to(handlers::add_item))
                            .route("/items/{product_id}", web::put().to(handlers::update_item))
                            .route("/items/{product_id}", web::delete().to(handlers::remove_item))
                            .route("/clear", web::post().to(handlers::clear_cart))
                            .route("/merge", web::post().to(handlers::merge_carts))
                            .route("/checkout", web::post().to(handlers::checkout))
                    ),
            )
            .route("/health", web::get().to(handlers::health_check))
    })
    .bind(("0.0.0.0", port))?
    .run()
    .await
}

async fn initialize_mongodb(config: &config::Config) -> Client {
    let client_options = ClientOptions::parse(&config.mongo_uri)
        .await
        .expect("Failed to parse MongoDB URI");
    
    let client = Client::with_options(client_options)
        .expect("Failed to create MongoDB client");
    
    // Test the connection
    client
        .database("cart_db")
        .run_command(mongodb::bson::doc! {"ping": 1}, None)
        .await
        .expect("Failed to ping MongoDB");
    
    log::info!("Connected to MongoDB");
    client
}