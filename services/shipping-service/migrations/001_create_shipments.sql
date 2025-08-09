-- Create custom types
CREATE TYPE shipment_status AS ENUM (
    'pending', 'processing', 'shipped', 'in_transit', 
    'out_for_delivery', 'delivered', 'failed', 'returned'
);

-- Create shipments table
CREATE TABLE IF NOT EXISTS shipments (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL,
    tracking_number VARCHAR(100) UNIQUE,
    carrier VARCHAR(100),
    service_type VARCHAR(100),
    status shipment_status DEFAULT 'pending',
    estimated_delivery TIMESTAMPTZ,
    actual_delivery TIMESTAMPTZ,
    shipping_address JSONB NOT NULL,
    shipping_cost DECIMAL(10,2),
    weight DECIMAL(10,2),
    dimensions JSONB,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    shipped_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ
);

-- Create shipping_events table
CREATE TABLE IF NOT EXISTS shipping_events (
    id SERIAL PRIMARY KEY,
    shipment_id INTEGER REFERENCES shipments(id) ON DELETE CASCADE,
    event_type VARCHAR(100) NOT NULL,
    event_description TEXT,
    location VARCHAR(255),
    event_timestamp TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX idx_shipments_order_id ON shipments(order_id);
CREATE INDEX idx_shipments_tracking_number ON shipments(tracking_number);
CREATE INDEX idx_shipments_status ON shipments(status);
CREATE INDEX idx_shipments_created_at ON shipments(created_at);
CREATE INDEX idx_shipping_events_shipment_id ON shipping_events(shipment_id);
CREATE INDEX idx_shipping_events_timestamp ON shipping_events(event_timestamp);

-- Create update trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_shipments_updated_at BEFORE UPDATE
    ON shipments FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();