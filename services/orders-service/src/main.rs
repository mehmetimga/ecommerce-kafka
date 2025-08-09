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
use tokio::sync::RwLock;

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
    let order_repo = Arc::new(repository::OrderRepository::new(pool.clone()));
    
    // Initialize Kafka producer
    let kafka_producer = Arc::new(RwLock::new(
        kafka::KafkaProducer::new(&config.kafka_brokers)
            .expect("Failed to create Kafka producer")
    ));

    // Initialize services
    let order_service = Arc::new(services::OrderService::new(
        order_repo.clone(),
        kafka_producer.clone(),
    ));

    log::info!("Orders Service starting on port {}", port);

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(order_service.clone()))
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
                        web::scope("/orders")
                            .route("", web::get().to(handlers::list_orders))
                            .route("", web::post().to(handlers::create_order))
                            .route("/{id}", web::get().to(handlers::get_order))
                            .route("/{id}", web::put().to(handlers::update_order))
                            .route("/{id}/cancel", web::post().to(handlers::cancel_order))
                            .route("/{id}/status", web::put().to(handlers::update_order_status))
                            .route("/user/{user_id}", web::get().to(handlers::get_user_orders))
                    ),
            )
            .route("/health", web::get().to(handlers::health_check))
    })
    .bind(("0.0.0.0", port))?
    .run()
    .await
}