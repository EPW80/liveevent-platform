package repository

import (
	"context"
	"time"
)

// Event represents an event
type Event struct {
	ID              string
	OrganizerID     string
	VenueID         string
	Title           string
	Description     string
	Category        string
	Status          string
	StartTime       time.Time
	EndTime         time.Time
	DoorsOpenTime   *time.Time
	Timezone        string
	IsFeatured      bool
	AgeRestriction  *int
	Metadata        map[string]interface{}
	ImageURL        string
	ThumbnailURL    string
	Tags            []string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

// EventTicketType represents a ticket type for an event
type EventTicketType struct {
	ID             string
	EventID        string
	SectionID      *string
	Name           string
	Description    string
	Price          float64
	Quantity       int
	QuantitySold   int
	QuantityReserved int
	MaxPerOrder    int
	SaleStartTime  *time.Time
	SaleEndTime    *time.Time
	IsActive       bool
	Metadata       map[string]interface{}
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// EventRepository defines the interface for event data operations
type EventRepository interface {
	// Create creates a new event
	Create(ctx context.Context, event *Event) error

	// GetByID retrieves an event by ID
	GetByID(ctx context.Context, id string) (*Event, error)

	// Update updates an event
	Update(ctx context.Context, event *Event) error

	// Delete soft deletes an event
	Delete(ctx context.Context, id string) error

	// List retrieves events with filters
	List(ctx context.Context, filters EventFilters) ([]*Event, error)

	// GetByOrganizer retrieves events by organizer ID
	GetByOrganizer(ctx context.Context, organizerID string, limit, offset int) ([]*Event, error)

	// Search searches events by title and description
	Search(ctx context.Context, query string, limit, offset int) ([]*Event, error)

	// UpdateStatus updates event status
	UpdateStatus(ctx context.Context, eventID, status string) error
}

// EventFilters represents filters for listing events
type EventFilters struct {
	Category   string
	Status     string
	IsFeatured *bool
	StartAfter *time.Time
	StartBefore *time.Time
	Limit      int
	Offset     int
}

// TicketTypeRepository defines the interface for ticket type operations
type TicketTypeRepository interface {
	// Create creates a new ticket type
	Create(ctx context.Context, ticketType *EventTicketType) error

	// GetByID retrieves a ticket type by ID
	GetByID(ctx context.Context, id string) (*EventTicketType, error)

	// GetByEvent retrieves all ticket types for an event
	GetByEvent(ctx context.Context, eventID string) ([]*EventTicketType, error)

	// Update updates a ticket type
	Update(ctx context.Context, ticketType *EventTicketType) error

	// Delete deletes a ticket type
	Delete(ctx context.Context, id string) error

	// UpdateQuantities updates sold and reserved quantities
	UpdateQuantities(ctx context.Context, id string, sold, reserved int) error
}
