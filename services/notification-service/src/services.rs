use crate::config::Config;
use crate::error::NotificationError;
use crate::models::*;
use crate::templates::TemplateService;
use chrono::Utc;
use lettre::message::{header, MultiPart, SinglePart};
use lettre::transport::smtp::authentication::Credentials;
use lettre::{Message, SmtpTransport, Transport};
use std::collections::HashMap;
use std::sync::Arc;
use uuid::Uuid;

pub struct NotificationService {
    email_service: Arc<EmailService>,
    sms_service: Arc<SmsService>,
    push_service: Arc<PushService>,
    template_service: Arc<TemplateService>,
}

impl NotificationService {
    pub fn new(
        email_service: Arc<EmailService>,
        sms_service: Arc<SmsService>,
        push_service: Arc<PushService>,
        template_service: Arc<TemplateService>,
    ) -> Self {
        Self {
            email_service,
            sms_service,
            push_service,
            template_service,
        }
    }

    pub async fn send_notification(&self, request: NotificationRequest) -> Result<NotificationResponse, NotificationError> {
        // Render template
        let rendered = self.template_service.render(&request.template, &request.data)?;

        match request.notification_type {
            NotificationType::Email => {
                if let Some(email) = request.recipient.email {
                    self.email_service.send_email(EmailRequest {
                        to: email,
                        subject: rendered.subject.unwrap_or_default(),
                        template: request.template,
                        data: request.data,
                        cc: None,
                        bcc: None,
                        attachments: None,
                    }).await
                } else {
                    Err(NotificationError::BadRequest("Email address required".to_string()))
                }
            }
            NotificationType::Sms => {
                if let Some(phone) = request.recipient.phone {
                    self.sms_service.send_sms(SmsRequest {
                        to: phone,
                        message: rendered.content,
                    }).await
                } else {
                    Err(NotificationError::BadRequest("Phone number required".to_string()))
                }
            }
            NotificationType::Push => {
                if let Some(device_token) = request.recipient.device_token {
                    self.push_service.send_push(PushRequest {
                        device_token,
                        title: rendered.subject.unwrap_or_default(),
                        body: rendered.content,
                        data: Some(request.data),
                        badge: None,
                        sound: Some("default".to_string()),
                    }).await
                } else {
                    Err(NotificationError::BadRequest("Device token required".to_string()))
                }
            }
            NotificationType::InApp => {
                // In-app notifications would be stored in database
                Ok(NotificationResponse {
                    success: true,
                    message: "In-app notification created".to_string(),
                    notification_id: Some(Uuid::new_v4().to_string()),
                    delivered_at: Some(Utc::now()),
                })
            }
        }
    }

    pub async fn send_bulk(&self, request: BulkNotificationRequest) -> Result<Vec<NotificationResponse>, NotificationError> {
        let mut results = Vec::new();

        for recipient in request.recipients {
            let notification = NotificationRequest {
                recipient,
                notification_type: request.notification_type.clone(),
                template: request.template.clone(),
                data: request.data.clone(),
                priority: request.priority.clone(),
                schedule_at: None,
            };

            let result = self.send_notification(notification).await.unwrap_or_else(|e| {
                NotificationResponse {
                    success: false,
                    message: e.to_string(),
                    notification_id: None,
                    delivered_at: None,
                }
            });

            results.push(result);
        }

        Ok(results)
    }

    pub async fn handle_order_created(&self, event: OrderEvent) -> Result<(), NotificationError> {
        if let Some(email) = event.user_email {
            let mut data = HashMap::new();
            data.insert("order_id".to_string(), event.order_id);
            data.insert("total_price".to_string(), event.total_price);
            data.insert("items_count".to_string(), event.items.len().to_string());

            let notification = NotificationRequest::new_email(
                email,
                "order_confirmation".to_string(),
                data,
            );

            self.send_notification(notification).await?;
        }

        Ok(())
    }

    pub async fn handle_order_shipped(&self, event: ShippingEvent) -> Result<(), NotificationError> {
        let mut data = HashMap::new();
        data.insert("order_id".to_string(), event.order_id);
        data.insert("tracking_number".to_string(), event.tracking_number);
        data.insert("carrier".to_string(), event.carrier);
        
        if let Some(delivery) = event.estimated_delivery {
            data.insert("estimated_delivery".to_string(), delivery.to_string());
        }

        // Send notification based on user preferences
        // For demo, we'll just log it
        log::info!("Order shipped notification prepared for user {}", event.user_id);

        Ok(())
    }

    pub async fn handle_low_stock_alert(&self, event: StockEvent) -> Result<(), NotificationError> {
        // Send to admin
        let mut data = HashMap::new();
        data.insert("product_id".to_string(), event.product_id.to_string());
        data.insert("product_name".to_string(), event.product_name);
        data.insert("available_quantity".to_string(), event.available_quantity.to_string());
        data.insert("reorder_point".to_string(), event.reorder_point.to_string());

        // In production, fetch admin emails from database
        let admin_email = "admin@example.com".to_string();

        let notification = NotificationRequest::new_email(
            admin_email,
            "low_stock_alert".to_string(),
            data,
        );

        self.send_notification(notification).await?;

        Ok(())
    }
}

pub struct EmailService {
    config: Config,
}

impl EmailService {
    pub fn new(config: &Config) -> Self {
        Self {
            config: config.clone(),
        }
    }

    pub async fn send_email(&self, request: EmailRequest) -> Result<NotificationResponse, NotificationError> {
        let email = Message::builder()
            .from(format!("{} <{}>", self.config.smtp_from_name, self.config.smtp_from_email).parse().unwrap())
            .to(request.to.parse().unwrap())
            .subject(&request.subject)
            .multipart(
                MultiPart::alternative()
                    .singlepart(
                        SinglePart::builder()
                            .header(header::ContentType::TEXT_PLAIN)
                            .body(request.template.clone())
                    )
                    .singlepart(
                        SinglePart::builder()
                            .header(header::ContentType::TEXT_HTML)
                            .body(format!("<html><body>{}</body></html>", request.template))
                    )
            )
            .map_err(|e| NotificationError::InternalError(e.to_string()))?;

        let creds = Credentials::new(
            self.config.smtp_username.clone(),
            self.config.smtp_password.clone(),
        );

        let mailer = SmtpTransport::starttls_relay(&self.config.smtp_host)
            .unwrap()
            .credentials(creds)
            .build();

        match mailer.send(&email) {
            Ok(_) => Ok(NotificationResponse {
                success: true,
                message: "Email sent successfully".to_string(),
                notification_id: Some(Uuid::new_v4().to_string()),
                delivered_at: Some(Utc::now()),
            }),
            Err(e) => Err(NotificationError::InternalError(e.to_string())),
        }
    }
}

pub struct SmsService {
    config: Config,
}

impl SmsService {
    pub fn new(config: &Config) -> Self {
        Self {
            config: config.clone(),
        }
    }

    pub async fn send_sms(&self, request: SmsRequest) -> Result<NotificationResponse, NotificationError> {
        // In production, integrate with Twilio or other SMS provider
        log::info!("Sending SMS to {}: {}", request.to, request.message);

        // Mock response for development
        Ok(NotificationResponse {
            success: true,
            message: "SMS sent successfully".to_string(),
            notification_id: Some(Uuid::new_v4().to_string()),
            delivered_at: Some(Utc::now()),
        })
    }
}

pub struct PushService {
    config: Config,
}

impl PushService {
    pub fn new(config: &Config) -> Self {
        Self {
            config: config.clone(),
        }
    }

    pub async fn send_push(&self, request: PushRequest) -> Result<NotificationResponse, NotificationError> {
        // In production, integrate with FCM/APNS
        log::info!("Sending push notification to {}: {}", request.device_token, request.title);

        // Mock response for development
        Ok(NotificationResponse {
            success: true,
            message: "Push notification sent successfully".to_string(),
            notification_id: Some(Uuid::new_v4().to_string()),
            delivered_at: Some(Utc::now()),
        })
    }
}