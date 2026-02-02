-- Create venues table
CREATE TABLE IF NOT EXISTS venues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    address VARCHAR(500) NOT NULL,
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100),
    country VARCHAR(100) NOT NULL,
    postal_code VARCHAR(20),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    total_capacity INTEGER NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT chk_capacity_positive CHECK (total_capacity > 0),
    CONSTRAINT chk_latitude_range CHECK (latitude >= -90 AND latitude <= 90),
    CONSTRAINT chk_longitude_range CHECK (longitude >= -180 AND longitude <= 180)
);

-- Create indexes for venues
CREATE INDEX idx_venues_name ON venues(name) WHERE deleted_at IS NULL;
CREATE INDEX idx_venues_city ON venues(city) WHERE deleted_at IS NULL;
CREATE INDEX idx_venues_location ON venues USING GIST (point(longitude, latitude)) WHERE deleted_at IS NULL;

-- Create trigger for updated_at
CREATE TRIGGER update_venues_updated_at BEFORE UPDATE ON venues
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create venue_sections table for seating areas
CREATE TABLE IF NOT EXISTS venue_sections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    section_type VARCHAR(50) NOT NULL,
    capacity INTEGER NOT NULL,
    row_count INTEGER,
    seats_per_row INTEGER,
    is_general_admission BOOLEAN NOT NULL DEFAULT false,
    pricing_tier VARCHAR(50),
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_section_capacity_positive CHECK (capacity > 0),
    CONSTRAINT chk_section_type CHECK (section_type IN ('floor', 'balcony', 'vip', 'general', 'standing', 'box')),
    CONSTRAINT chk_row_seats_match CHECK (
        (is_general_admission = true AND row_count IS NULL AND seats_per_row IS NULL) OR
        (is_general_admission = false AND row_count > 0 AND seats_per_row > 0)
    ),
    UNIQUE(venue_id, name)
);

CREATE INDEX idx_venue_sections_venue_id ON venue_sections(venue_id);
CREATE INDEX idx_venue_sections_type ON venue_sections(section_type);

CREATE TRIGGER update_venue_sections_updated_at BEFORE UPDATE ON venue_sections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create venue_seats table for assigned seating
CREATE TABLE IF NOT EXISTS venue_seats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id UUID NOT NULL REFERENCES venue_sections(id) ON DELETE CASCADE,
    seat_number VARCHAR(20) NOT NULL,
    row_label VARCHAR(10) NOT NULL,
    is_accessible BOOLEAN NOT NULL DEFAULT false,
    is_blocked BOOLEAN NOT NULL DEFAULT false,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_seat_number_not_empty CHECK (seat_number <> ''),
    CONSTRAINT chk_row_label_not_empty CHECK (row_label <> ''),
    UNIQUE(section_id, row_label, seat_number)
);

CREATE INDEX idx_venue_seats_section_id ON venue_seats(section_id);
CREATE INDEX idx_venue_seats_row ON venue_seats(row_label);
CREATE INDEX idx_venue_seats_accessible ON venue_seats(is_accessible) WHERE is_accessible = true;

-- Create trigger to validate total capacity
CREATE OR REPLACE FUNCTION validate_venue_capacity()
RETURNS TRIGGER AS $$
DECLARE
    total_section_capacity INTEGER;
    venue_total_capacity INTEGER;
BEGIN
    -- Get sum of all section capacities for this venue
    SELECT COALESCE(SUM(capacity), 0) INTO total_section_capacity
    FROM venue_sections
    WHERE venue_id = NEW.venue_id AND id != NEW.id;

    -- Add the new/updated section capacity
    total_section_capacity := total_section_capacity + NEW.capacity;

    -- Get venue total capacity
    SELECT total_capacity INTO venue_total_capacity
    FROM venues
    WHERE id = NEW.venue_id;

    -- Check if total section capacity exceeds venue capacity
    IF total_section_capacity > venue_total_capacity THEN
        RAISE EXCEPTION 'Total section capacity (%) exceeds venue capacity (%)',
            total_section_capacity, venue_total_capacity;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER check_venue_section_capacity
    BEFORE INSERT OR UPDATE ON venue_sections
    FOR EACH ROW EXECUTE FUNCTION validate_venue_capacity();
