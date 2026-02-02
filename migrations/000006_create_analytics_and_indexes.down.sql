-- Drop notification queue
DROP TABLE IF EXISTS notification_queue;

-- Drop audit triggers
DROP TRIGGER IF EXISTS refunds_audit_trigger ON refunds;
DROP TRIGGER IF EXISTS orders_audit_trigger ON orders;

-- Drop audit functions
DROP FUNCTION IF EXISTS audit_refunds();
DROP FUNCTION IF EXISTS audit_orders();

-- Drop audit log table
DROP TABLE IF EXISTS audit_logs;

-- Drop materialized view refresh function
DROP FUNCTION IF EXISTS refresh_inventory_summary();

-- Drop materialized views
DROP MATERIALIZED VIEW IF EXISTS event_inventory_summary;

-- Drop regular views
DROP VIEW IF EXISTS popular_events;
DROP VIEW IF EXISTS daily_sales_metrics;
DROP VIEW IF EXISTS user_purchase_history;
DROP VIEW IF EXISTS ticket_availability;
DROP VIEW IF EXISTS event_sales_summary;

-- Drop indexes
DROP INDEX IF EXISTS idx_available_ticket_types;
DROP INDEX IF EXISTS idx_active_events;
DROP INDEX IF EXISTS idx_orders_event_status;
DROP INDEX IF EXISTS idx_orders_user_status;
DROP INDEX IF EXISTS idx_tickets_user_status;
DROP INDEX IF EXISTS idx_tickets_event_status;
DROP INDEX IF EXISTS idx_events_organizer_status;
DROP INDEX IF EXISTS idx_events_status_start_time;
