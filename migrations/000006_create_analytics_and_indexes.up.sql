-- Additional performance indexes

-- Composite indexes for common queries
CREATE INDEX idx_events_status_start_time ON events(status, start_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_events_organizer_status ON events(organizer_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_tickets_event_status ON tickets(event_id, status);
CREATE INDEX idx_tickets_user_status ON tickets(user_id, status);
CREATE INDEX idx_orders_user_status ON orders(user_id, status);
CREATE INDEX idx_orders_event_status ON orders(event_id, status);

-- Partial indexes for active records
CREATE INDEX idx_active_events ON events(start_time) WHERE status = 'published' AND deleted_at IS NULL;
CREATE INDEX idx_available_ticket_types ON event_ticket_types(event_id)
    WHERE is_active = true AND quantity_sold < quantity;

-- Create analytics views

-- Event sales summary view
CREATE OR REPLACE VIEW event_sales_summary AS
SELECT
    e.id AS event_id,
    e.title AS event_title,
    e.start_time,
    COUNT(DISTINCT o.id) AS total_orders,
    COUNT(DISTINCT t.id) AS total_tickets_sold,
    COALESCE(SUM(o.total_amount), 0) AS total_revenue,
    COALESCE(AVG(o.total_amount), 0) AS average_order_value,
    MAX(o.created_at) AS last_sale_time
FROM events e
LEFT JOIN orders o ON e.id = o.event_id AND o.status = 'completed'
LEFT JOIN tickets t ON e.id = t.event_id AND t.status = 'purchased'
WHERE e.deleted_at IS NULL
GROUP BY e.id, e.title, e.start_time;

-- Ticket type availability view
CREATE OR REPLACE VIEW ticket_availability AS
SELECT
    e.id AS event_id,
    e.title AS event_title,
    e.status AS event_status,
    e.start_time,
    ett.id AS ticket_type_id,
    ett.name AS ticket_type_name,
    ett.price,
    ett.quantity AS total_quantity,
    ett.quantity_sold,
    ett.quantity_reserved,
    (ett.quantity - ett.quantity_sold - ett.quantity_reserved) AS available_quantity,
    ROUND((ett.quantity_sold::DECIMAL / ett.quantity * 100), 2) AS sold_percentage
FROM events e
JOIN event_ticket_types ett ON e.id = ett.event_id
WHERE e.deleted_at IS NULL AND ett.is_active = true;

-- User purchase history view
CREATE OR REPLACE VIEW user_purchase_history AS
SELECT
    u.id AS user_id,
    u.email,
    u.first_name,
    u.last_name,
    COUNT(DISTINCT o.id) AS total_orders,
    COUNT(DISTINCT t.id) AS total_tickets,
    COALESCE(SUM(o.total_amount), 0) AS lifetime_value,
    MIN(o.created_at) AS first_purchase_date,
    MAX(o.created_at) AS last_purchase_date
FROM users u
LEFT JOIN orders o ON u.id = o.user_id AND o.status = 'completed'
LEFT JOIN tickets t ON u.id = t.user_id AND t.status = 'purchased'
WHERE u.deleted_at IS NULL
GROUP BY u.id, u.email, u.first_name, u.last_name;

-- Daily sales metrics view
CREATE OR REPLACE VIEW daily_sales_metrics AS
SELECT
    DATE(o.created_at) AS sale_date,
    COUNT(DISTINCT o.id) AS orders_count,
    COUNT(DISTINCT o.user_id) AS unique_customers,
    COUNT(DISTINCT t.id) AS tickets_sold,
    COALESCE(SUM(o.total_amount), 0) AS total_revenue,
    COALESCE(AVG(o.total_amount), 0) AS average_order_value
FROM orders o
LEFT JOIN tickets t ON o.id = t.order_id
WHERE o.status = 'completed'
GROUP BY DATE(o.created_at)
ORDER BY sale_date DESC;

-- Popular events view
CREATE OR REPLACE VIEW popular_events AS
SELECT
    e.id,
    e.title,
    e.category,
    e.start_time,
    e.is_featured,
    v.name AS venue_name,
    v.city AS venue_city,
    COUNT(DISTINCT t.id) AS tickets_sold,
    COUNT(DISTINCT o.id) AS orders_count,
    COALESCE(SUM(o.total_amount), 0) AS total_revenue
FROM events e
JOIN venues v ON e.venue_id = v.id
LEFT JOIN tickets t ON e.id = t.event_id AND t.status = 'purchased'
LEFT JOIN orders o ON e.id = o.event_id AND o.status = 'completed'
WHERE e.deleted_at IS NULL
    AND e.status = 'published'
    AND e.start_time > NOW()
GROUP BY e.id, e.title, e.category, e.start_time, e.is_featured, v.name, v.city
ORDER BY tickets_sold DESC;

-- Create materialized view for event inventory (for better performance)
CREATE MATERIALIZED VIEW event_inventory_summary AS
SELECT
    e.id AS event_id,
    e.title,
    e.status,
    e.start_time,
    COUNT(DISTINCT ett.id) AS ticket_types_count,
    SUM(ett.quantity) AS total_capacity,
    SUM(ett.quantity_sold) AS total_sold,
    SUM(ett.quantity_reserved) AS total_reserved,
    SUM(ett.quantity - ett.quantity_sold - ett.quantity_reserved) AS total_available,
    ROUND((SUM(ett.quantity_sold)::DECIMAL / NULLIF(SUM(ett.quantity), 0) * 100), 2) AS overall_sold_percentage
FROM events e
JOIN event_ticket_types ett ON e.id = ett.event_id
WHERE e.deleted_at IS NULL AND ett.is_active = true
GROUP BY e.id, e.title, e.status, e.start_time;

CREATE UNIQUE INDEX idx_event_inventory_summary_event_id ON event_inventory_summary(event_id);

-- Function to refresh materialized views
CREATE OR REPLACE FUNCTION refresh_inventory_summary()
RETURNS VOID AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY event_inventory_summary;
END;
$$ LANGUAGE plpgsql;

-- Create audit log table for important operations
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    action VARCHAR(20) NOT NULL,
    old_data JSONB,
    new_data JSONB,
    user_id UUID REFERENCES users(id),
    ip_address INET,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_audit_action CHECK (action IN ('INSERT', 'UPDATE', 'DELETE'))
);

CREATE INDEX idx_audit_logs_table_name ON audit_logs(table_name);
CREATE INDEX idx_audit_logs_record_id ON audit_logs(record_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);

-- Audit trigger function for orders
CREATE OR REPLACE FUNCTION audit_orders()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO audit_logs (table_name, record_id, action, old_data)
        VALUES ('orders', OLD.id, 'DELETE', row_to_json(OLD)::JSONB);
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_logs (table_name, record_id, action, old_data, new_data)
        VALUES ('orders', NEW.id, 'UPDATE', row_to_json(OLD)::JSONB, row_to_json(NEW)::JSONB);
        RETURN NEW;
    ELSIF TG_OP = 'INSERT' THEN
        INSERT INTO audit_logs (table_name, record_id, action, new_data)
        VALUES ('orders', NEW.id, 'INSERT', row_to_json(NEW)::JSONB);
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER orders_audit_trigger
    AFTER INSERT OR UPDATE OR DELETE ON orders
    FOR EACH ROW EXECUTE FUNCTION audit_orders();

-- Audit trigger for refunds
CREATE OR REPLACE FUNCTION audit_refunds()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO audit_logs (table_name, record_id, action, new_data)
        VALUES ('refunds', NEW.id, 'INSERT', row_to_json(NEW)::JSONB);
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_logs (table_name, record_id, action, old_data, new_data)
        VALUES ('refunds', NEW.id, 'UPDATE', row_to_json(OLD)::JSONB, row_to_json(NEW)::JSONB);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER refunds_audit_trigger
    AFTER INSERT OR UPDATE ON refunds
    FOR EACH ROW EXECUTE FUNCTION audit_refunds();

-- Create notification_queue table for async notifications
CREATE TABLE IF NOT EXISTS notification_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    notification_type VARCHAR(50) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    recipient VARCHAR(255) NOT NULL,
    subject VARCHAR(255),
    body TEXT NOT NULL,
    metadata JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    scheduled_for TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_notification_channel CHECK (channel IN ('email', 'sms', 'push')),
    CONSTRAINT chk_notification_status CHECK (status IN ('pending', 'processing', 'sent', 'failed', 'cancelled'))
);

CREATE INDEX idx_notification_queue_status ON notification_queue(status, scheduled_for);
CREATE INDEX idx_notification_queue_user_id ON notification_queue(user_id);
CREATE INDEX idx_notification_queue_created_at ON notification_queue(created_at DESC);
