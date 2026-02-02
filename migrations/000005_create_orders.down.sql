-- Drop triggers
DROP TRIGGER IF EXISTS payment_completed_trigger ON payments;
DROP TRIGGER IF EXISTS update_refunds_updated_at ON refunds;
DROP TRIGGER IF EXISTS update_payments_updated_at ON payments;
DROP TRIGGER IF EXISTS update_orders_updated_at ON orders;

-- Drop functions
DROP FUNCTION IF EXISTS update_order_on_payment();
DROP FUNCTION IF EXISTS create_order(UUID, UUID, JSONB, VARCHAR);
DROP FUNCTION IF EXISTS generate_order_number();

-- Remove foreign key from tickets table
ALTER TABLE tickets DROP CONSTRAINT IF EXISTS fk_tickets_order_id;

-- Drop tables in reverse order
DROP TABLE IF EXISTS refunds;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
