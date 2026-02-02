-- Drop triggers
DROP TRIGGER IF EXISTS update_tickets_updated_at ON tickets;

-- Drop functions
DROP FUNCTION IF EXISTS release_expired_reservations();
DROP FUNCTION IF EXISTS confirm_ticket_purchase(UUID[], UUID);
DROP FUNCTION IF EXISTS reserve_tickets(UUID, INTEGER, UUID, INTEGER);

-- Drop tables in reverse order
DROP TABLE IF EXISTS ticket_transfers;
DROP TABLE IF EXISTS ticket_inventory;
DROP TABLE IF EXISTS tickets;
