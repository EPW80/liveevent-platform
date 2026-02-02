package models

// Ticket represents a ticket for an event
type Ticket struct {
	BaseModel
	EventID      string  `json:"event_id" bson:"event_id"`
	TicketTypeID string  `json:"ticket_type_id" bson:"ticket_type_id"`
	UserID       string  `json:"user_id" bson:"user_id"`
	OrderID      string  `json:"order_id" bson:"order_id"`
	Status       string  `json:"status" bson:"status"`
	QRCode       string  `json:"qr_code" bson:"qr_code"`
	SeatNumber   string  `json:"seat_number,omitempty" bson:"seat_number,omitempty"`
	Price        float64 `json:"price" bson:"price"`
}

// TicketType represents a type of ticket for an event
type TicketType struct {
	BaseModel
	EventID         string  `json:"event_id" bson:"event_id"`
	Name            string  `json:"name" bson:"name"`
	Description     string  `json:"description" bson:"description"`
	Price           float64 `json:"price" bson:"price"`
	Quantity        int     `json:"quantity" bson:"quantity"`
	QuantitySold    int     `json:"quantity_sold" bson:"quantity_sold"`
	QuantityReserved int    `json:"quantity_reserved" bson:"quantity_reserved"`
	MaxPerOrder     int     `json:"max_per_order" bson:"max_per_order"`
}

// TicketStatus defines ticket statuses
type TicketStatus string

const (
	TicketStatusReserved  TicketStatus = "reserved"
	TicketStatusPurchased TicketStatus = "purchased"
	TicketStatusUsed      TicketStatus = "used"
	TicketStatusCancelled TicketStatus = "cancelled"
	TicketStatusRefunded  TicketStatus = "refunded"
)
