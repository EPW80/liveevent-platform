package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/liveevent-platform/shared/database"
	"github.com/liveevent-platform/shared/repository"
)

// TicketRepository implements repository.TicketRepository for PostgreSQL
type TicketRepository struct {
	*database.BaseRepository
	db *database.DB
}

// NewTicketRepository creates a new PostgreSQL ticket repository
func NewTicketRepository(db *database.DB) repository.TicketRepository {
	return &TicketRepository{
		BaseRepository: database.NewBaseRepository(db),
		db:             db,
	}
}

// Create creates a new ticket
func (r *TicketRepository) Create(ctx context.Context, ticket *repository.Ticket) error {
	query := `
		INSERT INTO tickets (
			id, event_id, ticket_type_id, user_id, order_id, seat_id,
			seat_assignment, status, price_paid, reserved_until, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING created_at, updated_at
	`

	if ticket.ID == "" {
		ticket.ID = uuid.New().String()
	}

	metadataJSON, _ := json.Marshal(ticket.Metadata)

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(
		ctx,
		query,
		ticket.ID,
		ticket.EventID,
		ticket.TicketTypeID,
		ticket.UserID,
		ticket.OrderID,
		ticket.SeatID,
		database.NullString(ticket.SeatAssignment),
		ticket.Status,
		ticket.PricePaid,
		ticket.ReservedUntil,
		metadataJSON,
	).Scan(&ticket.CreatedAt, &ticket.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create ticket: %w", err)
	}

	return nil
}

// GetByID retrieves a ticket by ID
func (r *TicketRepository) GetByID(ctx context.Context, id string) (*repository.Ticket, error) {
	query := `
		SELECT id, event_id, ticket_type_id, user_id, order_id, seat_id,
		       seat_assignment, status, price_paid, qr_code, barcode,
		       check_in_time, checked_in_by, reserved_until, metadata,
		       created_at, updated_at
		FROM tickets
		WHERE id = $1
	`

	ticket := &repository.Ticket{}
	var userID, orderID, seatID, seatAssignment, qrCode, barcode sql.NullString
	var checkInTime sql.NullTime
	var checkedInBy sql.NullString
	var reservedUntil sql.NullTime
	var metadataJSON []byte

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query, id).Scan(
		&ticket.ID,
		&ticket.EventID,
		&ticket.TicketTypeID,
		&userID,
		&orderID,
		&seatID,
		&seatAssignment,
		&ticket.Status,
		&ticket.PricePaid,
		&qrCode,
		&barcode,
		&checkInTime,
		&checkedInBy,
		&reservedUntil,
		&metadataJSON,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)

	if err != nil {
		if database.IsNoRowsError(err) {
			return nil, database.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get ticket: %w", err)
	}

	// Handle nullable fields
	if userID.Valid {
		ticket.UserID = &userID.String
	}
	if orderID.Valid {
		ticket.OrderID = &orderID.String
	}
	if seatID.Valid {
		ticket.SeatID = &seatID.String
	}
	if seatAssignment.Valid {
		ticket.SeatAssignment = seatAssignment.String
	}
	if qrCode.Valid {
		ticket.QRCode = qrCode.String
	}
	if barcode.Valid {
		ticket.Barcode = barcode.String
	}
	if checkInTime.Valid {
		ticket.CheckInTime = &checkInTime.Time
	}
	if checkedInBy.Valid {
		ticket.CheckedInBy = &checkedInBy.String
	}
	if reservedUntil.Valid {
		ticket.ReservedUntil = &reservedUntil.Time
	}

	if len(metadataJSON) > 0 {
		json.Unmarshal(metadataJSON, &ticket.Metadata)
	}

	return ticket, nil
}

// GetByQRCode retrieves a ticket by QR code
func (r *TicketRepository) GetByQRCode(ctx context.Context, qrCode string) (*repository.Ticket, error) {
	query := `
		SELECT id, event_id, ticket_type_id, user_id, order_id, seat_id,
		       seat_assignment, status, price_paid, qr_code, barcode,
		       check_in_time, checked_in_by, reserved_until, metadata,
		       created_at, updated_at
		FROM tickets
		WHERE qr_code = $1
	`

	ticket := &repository.Ticket{}
	var userID, orderID, seatID, seatAssignment, barcode sql.NullString
	var checkInTime sql.NullTime
	var checkedInBy sql.NullString
	var reservedUntil sql.NullTime
	var metadataJSON []byte

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query, qrCode).Scan(
		&ticket.ID,
		&ticket.EventID,
		&ticket.TicketTypeID,
		&userID,
		&orderID,
		&seatID,
		&seatAssignment,
		&ticket.Status,
		&ticket.PricePaid,
		&ticket.QRCode,
		&barcode,
		&checkInTime,
		&checkedInBy,
		&reservedUntil,
		&metadataJSON,
		&ticket.CreatedAt,
		&ticket.UpdatedAt,
	)

	if err != nil {
		if database.IsNoRowsError(err) {
			return nil, database.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get ticket by QR code: %w", err)
	}

	// Handle nullable fields (similar to GetByID)
	if userID.Valid {
		ticket.UserID = &userID.String
	}
	if orderID.Valid {
		ticket.OrderID = &orderID.String
	}
	if seatID.Valid {
		ticket.SeatID = &seatID.String
	}
	if seatAssignment.Valid {
		ticket.SeatAssignment = seatAssignment.String
	}
	if barcode.Valid {
		ticket.Barcode = barcode.String
	}

	return ticket, nil
}

// GetByUser retrieves tickets for a user
func (r *TicketRepository) GetByUser(ctx context.Context, userID string, limit, offset int) ([]*repository.Ticket, error) {
	query := `
		SELECT id, event_id, ticket_type_id, status, price_paid, qr_code,
		       seat_assignment, created_at, updated_at
		FROM tickets
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	executor := r.GetExecutor(ctx)
	rows, err := executor.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get tickets by user: %w", err)
	}
	defer rows.Close()

	var tickets []*repository.Ticket
	for rows.Next() {
		ticket := &repository.Ticket{}
		var qrCode, seatAssignment sql.NullString

		err := rows.Scan(
			&ticket.ID,
			&ticket.EventID,
			&ticket.TicketTypeID,
			&ticket.Status,
			&ticket.PricePaid,
			&qrCode,
			&seatAssignment,
			&ticket.CreatedAt,
			&ticket.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ticket: %w", err)
		}

		if qrCode.Valid {
			ticket.QRCode = qrCode.String
		}
		if seatAssignment.Valid {
			ticket.SeatAssignment = seatAssignment.String
		}

		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

// GetByOrder retrieves tickets for an order
func (r *TicketRepository) GetByOrder(ctx context.Context, orderID string) ([]*repository.Ticket, error) {
	query := `
		SELECT id, event_id, ticket_type_id, user_id, status, price_paid,
		       qr_code, barcode, seat_assignment, created_at, updated_at
		FROM tickets
		WHERE order_id = $1
		ORDER BY created_at ASC
	`

	executor := r.GetExecutor(ctx)
	rows, err := executor.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tickets by order: %w", err)
	}
	defer rows.Close()

	var tickets []*repository.Ticket
	for rows.Next() {
		ticket := &repository.Ticket{}
		var userID, qrCode, barcode, seatAssignment sql.NullString

		err := rows.Scan(
			&ticket.ID,
			&ticket.EventID,
			&ticket.TicketTypeID,
			&userID,
			&ticket.Status,
			&ticket.PricePaid,
			&qrCode,
			&barcode,
			&seatAssignment,
			&ticket.CreatedAt,
			&ticket.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ticket: %w", err)
		}

		if userID.Valid {
			ticket.UserID = &userID.String
		}
		if qrCode.Valid {
			ticket.QRCode = qrCode.String
		}
		if barcode.Valid {
			ticket.Barcode = barcode.String
		}
		if seatAssignment.Valid {
			ticket.SeatAssignment = seatAssignment.String
		}

		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

// Update updates a ticket
func (r *TicketRepository) Update(ctx context.Context, ticket *repository.Ticket) error {
	query := `
		UPDATE tickets
		SET status = $1, order_id = $2, qr_code = $3, barcode = $4
		WHERE id = $5
		RETURNING updated_at
	`

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(
		ctx,
		query,
		ticket.Status,
		ticket.OrderID,
		database.NullString(ticket.QRCode),
		database.NullString(ticket.Barcode),
		ticket.ID,
	).Scan(&ticket.UpdatedAt)

	if err != nil {
		if database.IsNoRowsError(err) {
			return database.ErrNotFound
		}
		return fmt.Errorf("failed to update ticket: %w", err)
	}

	return nil
}

// UpdateStatus updates ticket status
func (r *TicketRepository) UpdateStatus(ctx context.Context, ticketID, status string) error {
	query := `
		UPDATE tickets
		SET status = $1
		WHERE id = $2
	`

	executor := r.GetExecutor(ctx)
	result, err := executor.ExecContext(ctx, query, status, ticketID)
	if err != nil {
		return fmt.Errorf("failed to update ticket status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return database.ErrNotFound
	}

	return nil
}

// CheckIn marks a ticket as used
func (r *TicketRepository) CheckIn(ctx context.Context, ticketID, checkedInBy string) error {
	query := `
		UPDATE tickets
		SET status = 'used', check_in_time = NOW(), checked_in_by = $1
		WHERE id = $2 AND status = 'purchased'
		RETURNING updated_at
	`

	var updatedAt time.Time

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query, checkedInBy, ticketID).Scan(&updatedAt)

	if err != nil {
		if database.IsNoRowsError(err) {
			return fmt.Errorf("ticket not found or already used")
		}
		return fmt.Errorf("failed to check in ticket: %w", err)
	}

	return nil
}

// ReserveTickets reserves tickets with row-level locking using the PostgreSQL function
func (r *TicketRepository) ReserveTickets(ctx context.Context, req repository.ReserveTicketsRequest) (*repository.ReserveTicketsResponse, error) {
	query := `
		SELECT ticket_ids, reservation_expires
		FROM reserve_tickets($1, $2, $3, $4)
	`

	var ticketIDs pq.StringArray
	var expiresAt time.Time

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(
		ctx,
		query,
		req.TicketTypeID,
		req.Quantity,
		req.UserID,
		req.ReservationMinutes,
	).Scan(&ticketIDs, &expiresAt)

	if err != nil {
		return nil, fmt.Errorf("failed to reserve tickets: %w", err)
	}

	return &repository.ReserveTicketsResponse{
		TicketIDs:         ticketIDs,
		ReservationExpires: expiresAt,
	}, nil
}

// ConfirmPurchase confirms ticket purchase using the PostgreSQL function
func (r *TicketRepository) ConfirmPurchase(ctx context.Context, ticketIDs []string, orderID string) error {
	query := `SELECT confirm_ticket_purchase($1, $2)`

	executor := r.GetExecutor(ctx)
	var success bool
	err := executor.QueryRowContext(ctx, query, pq.Array(ticketIDs), orderID).Scan(&success)

	if err != nil {
		return fmt.Errorf("failed to confirm purchase: %w", err)
	}

	if !success {
		return fmt.Errorf("purchase confirmation failed")
	}

	return nil
}

// ReleaseExpiredReservations releases expired reservations using the PostgreSQL function
func (r *TicketRepository) ReleaseExpiredReservations(ctx context.Context) (int64, error) {
	query := `SELECT release_expired_reservations()`

	var count int64

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to release expired reservations: %w", err)
	}

	return count, nil
}

// CancelTickets cancels tickets and releases inventory
func (r *TicketRepository) CancelTickets(ctx context.Context, ticketIDs []string) error {
	// This would need a database function to properly handle inventory release
	// For now, we'll just update the status
	query := `
		UPDATE tickets
		SET status = 'cancelled'
		WHERE id = ANY($1)
	`

	executor := r.GetExecutor(ctx)
	result, err := executor.ExecContext(ctx, query, pq.Array(ticketIDs))
	if err != nil {
		return fmt.Errorf("failed to cancel tickets: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return database.ErrNoRowsAffected
	}

	return nil
}
