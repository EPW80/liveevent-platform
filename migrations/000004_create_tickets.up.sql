-- Create tickets table
CREATE TABLE IF NOT EXISTS tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id),
    ticket_type_id UUID NOT NULL REFERENCES event_ticket_types(id),
    user_id UUID REFERENCES users(id),
    order_id UUID,
    seat_id UUID REFERENCES venue_seats(id),
    seat_assignment VARCHAR(50),
    status VARCHAR(20) NOT NULL DEFAULT 'reserved',
    price_paid DECIMAL(10, 2) NOT NULL,
    qr_code VARCHAR(255) UNIQUE,
    barcode VARCHAR(255) UNIQUE,
    check_in_time TIMESTAMP WITH TIME ZONE,
    checked_in_by UUID REFERENCES users(id),
    reserved_until TIMESTAMP WITH TIME ZONE,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_ticket_status CHECK (status IN ('reserved', 'purchased', 'cancelled', 'refunded', 'used', 'transferred')),
    CONSTRAINT chk_price_paid_non_negative CHECK (price_paid >= 0),
    CONSTRAINT chk_check_in_valid CHECK (
        (status = 'used' AND check_in_time IS NOT NULL) OR
        (status != 'used' AND check_in_time IS NULL)
    )
);

-- Create indexes for tickets
CREATE INDEX idx_tickets_event_id ON tickets(event_id);
CREATE INDEX idx_tickets_ticket_type_id ON tickets(ticket_type_id);
CREATE INDEX idx_tickets_user_id ON tickets(user_id);
CREATE INDEX idx_tickets_order_id ON tickets(order_id);
CREATE INDEX idx_tickets_status ON tickets(status);
CREATE INDEX idx_tickets_qr_code ON tickets(qr_code) WHERE qr_code IS NOT NULL;
CREATE INDEX idx_tickets_reserved_until ON tickets(reserved_until) WHERE status = 'reserved';
CREATE INDEX idx_tickets_seat_id ON tickets(seat_id);

CREATE TRIGGER update_tickets_updated_at BEFORE UPDATE ON tickets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create ticket_inventory table for real-time availability tracking
CREATE TABLE IF NOT EXISTS ticket_inventory (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    ticket_type_id UUID NOT NULL REFERENCES event_ticket_types(id) ON DELETE CASCADE,
    total_quantity INTEGER NOT NULL,
    available_quantity INTEGER NOT NULL,
    reserved_quantity INTEGER NOT NULL DEFAULT 0,
    sold_quantity INTEGER NOT NULL DEFAULT 0,
    last_updated TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    CONSTRAINT chk_inventory_quantities CHECK (
        available_quantity >= 0 AND
        reserved_quantity >= 0 AND
        sold_quantity >= 0 AND
        available_quantity + reserved_quantity + sold_quantity = total_quantity
    ),
    UNIQUE(event_id, ticket_type_id)
);

CREATE INDEX idx_ticket_inventory_event_id ON ticket_inventory(event_id);
CREATE INDEX idx_ticket_inventory_ticket_type_id ON ticket_inventory(ticket_type_id);
CREATE INDEX idx_ticket_inventory_available ON ticket_inventory(available_quantity) WHERE available_quantity > 0;

-- Function to reserve tickets with row-level locking
CREATE OR REPLACE FUNCTION reserve_tickets(
    p_ticket_type_id UUID,
    p_quantity INTEGER,
    p_user_id UUID,
    p_reservation_minutes INTEGER DEFAULT 15
)
RETURNS TABLE (
    ticket_ids UUID[],
    reservation_expires TIMESTAMP WITH TIME ZONE
) AS $$
DECLARE
    v_inventory RECORD;
    v_ticket_ids UUID[];
    v_expires TIMESTAMP WITH TIME ZONE;
    v_i INTEGER;
    v_ticket_id UUID;
BEGIN
    -- Lock the inventory row for update
    SELECT * INTO v_inventory
    FROM ticket_inventory
    WHERE ticket_type_id = p_ticket_type_id
    FOR UPDATE;

    -- Check if enough tickets are available
    IF v_inventory.available_quantity < p_quantity THEN
        RAISE EXCEPTION 'Insufficient tickets available. Requested: %, Available: %',
            p_quantity, v_inventory.available_quantity;
    END IF;

    -- Calculate reservation expiration
    v_expires := NOW() + (p_reservation_minutes || ' minutes')::INTERVAL;

    -- Create ticket records
    FOR v_i IN 1..p_quantity LOOP
        INSERT INTO tickets (
            event_id,
            ticket_type_id,
            user_id,
            status,
            price_paid,
            reserved_until
        )
        SELECT
            e.id,
            p_ticket_type_id,
            p_user_id,
            'reserved',
            ett.price,
            v_expires
        FROM event_ticket_types ett
        JOIN events e ON e.id = ett.event_id
        WHERE ett.id = p_ticket_type_id
        RETURNING id INTO v_ticket_id;

        v_ticket_ids := array_append(v_ticket_ids, v_ticket_id);
    END LOOP;

    -- Update inventory
    UPDATE ticket_inventory
    SET
        available_quantity = available_quantity - p_quantity,
        reserved_quantity = reserved_quantity + p_quantity,
        version = version + 1,
        last_updated = NOW()
    WHERE ticket_type_id = p_ticket_type_id;

    -- Update ticket type counts
    UPDATE event_ticket_types
    SET
        quantity_reserved = quantity_reserved + p_quantity,
        updated_at = NOW()
    WHERE id = p_ticket_type_id;

    RETURN QUERY SELECT v_ticket_ids, v_expires;
END;
$$ LANGUAGE plpgsql;

-- Function to confirm ticket purchase
CREATE OR REPLACE FUNCTION confirm_ticket_purchase(
    p_ticket_ids UUID[],
    p_order_id UUID
)
RETURNS BOOLEAN AS $$
DECLARE
    v_ticket_type_id UUID;
    v_quantity INTEGER;
BEGIN
    -- Get ticket type and count
    SELECT ticket_type_id, COUNT(*)
    INTO v_ticket_type_id, v_quantity
    FROM tickets
    WHERE id = ANY(p_ticket_ids)
    AND status = 'reserved'
    GROUP BY ticket_type_id;

    IF v_ticket_type_id IS NULL THEN
        RAISE EXCEPTION 'Invalid or already processed tickets';
    END IF;

    -- Update tickets to purchased
    UPDATE tickets
    SET
        status = 'purchased',
        order_id = p_order_id,
        reserved_until = NULL,
        qr_code = md5(id::TEXT || NOW()::TEXT)::TEXT,
        barcode = UPPER(SUBSTRING(md5(id::TEXT || NOW()::TEXT || 'barcode'), 1, 12)),
        updated_at = NOW()
    WHERE id = ANY(p_ticket_ids)
    AND status = 'reserved';

    -- Update inventory
    UPDATE ticket_inventory
    SET
        reserved_quantity = reserved_quantity - v_quantity,
        sold_quantity = sold_quantity + v_quantity,
        version = version + 1,
        last_updated = NOW()
    WHERE ticket_type_id = v_ticket_type_id;

    -- Update ticket type counts
    UPDATE event_ticket_types
    SET
        quantity_sold = quantity_sold + v_quantity,
        quantity_reserved = quantity_reserved - v_quantity,
        updated_at = NOW()
    WHERE id = v_ticket_type_id;

    RETURN TRUE;
END;
$$ LANGUAGE plpgsql;

-- Function to release expired reservations
CREATE OR REPLACE FUNCTION release_expired_reservations()
RETURNS INTEGER AS $$
DECLARE
    v_released_count INTEGER;
BEGIN
    -- Get count of expired reservations
    SELECT COUNT(*) INTO v_released_count
    FROM tickets
    WHERE status = 'reserved'
    AND reserved_until < NOW();

    -- Update inventory for each ticket type
    WITH expired_tickets AS (
        SELECT ticket_type_id, COUNT(*) as count
        FROM tickets
        WHERE status = 'reserved'
        AND reserved_until < NOW()
        GROUP BY ticket_type_id
    )
    UPDATE ticket_inventory ti
    SET
        available_quantity = available_quantity + et.count,
        reserved_quantity = reserved_quantity - et.count,
        version = version + 1,
        last_updated = NOW()
    FROM expired_tickets et
    WHERE ti.ticket_type_id = et.ticket_type_id;

    -- Update ticket type counts
    WITH expired_tickets AS (
        SELECT ticket_type_id, COUNT(*) as count
        FROM tickets
        WHERE status = 'reserved'
        AND reserved_until < NOW()
        GROUP BY ticket_type_id
    )
    UPDATE event_ticket_types ett
    SET
        quantity_reserved = quantity_reserved - et.count,
        updated_at = NOW()
    FROM expired_tickets et
    WHERE ett.id = et.ticket_type_id;

    -- Mark tickets as cancelled
    UPDATE tickets
    SET
        status = 'cancelled',
        updated_at = NOW()
    WHERE status = 'reserved'
    AND reserved_until < NOW();

    RETURN v_released_count;
END;
$$ LANGUAGE plpgsql;

-- Create ticket_transfers table for ticket transfers
CREATE TABLE IF NOT EXISTS ticket_transfers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL REFERENCES tickets(id),
    from_user_id UUID NOT NULL REFERENCES users(id),
    to_user_id UUID NOT NULL REFERENCES users(id),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    transfer_code VARCHAR(50) UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_transfer_status CHECK (status IN ('pending', 'completed', 'cancelled', 'expired')),
    CONSTRAINT chk_different_users CHECK (from_user_id != to_user_id)
);

CREATE INDEX idx_ticket_transfers_ticket_id ON ticket_transfers(ticket_id);
CREATE INDEX idx_ticket_transfers_from_user ON ticket_transfers(from_user_id);
CREATE INDEX idx_ticket_transfers_to_user ON ticket_transfers(to_user_id);
CREATE INDEX idx_ticket_transfers_code ON ticket_transfers(transfer_code) WHERE transfer_code IS NOT NULL;
