use crate::error::ShippingError;
use crate::models::*;
use crate::repository::ShippingRepository;
use bigdecimal::BigDecimal;
use chrono::Utc;
use std::sync::Arc;

pub struct ShippingService {
    repository: Arc<ShippingRepository>,
}

impl ShippingService {
    pub fn new(repository: Arc<ShippingRepository>) -> Self {
        Self { repository }
    }

    pub async fn create_shipment(&self, request: CreateShipmentRequest) -> Result<Shipment, ShippingError> {
        let tracking_number = Shipment::generate_tracking_number(&request.carrier);
        let estimated_delivery = Shipment::calculate_estimated_delivery(&request.service_type);
        
        let shipment = Shipment {
            id: 0,
            order_id: request.order_id,
            tracking_number: Some(tracking_number),
            carrier: Some(request.carrier),
            service_type: Some(request.service_type),
            status: ShipmentStatus::Pending,
            estimated_delivery: Some(estimated_delivery),
            actual_delivery: None,
            shipping_address: serde_json::to_value(&request.shipping_address)?,
            shipping_cost: Some(BigDecimal::from(10)), // Calculate based on actual rates
            weight: request.weight.map(|w| BigDecimal::from(w as i64)),
            dimensions: request.dimensions.map(|d| serde_json::to_value(&d).unwrap()),
            created_at: Utc::now(),
            updated_at: Utc::now(),
            shipped_at: None,
            delivered_at: None,
        };

        let created = self.repository.create_shipment(&shipment).await?;

        // Create initial event
        let event = ShippingEvent {
            id: 0,
            shipment_id: created.id,
            event_type: "shipment_created".to_string(),
            event_description: Some("Shipment has been created".to_string()),
            location: None,
            event_timestamp: Utc::now(),
            created_at: Utc::now(),
        };
        self.repository.create_shipping_event(&event).await?;

        Ok(created)
    }

    pub async fn get_shipment(&self, id: i32) -> Result<Shipment, ShippingError> {
        self.repository.get_shipment_by_id(id).await
    }

    pub async fn get_shipment_by_order(&self, order_id: i32) -> Result<Shipment, ShippingError> {
        self.repository.get_shipment_by_order(order_id).await
    }

    pub async fn update_shipment(&self, id: i32, request: UpdateShipmentRequest) -> Result<Shipment, ShippingError> {
        let mut shipment = self.repository.get_shipment_by_id(id).await?;

        if let Some(carrier) = request.carrier {
            shipment.carrier = Some(carrier);
        }
        if let Some(service_type) = request.service_type {
            shipment.service_type = Some(service_type);
        }
        if let Some(tracking_number) = request.tracking_number {
            shipment.tracking_number = Some(tracking_number);
        }
        if let Some(estimated_delivery) = request.estimated_delivery {
            shipment.estimated_delivery = Some(estimated_delivery);
        }
        if let Some(status) = request.status {
            shipment.status = status;
        }

        self.repository.update_shipment(id, &shipment).await
    }

    pub async fn update_shipment_status(
        &self,
        id: i32,
        request: UpdateShipmentStatusRequest,
    ) -> Result<Shipment, ShippingError> {
        let updated = self.repository.update_shipment_status(id, request.status.clone()).await?;

        // Create status update event
        let event_type = match request.status {
            ShipmentStatus::Processing => "processing",
            ShipmentStatus::Shipped => "shipped",
            ShipmentStatus::InTransit => "in_transit",
            ShipmentStatus::OutForDelivery => "out_for_delivery",
            ShipmentStatus::Delivered => "delivered",
            ShipmentStatus::Failed => "delivery_failed",
            ShipmentStatus::Returned => "returned",
            _ => "status_updated",
        };

        let event = ShippingEvent {
            id: 0,
            shipment_id: id,
            event_type: event_type.to_string(),
            event_description: request.notes,
            location: request.location,
            event_timestamp: Utc::now(),
            created_at: Utc::now(),
        };
        self.repository.create_shipping_event(&event).await?;

        Ok(updated)
    }

    pub async fn track_shipment(&self, id: i32) -> Result<TrackingInfo, ShippingError> {
        let shipment = self.repository.get_shipment_by_id(id).await?;
        let events = self.repository.get_shipping_events(id).await?;

        let current_location = events.first().and_then(|e| e.location.clone());

        Ok(TrackingInfo {
            tracking_number: shipment.tracking_number.unwrap_or_default(),
            carrier: shipment.carrier.unwrap_or_default(),
            status: shipment.status,
            current_location,
            estimated_delivery: shipment.estimated_delivery,
            events,
        })
    }

    pub async fn add_shipping_event(
        &self,
        shipment_id: i32,
        request: AddShippingEventRequest,
    ) -> Result<ShippingEvent, ShippingError> {
        // Verify shipment exists
        self.repository.get_shipment_by_id(shipment_id).await?;

        let event = ShippingEvent {
            id: 0,
            shipment_id,
            event_type: request.event_type,
            event_description: request.event_description,
            location: request.location,
            event_timestamp: request.event_timestamp.unwrap_or_else(Utc::now),
            created_at: Utc::now(),
        };

        self.repository.create_shipping_event(&event).await
    }

    pub async fn calculate_shipping(&self, request: CalculateShippingRequest) -> Result<Vec<ShippingRate>, ShippingError> {
        // Calculate distance (simplified - in production would use real geocoding)
        let distance = 500.0; // Mock distance in km

        let carriers = vec![
            ("FedEx", vec!["overnight", "priority", "standard"]),
            ("UPS", vec!["express", "ground", "economy"]),
            ("USPS", vec!["priority", "standard"]),
        ];

        let mut rates = Vec::new();

        for (carrier, services) in carriers {
            for service in services {
                let cost = Shipment::calculate_shipping_cost(
                    request.weight,
                    request.dimensions.as_ref(),
                    service,
                    distance,
                );

                let estimated_days = match service {
                    "overnight" | "express" => 1,
                    "priority" => 2,
                    "standard" | "ground" => 5,
                    "economy" => 7,
                    _ => 5,
                };

                rates.push(ShippingRate {
                    carrier: carrier.to_string(),
                    service_type: service.to_string(),
                    cost,
                    estimated_days,
                    guaranteed: service == "overnight" || service == "express",
                });
            }
        }

        rates.sort_by(|a, b| a.cost.cmp(&b.cost));
        Ok(rates)
    }

    pub fn get_carriers() -> Vec<Carrier> {
        vec![
            Carrier {
                id: "fedex".to_string(),
                name: "FedEx".to_string(),
                code: "FEDEX".to_string(),
                tracking_url: "https://www.fedex.com/fedextrack/?trknbr=".to_string(),
                active: true,
            },
            Carrier {
                id: "ups".to_string(),
                name: "UPS".to_string(),
                code: "UPS".to_string(),
                tracking_url: "https://www.ups.com/track?tracknum=".to_string(),
                active: true,
            },
            Carrier {
                id: "usps".to_string(),
                name: "USPS".to_string(),
                code: "USPS".to_string(),
                tracking_url: "https://tools.usps.com/go/TrackConfirmAction?tLabels=".to_string(),
                active: true,
            },
            Carrier {
                id: "dhl".to_string(),
                name: "DHL".to_string(),
                code: "DHL".to_string(),
                tracking_url: "https://www.dhl.com/en/express/tracking.html?AWB=".to_string(),
                active: false,
            },
        ]
    }

    pub fn get_shipping_methods() -> Vec<ShippingMethod> {
        vec![
            ShippingMethod {
                id: "fedex-overnight".to_string(),
                name: "FedEx Overnight".to_string(),
                carrier: "FedEx".to_string(),
                service_type: "overnight".to_string(),
                estimated_days_min: 1,
                estimated_days_max: 1,
                base_cost: BigDecimal::from(25),
                active: true,
            },
            ShippingMethod {
                id: "fedex-priority".to_string(),
                name: "FedEx Priority".to_string(),
                carrier: "FedEx".to_string(),
                service_type: "priority".to_string(),
                estimated_days_min: 2,
                estimated_days_max: 3,
                base_cost: BigDecimal::from(15),
                active: true,
            },
            ShippingMethod {
                id: "ups-ground".to_string(),
                name: "UPS Ground".to_string(),
                carrier: "UPS".to_string(),
                service_type: "ground".to_string(),
                estimated_days_min: 3,
                estimated_days_max: 5,
                base_cost: BigDecimal::from(10),
                active: true,
            },
            ShippingMethod {
                id: "usps-standard".to_string(),
                name: "USPS Standard".to_string(),
                carrier: "USPS".to_string(),
                service_type: "standard".to_string(),
                estimated_days_min: 5,
                estimated_days_max: 7,
                base_cost: BigDecimal::from(5),
                active: true,
            },
        ]
    }
}