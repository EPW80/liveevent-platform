-- Drop triggers
DROP TRIGGER IF EXISTS check_ticket_allocation ON event_ticket_types;
DROP TRIGGER IF EXISTS update_event_ticket_types_updated_at ON event_ticket_types;
DROP TRIGGER IF EXISTS update_events_updated_at ON events;

-- Drop functions
DROP FUNCTION IF EXISTS validate_ticket_allocation();
DROP FUNCTION IF EXISTS get_available_tickets(UUID);

-- Drop tables in reverse order
DROP TABLE IF EXISTS event_collaborators;
DROP TABLE IF EXISTS event_ticket_types;
DROP TABLE IF EXISTS events;
