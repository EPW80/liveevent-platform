-- Create events table
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES users(id),
    venue_id UUID NOT NULL REFERENCES venues(id),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    start_time TIMESTAMP WITH TIME ZONE NOT NULL,
    end_time TIMESTAMP WITH TIME ZONE NOT NULL,
    doors_open_time TIMESTAMP WITH TIME ZONE,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    is_featured BOOLEAN NOT NULL DEFAULT false,
    age_restriction INTEGER,
    metadata JSONB,
    image_url VARCHAR(500),
    thumbnail_url VARCHAR(500),
    tags TEXT[],
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT chk_event_status CHECK (status IN ('draft', 'published', 'cancelled', 'completed', 'postponed')),
    CONSTRAINT chk_event_category CHECK (category IN ('concert', 'sports', 'theater', 'comedy', 'festival', 'conference', 'other')),
    CONSTRAINT chk_event_times CHECK (end_time > start_time),
    CONSTRAINT chk_doors_open CHECK (doors_open_time IS NULL OR doors_open_time <= start_time),
    CONSTRAINT chk_age_restriction CHECK (age_restriction IS NULL OR age_restriction >= 0)
);

-- Create indexes for events
CREATE INDEX idx_events_organizer_id ON events(organizer_id);
CREATE INDEX idx_events_venue_id ON events(venue_id);
CREATE INDEX idx_events_status ON events(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_events_category ON events(category) WHERE deleted_at IS NULL;
CREATE INDEX idx_events_start_time ON events(start_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_events_featured ON events(is_featured) WHERE is_featured = true AND deleted_at IS NULL;
CREATE INDEX idx_events_tags ON events USING GIN(tags);
CREATE INDEX idx_events_metadata ON events USING GIN(metadata);

-- Full-text search index
CREATE INDEX idx_events_search ON events USING GIN(to_tsvector('english', title || ' ' || COALESCE(description, '')));

CREATE TRIGGER update_events_updated_at BEFORE UPDATE ON events
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create event_ticket_types table for different pricing tiers
CREATE TABLE IF NOT EXISTS event_ticket_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    section_id UUID REFERENCES venue_sections(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL,
    quantity INTEGER NOT NULL,
    quantity_sold INTEGER NOT NULL DEFAULT 0,
    quantity_reserved INTEGER NOT NULL DEFAULT 0,
    max_per_order INTEGER NOT NULL DEFAULT 10,
    sale_start_time TIMESTAMP WITH TIME ZONE,
    sale_end_time TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_price_non_negative CHECK (price >= 0),
    CONSTRAINT chk_quantity_positive CHECK (quantity > 0),
    CONSTRAINT chk_quantity_sold_valid CHECK (quantity_sold >= 0 AND quantity_sold <= quantity),
    CONSTRAINT chk_quantity_reserved_valid CHECK (quantity_reserved >= 0 AND quantity_reserved <= quantity),
    CONSTRAINT chk_total_allocated CHECK (quantity_sold + quantity_reserved <= quantity),
    CONSTRAINT chk_max_per_order_positive CHECK (max_per_order > 0),
    CONSTRAINT chk_sale_times CHECK (sale_end_time IS NULL OR sale_start_time IS NULL OR sale_end_time > sale_start_time),
    UNIQUE(event_id, name)
);

CREATE INDEX idx_event_ticket_types_event_id ON event_ticket_types(event_id);
CREATE INDEX idx_event_ticket_types_section_id ON event_ticket_types(section_id);
CREATE INDEX idx_event_ticket_types_active ON event_ticket_types(is_active) WHERE is_active = true;

CREATE TRIGGER update_event_ticket_types_updated_at BEFORE UPDATE ON event_ticket_types
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create function to check ticket availability
CREATE OR REPLACE FUNCTION get_available_tickets(ticket_type_id UUID)
RETURNS INTEGER AS $$
DECLARE
    available INTEGER;
BEGIN
    SELECT quantity - quantity_sold - quantity_reserved INTO available
    FROM event_ticket_types
    WHERE id = ticket_type_id;

    RETURN COALESCE(available, 0);
END;
$$ LANGUAGE plpgsql;

-- Create trigger to prevent overselling
CREATE OR REPLACE FUNCTION validate_ticket_allocation()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.quantity_sold + NEW.quantity_reserved > NEW.quantity THEN
        RAISE EXCEPTION 'Cannot allocate more tickets than available. Quantity: %, Sold: %, Reserved: %',
            NEW.quantity, NEW.quantity_sold, NEW.quantity_reserved;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER check_ticket_allocation
    BEFORE INSERT OR UPDATE ON event_ticket_types
    FOR EACH ROW EXECUTE FUNCTION validate_ticket_allocation();

-- Create event_collaborators table for multi-user event management
CREATE TABLE IF NOT EXISTS event_collaborators (
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(50) NOT NULL,
    can_edit BOOLEAN NOT NULL DEFAULT false,
    can_manage_tickets BOOLEAN NOT NULL DEFAULT false,
    can_view_analytics BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (event_id, user_id),
    CONSTRAINT chk_collaborator_role CHECK (role IN ('co-organizer', 'staff', 'viewer'))
);

CREATE INDEX idx_event_collaborators_user_id ON event_collaborators(user_id);
