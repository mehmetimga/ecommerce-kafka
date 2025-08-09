mod config;
mod models;
mod handlers;
mod services;
mod error;
mod kafka;
mod templates;

use actix_cors::Cors;
use actix_web::{middleware::Logger, web, App, HttpServer};
use std::sync::Arc;

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    dotenv::dotenv().ok();
    env_logger::init_from_env(env_logger::Env::new().default_filter_or("info"));

    let config = config::Config::from_env();
    let port = config.port;

    // Initialize services
    let email_service = Arc::new(services::EmailService::new(&config));
    let sms_service = Arc::new(services::SmsService::new(&config));
    let push_service = Arc::new(services::PushService::new(&config));
    let template_service = Arc::new(templates::TemplateService::new());

    let notification_service = Arc::new(services::NotificationService::new(
        email_service.clone(),
        sms_service.clone(),
        push_service.clone(),
        template_service.clone(),
    ));

    // Initialize Kafka consumer
    let kafka_consumer = kafka::KafkaConsumer::new(
        &config.kafka_brokers,
        notification_service.clone(),
    );
    
    // Start Kafka consumer in background
    tokio::spawn(async move {
        kafka_consumer.start().await;
    });

    log::info!("Notification Service starting on port {}", port);

    HttpServer::new(move || {
        App::new()
            .app_data(web::Data::new(notification_service.clone()))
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
                        web::scope("/notifications")
                            .route("/send", web::post().to(handlers::send_notification))
                            .route("/email", web::post().to(handlers::send_email))
                            .route("/sms", web::post().to(handlers::send_sms))
                            .route("/push", web::post().to(handlers::send_push))
                            .route("/bulk", web::post().to(handlers::send_bulk))
                            .route("/templates", web::get().to(handlers::list_templates))
                            .route("/test", web::post().to(handlers::test_notification))
                    ),
            )
            .route("/health", web::get().to(handlers::health_check))
    })
    .bind(("0.0.0.0", port))?
    .run()
    .await
}