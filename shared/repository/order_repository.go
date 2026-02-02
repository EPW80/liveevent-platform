package repository

import (
	"context"
	"time"
)

// Order represents a customer order
type Order struct {
	ID             string
	UserID         string
	EventID        string
	OrderNumber    string
	Status         string
	Subtotal       float64
	TaxAmount      float64
	ServiceFee     float64
	TotalAmount    float64
	Currency       string
	PaymentStatus  string
	PaymentMethod  string
	BillingEmail   string
	BillingName    string
	BillingAddress map[string]interface{}
	Metadata       map[string]interface{}
	ExpiresAt      *time.Time
	CompletedAt    *time.Time
	CancelledAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID           string
	OrderID      string
	TicketTypeID string
	Quantity     int
	UnitPrice    float64
	Subtotal     float64
	CreatedAt    time.Time
}

// Payment represents a payment transaction
type Payment struct {
	ID                    string
	OrderID               string
	PaymentMethod         string
	PaymentProvider       string
	ProviderTransactionID string
	Amount                float64
	Currency              string
	Status                string
	PaymentDetails        map[string]interface{}
	ErrorMessage          string
	ProcessedAt           *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// Refund represents a refund transaction
type Refund struct {
	ID               string
	OrderID          string
	PaymentID        *string
	Amount           float64
	Reason           string
	Status           string
	ProviderRefundID string
	ProcessedBy      *string
	ProcessedAt      *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// CreateOrderRequest represents a request to create an order
type CreateOrderRequest struct {
	UserID       string
	EventID      string
	Items        []OrderItemRequest
	BillingEmail string
}

// OrderItemRequest represents an item in the order request
type OrderItemRequest struct {
	TicketTypeID string
	Quantity     int
}

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	// Create creates a new order
	Create(ctx context.Context, order *Order) error

	// CreateWithItems creates an order with items using the database function
	CreateWithItems(ctx context.Context, req CreateOrderRequest) (string, error)

	// GetByID retrieves an order by ID
	GetByID(ctx context.Context, id string) (*Order, error)

	// GetByOrderNumber retrieves an order by order number
	GetByOrderNumber(ctx context.Context, orderNumber string) (*Order, error)

	// GetByUser retrieves orders for a user
	GetByUser(ctx context.Context, userID string, limit, offset int) ([]*Order, error)

	// Update updates an order
	Update(ctx context.Context, order *Order) error

	// UpdateStatus updates order status
	UpdateStatus(ctx context.Context, orderID, status string) error

	// UpdatePaymentStatus updates payment status
	UpdatePaymentStatus(ctx context.Context, orderID, paymentStatus string) error

	// Cancel cancels an order
	Cancel(ctx context.Context, orderID string) error

	// GetExpired retrieves expired pending orders
	GetExpired(ctx context.Context) ([]*Order, error)
}

// OrderItemRepository defines the interface for order item operations
type OrderItemRepository interface {
	// Create creates an order item
	Create(ctx context.Context, item *OrderItem) error

	// GetByOrder retrieves all items for an order
	GetByOrder(ctx context.Context, orderID string) ([]*OrderItem, error)
}

// PaymentRepository defines the interface for payment operations
type PaymentRepository interface {
	// Create creates a payment record
	Create(ctx context.Context, payment *Payment) error

	// GetByID retrieves a payment by ID
	GetByID(ctx context.Context, id string) (*Payment, error)

	// GetByOrder retrieves payments for an order
	GetByOrder(ctx context.Context, orderID string) ([]*Payment, error)

	// Update updates a payment
	Update(ctx context.Context, payment *Payment) error

	// UpdateStatus updates payment status
	UpdateStatus(ctx context.Context, paymentID, status string) error
}

// RefundRepository defines the interface for refund operations
type RefundRepository interface {
	// Create creates a refund record
	Create(ctx context.Context, refund *Refund) error

	// GetByID retrieves a refund by ID
	GetByID(ctx context.Context, id string) (*Refund, error)

	// GetByOrder retrieves refunds for an order
	GetByOrder(ctx context.Context, orderID string) ([]*Refund, error)

	// Update updates a refund
	Update(ctx context.Context, refund *Refund) error

	// UpdateStatus updates refund status
	UpdateStatus(ctx context.Context, refundID, status string) error
}
