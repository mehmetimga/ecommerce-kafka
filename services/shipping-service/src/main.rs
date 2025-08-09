mod config;
mod models;
mod handlers;
mod services;
mod repository;
mod middleware;
mod error;
mod kafka;

use actix_cors::Cors;
use actix_web::{middleware::Logger, web, App, HttpServer};
use sqlx::postgres::PgPoolOptions;
use std::sync::Arc;

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    dotenv::dotenv().ok();
    env_logger::init_from_env(env_logger::Env::new().default_filter_or("info"));

    let config = config::Config::from_env();
    let port = config.port;

    // Initialize PostgreSQL connection pool
    let pool = PgPoolOptions::new()
        .max_connections(5)
        .connect(&config.database_url)
        .await
        .expect("Failed to create pool");

    // Run migrations
    sqlx::migrate!("./migrations")
        .run(&pool)
        .await
        .expect("Failed to run migrations");

    // Initialize repositories
    let shipping_repo = Arc::new(repository::ShippingRepository::new(pool.clone()));
    
    // Initialize Kafka consumer
    let kafka_consumer = kafka::KafkaConsumer::new(
        &config.kafka_brokers,
        shipping_repo.clone(),
    );
    
    // Start Kafka consumer in background
    tokio::spawn(async move {
        kafka_consumer.start().await;
    });

    // Initialize services
    let shipping_service = Arc::new(services::ShippingService::new(
        shipping_repo.clone(),
    ));

    log::info!("Shipping Service starting on port {}", port);

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(shipping_service.clone()))
            .app_data(web::Data::new(config.clone()))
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
                        web::scope("/shipping")
                            .route("", web::post().to(handlers::create_shipment))
                            .route("/{id}", web::get().to(handlers::get_shipment))
                            .route("/{id}", web::put().to(handlers::update_shipment))
                            .route("/{id}/status", web::put().to(handlers::update_shipment_status))
                            .route("/{id}/track", web::get().to(handlers::track_shipment))
                            .route("/{id}/events", web::post().to(handlers::add_shipping_event))
                            .route("/order/{order_id}", web::get().to(handlers::get_shipment_by_order))
                            .route("/calculate", web::post().to(handlers::calculate_shipping))
                            .route("/carriers", web::get().to(handlers::get_carriers))
                            .route("/methods", web::get().to(handlers::get_shipping_methods))
                    ),
            )
            .route("/health", web::get().to(handlers::health_check))
    })
    .bind(("0.0.0.0", port))?
    .run()
    .await
}