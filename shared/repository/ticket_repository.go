package repository

import (
	"context"
	"time"
)

// Ticket represents a ticket
type Ticket struct {
	ID             string
	EventID        string
	TicketTypeID   string
	UserID         *string
	OrderID        *string
	SeatID         *string
	SeatAssignment string
	Status         string
	PricePaid      float64
	QRCode         string
	Barcode        string
	CheckInTime    *time.Time
	CheckedInBy    *string
	ReservedUntil  *time.Time
	Metadata       map[string]interface{}
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TicketInventory represents real-time ticket inventory
type TicketInventory struct {
	ID                string
	EventID           string
	TicketTypeID      string
	TotalQuantity     int
	AvailableQuantity int
	ReservedQuantity  int
	SoldQuantity      int
	LastUpdated       time.Time
	Version           int
}

// ReserveTicketsRequest represents a request to reserve tickets
type ReserveTicketsRequest struct {
	TicketTypeID       string
	Quantity           int
	UserID             string
	ReservationMinutes int
}

// ReserveTicketsResponse represents the response from reserving tickets
type ReserveTicketsResponse struct {
	TicketIDs         []string
	ReservationExpires time.Time
}

// TicketRepository defines the interface for ticket data operations
type TicketRepository interface {
	// Create creates a new ticket
	Create(ctx context.Context, ticket *Ticket) error

	// GetByID retrieves a ticket by ID
	GetByID(ctx context.Context, id string) (*Ticket, error)

	// GetByQRCode retrieves a ticket by QR code
	GetByQRCode(ctx context.Context, qrCode string) (*Ticket, error)

	// GetByUser retrieves tickets for a user
	GetByUser(ctx context.Context, userID string, limit, offset int) ([]*Ticket, error)

	// GetByOrder retrieves tickets for an order
	GetByOrder(ctx context.Context, orderID string) ([]*Ticket, error)

	// Update updates a ticket
	Update(ctx context.Context, ticket *Ticket) error

	// UpdateStatus updates ticket status
	UpdateStatus(ctx context.Context, ticketID, status string) error

	// CheckIn marks a ticket as used
	CheckIn(ctx context.Context, ticketID, checkedInBy string) error

	// ReserveTickets reserves tickets with row-level locking
	ReserveTickets(ctx context.Context, req ReserveTicketsRequest) (*ReserveTicketsResponse, error)

	// ConfirmPurchase confirms ticket purchase
	ConfirmPurchase(ctx context.Context, ticketIDs []string, orderID string) error

	// ReleaseExpiredReservations releases expired reservations
	ReleaseExpiredReservations(ctx context.Context) (int64, error)

	// CancelTickets cancels tickets and releases inventory
	CancelTickets(ctx context.Context, ticketIDs []string) error
}

// InventoryRepository defines the interface for inventory operations
type InventoryRepository interface {
	// GetByTicketType retrieves inventory for a ticket type
	GetByTicketType(ctx context.Context, ticketTypeID string) (*TicketInventory, error)

	// GetByEvent retrieves inventory for all ticket types of an event
	GetByEvent(ctx context.Context, eventID string) ([]*TicketInventory, error)

	// UpdateAvailability updates inventory quantities
	UpdateAvailability(ctx context.Context, ticketTypeID string, available, reserved, sold int) error

	// Initialize initializes inventory for a new ticket type
	Initialize(ctx context.Context, inventory *TicketInventory) error
}
