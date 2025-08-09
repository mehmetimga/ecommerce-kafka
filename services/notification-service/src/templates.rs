use crate::error::NotificationError;
use crate::models::{NotificationType, Template};
use handlebars::Handlebars;
use std::collections::HashMap;

pub struct TemplateService {
    handlebars: Handlebars<'static>,
    templates: HashMap<String, Template>,
}

pub struct RenderedTemplate {
    pub subject: Option<String>,
    pub content: String,
}

impl TemplateService {
    pub fn new() -> Self {
        let mut handlebars = Handlebars::new();
        let mut templates = HashMap::new();

        // Register templates
        Self::register_email_templates(&mut handlebars, &mut templates);
        Self::register_sms_templates(&mut handlebars, &mut templates);
        Self::register_push_templates(&mut handlebars, &mut templates);

        Self {
            handlebars,
            templates,
        }
    }

    fn register_email_templates(handlebars: &mut Handlebars, templates: &mut HashMap<String, Template>) {
        // Order confirmation template
        let order_confirmation = r#"
        <h2>Order Confirmation</h2>
        <p>Dear {{customer_name}},</p>
        <p>Thank you for your order!</p>
        <p>Order ID: <strong>{{order_id}}</strong></p>
        <p>Total: <strong>${{total_price}}</strong></p>
        <p>Items: {{items_count}}</p>
        <p>We'll send you another email when your order ships.</p>
        <br>
        <p>Best regards,<br>E-Commerce Team</p>
        "#;
        
        handlebars.register_template_string("order_confirmation", order_confirmation).unwrap();
        templates.insert("order_confirmation".to_string(), Template {
            id: "order_confirmation".to_string(),
            name: "Order Confirmation".to_string(),
            subject: Some("Order Confirmation - #{{order_id}}".to_string()),
            content: order_confirmation.to_string(),
            notification_type: NotificationType::Email,
            variables: vec!["customer_name", "order_id", "total_price", "items_count"]
                .iter().map(|s| s.to_string()).collect(),
        });

        // Order shipped template
        let order_shipped = r#"
        <h2>Your Order Has Been Shipped!</h2>
        <p>Dear {{customer_name}},</p>
        <p>Good news! Your order #{{order_id}} has been shipped.</p>
        <p>Tracking Number: <strong>{{tracking_number}}</strong></p>
        <p>Carrier: {{carrier}}</p>
        <p>Estimated Delivery: {{estimated_delivery}}</p>
        <p>Track your package: <a href="{{tracking_url}}">Click here</a></p>
        <br>
        <p>Best regards,<br>E-Commerce Team</p>
        "#;
        
        handlebars.register_template_string("order_shipped", order_shipped).unwrap();
        templates.insert("order_shipped".to_string(), Template {
            id: "order_shipped".to_string(),
            name: "Order Shipped".to_string(),
            subject: Some("Your Order Has Been Shipped - #{{order_id}}".to_string()),
            content: order_shipped.to_string(),
            notification_type: NotificationType::Email,
            variables: vec!["customer_name", "order_id", "tracking_number", "carrier", "estimated_delivery", "tracking_url"]
                .iter().map(|s| s.to_string()).collect(),
        });

        // Order delivered template
        let order_delivered = r#"
        <h2>Your Order Has Been Delivered!</h2>
        <p>Dear {{customer_name}},</p>
        <p>Your order #{{order_id}} has been successfully delivered.</p>
        <p>We hope you enjoy your purchase!</p>
        <p>Please take a moment to rate your experience.</p>
        <br>
        <p>Best regards,<br>E-Commerce Team</p>
        "#;
        
        handlebars.register_template_string("order_delivered", order_delivered).unwrap();
        templates.insert("order_delivered".to_string(), Template {
            id: "order_delivered".to_string(),
            name: "Order Delivered".to_string(),
            subject: Some("Your Order Has Been Delivered - #{{order_id}}".to_string()),
            content: order_delivered.to_string(),
            notification_type: NotificationType::Email,
            variables: vec!["customer_name", "order_id"]
                .iter().map(|s| s.to_string()).collect(),
        });

        // Low stock alert template
        let low_stock_alert = r#"
        <h2>Low Stock Alert</h2>
        <p>Product: <strong>{{product_name}}</strong> (ID: {{product_id}})</p>
        <p>Current Stock: <strong>{{available_quantity}}</strong></p>
        <p>Reorder Point: <strong>{{reorder_point}}</strong></p>
        <p style="color: red;">Immediate action required to restock this product.</p>
        <br>
        <p>E-Commerce Inventory System</p>
        "#;
        
        handlebars.register_template_string("low_stock_alert", low_stock_alert).unwrap();
        templates.insert("low_stock_alert".to_string(), Template {
            id: "low_stock_alert".to_string(),
            name: "Low Stock Alert".to_string(),
            subject: Some("Low Stock Alert: {{product_name}}".to_string()),
            content: low_stock_alert.to_string(),
            notification_type: NotificationType::Email,
            variables: vec!["product_name", "product_id", "available_quantity", "reorder_point"]
                .iter().map(|s| s.to_string()).collect(),
        });

        // Welcome email template
        let welcome_email = r#"
        <h2>Welcome to E-Commerce Platform!</h2>
        <p>Dear {{name}},</p>
        <p>Thank you for joining our community!</p>
        <p>Your account has been successfully created with email: {{email}}</p>
        <p>Start shopping now and enjoy exclusive offers!</p>
        <br>
        <p>Best regards,<br>E-Commerce Team</p>
        "#;
        
        handlebars.register_template_string("welcome_email", welcome_email).unwrap();
        templates.insert("welcome_email".to_string(), Template {
            id: "welcome_email".to_string(),
            name: "Welcome Email".to_string(),
            subject: Some("Welcome to E-Commerce Platform!".to_string()),
            content: welcome_email.to_string(),
            notification_type: NotificationType::Email,
            variables: vec!["name", "email"]
                .iter().map(|s| s.to_string()).collect(),
        });
    }

    fn register_sms_templates(handlebars: &mut Handlebars, templates: &mut HashMap<String, Template>) {
        // Order confirmation SMS
        let order_confirmation_sms = "Your order #{{order_id}} has been confirmed. Total: ${{total_price}}. Thank you for your purchase!";
        
        handlebars.register_template_string("order_confirmation_sms", order_confirmation_sms).unwrap();
        templates.insert("order_confirmation_sms".to_string(), Template {
            id: "order_confirmation_sms".to_string(),
            name: "Order Confirmation SMS".to_string(),
            subject: None,
            content: order_confirmation_sms.to_string(),
            notification_type: NotificationType::Sms,
            variables: vec!["order_id", "total_price"]
                .iter().map(|s| s.to_string()).collect(),
        });

        // Delivery SMS
        let delivery_sms = "Your order #{{order_id}} is out for delivery. Track: {{tracking_number}}";
        
        handlebars.register_template_string("delivery_sms", delivery_sms).unwrap();
        templates.insert("delivery_sms".to_string(), Template {
            id: "delivery_sms".to_string(),
            name: "Delivery SMS".to_string(),
            subject: None,
            content: delivery_sms.to_string(),
            notification_type: NotificationType::Sms,
            variables: vec!["order_id", "tracking_number"]
                .iter().map(|s| s.to_string()).collect(),
        });
    }

    fn register_push_templates(handlebars: &mut Handlebars, templates: &mut HashMap<String, Template>) {
        // Order update push
        let order_update_push = "Order #{{order_id}} status: {{status}}";
        
        handlebars.register_template_string("order_update_push", order_update_push).unwrap();
        templates.insert("order_update_push".to_string(), Template {
            id: "order_update_push".to_string(),
            name: "Order Update Push".to_string(),
            subject: Some("Order Update".to_string()),
            content: order_update_push.to_string(),
            notification_type: NotificationType::Push,
            variables: vec!["order_id", "status"]
                .iter().map(|s| s.to_string()).collect(),
        });
    }

    pub fn render(&self, template_name: &str, data: &HashMap<String, String>) -> Result<RenderedTemplate, NotificationError> {
        let template = self.templates.get(template_name)
            .ok_or_else(|| NotificationError::NotFound(format!("Template {} not found", template_name)))?;

        let content = self.handlebars.render(template_name, data)
            .map_err(|e| NotificationError::InternalError(e.to_string()))?;

        let subject = if let Some(subj) = &template.subject {
            Some(self.handlebars.render_template(subj, data)
                .map_err(|e| NotificationError::InternalError(e.to_string()))?)
        } else {
            None
        };

        Ok(RenderedTemplate {
            subject,
            content,
        })
    }

    pub fn list_templates(&self) -> Vec<Template> {
        self.templates.values().cloned().collect()
    }

    pub fn get_template(&self, name: &str) -> Option<&Template> {
        self.templates.get(name)
    }
}