package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/liveevent-platform/shared/database"
	"github.com/liveevent-platform/shared/repository"
)

// OrderRepository implements repository.OrderRepository for PostgreSQL
type OrderRepository struct {
	*database.BaseRepository
	db *database.DB
}

// NewOrderRepository creates a new PostgreSQL order repository
func NewOrderRepository(db *database.DB) repository.OrderRepository {
	return &OrderRepository{
		BaseRepository: database.NewBaseRepository(db),
		db:             db,
	}
}

// Create creates a new order
func (r *OrderRepository) Create(ctx context.Context, order *repository.Order) error {
	query := `
		INSERT INTO orders (
			id, user_id, event_id, order_number, status, subtotal,
			tax_amount, service_fee, total_amount, currency, payment_status,
			payment_method, billing_email, billing_name, billing_address,
			metadata, expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING created_at, updated_at
	`

	if order.ID == "" {
		order.ID = uuid.New().String()
	}

	billingAddressJSON, _ := json.Marshal(order.BillingAddress)
	metadataJSON, _ := json.Marshal(order.Metadata)

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(
		ctx,
		query,
		order.ID,
		order.UserID,
		order.EventID,
		order.OrderNumber,
		order.Status,
		order.Subtotal,
		order.TaxAmount,
		order.ServiceFee,
		order.TotalAmount,
		order.Currency,
		order.PaymentStatus,
		database.NullString(order.PaymentMethod),
		order.BillingEmail,
		database.NullString(order.BillingName),
		billingAddressJSON,
		metadataJSON,
		order.ExpiresAt,
	).Scan(&order.CreatedAt, &order.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

// CreateWithItems creates an order with items using the database function
func (r *OrderRepository) CreateWithItems(ctx context.Context, req repository.CreateOrderRequest) (string, error) {
	// Convert items to JSONB
	itemsJSON, err := json.Marshal(req.Items)
	if err != nil {
		return "", fmt.Errorf("failed to marshal items: %w", err)
	}

	query := `SELECT create_order($1, $2, $3, $4)`

	var orderID string

	executor := r.GetExecutor(ctx)
	err = executor.QueryRowContext(
		ctx,
		query,
		req.UserID,
		req.EventID,
		itemsJSON,
		req.BillingEmail,
	).Scan(&orderID)

	if err != nil {
		return "", fmt.Errorf("failed to create order with items: %w", err)
	}

	return orderID, nil
}

// GetByID retrieves an order by ID
func (r *OrderRepository) GetByID(ctx context.Context, id string) (*repository.Order, error) {
	query := `
		SELECT id, user_id, event_id, order_number, status, subtotal,
		       tax_amount, service_fee, total_amount, currency, payment_status,
		       payment_method, billing_email, billing_name, billing_address,
		       metadata, expires_at, completed_at, cancelled_at,
		       created_at, updated_at
		FROM orders
		WHERE id = $1
	`

	order := &repository.Order{}
	var paymentMethod, billingName sql.NullString
	var billingAddressJSON, metadataJSON []byte
	var expiresAt, completedAt, cancelledAt sql.NullTime

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.UserID,
		&order.EventID,
		&order.OrderNumber,
		&order.Status,
		&order.Subtotal,
		&order.TaxAmount,
		&order.ServiceFee,
		&order.TotalAmount,
		&order.Currency,
		&order.PaymentStatus,
		&paymentMethod,
		&order.BillingEmail,
		&billingName,
		&billingAddressJSON,
		&metadataJSON,
		&expiresAt,
		&completedAt,
		&cancelledAt,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if database.IsNoRowsError(err) {
			return nil, database.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Handle nullable fields
	if paymentMethod.Valid {
		order.PaymentMethod = paymentMethod.String
	}
	if billingName.Valid {
		order.BillingName = billingName.String
	}
	if expiresAt.Valid {
		order.ExpiresAt = &expiresAt.Time
	}
	if completedAt.Valid {
		order.CompletedAt = &completedAt.Time
	}
	if cancelledAt.Valid {
		order.CancelledAt = &cancelledAt.Time
	}

	// Unmarshal JSON fields
	if len(billingAddressJSON) > 0 {
		json.Unmarshal(billingAddressJSON, &order.BillingAddress)
	}
	if len(metadataJSON) > 0 {
		json.Unmarshal(metadataJSON, &order.Metadata)
	}

	return order, nil
}

// GetByOrderNumber retrieves an order by order number
func (r *OrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*repository.Order, error) {
	query := `
		SELECT id, user_id, event_id, order_number, status, subtotal,
		       tax_amount, service_fee, total_amount, currency, payment_status,
		       billing_email, created_at, updated_at
		FROM orders
		WHERE order_number = $1
	`

	order := &repository.Order{}

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(ctx, query, orderNumber).Scan(
		&order.ID,
		&order.UserID,
		&order.EventID,
		&order.OrderNumber,
		&order.Status,
		&order.Subtotal,
		&order.TaxAmount,
		&order.ServiceFee,
		&order.TotalAmount,
		&order.Currency,
		&order.PaymentStatus,
		&order.BillingEmail,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if database.IsNoRowsError(err) {
			return nil, database.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order by number: %w", err)
	}

	return order, nil
}

// GetByUser retrieves orders for a user
func (r *OrderRepository) GetByUser(ctx context.Context, userID string, limit, offset int) ([]*repository.Order, error) {
	query := `
		SELECT id, event_id, order_number, status, total_amount,
		       payment_status, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	executor := r.GetExecutor(ctx)
	rows, err := executor.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders by user: %w", err)
	}
	defer rows.Close()

	var orders []*repository.Order
	for rows.Next() {
		order := &repository.Order{}

		err := rows.Scan(
			&order.ID,
			&order.EventID,
			&order.OrderNumber,
			&order.Status,
			&order.TotalAmount,
			&order.PaymentStatus,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		orders = append(orders, order)
	}

	return orders, nil
}

// Update updates an order
func (r *OrderRepository) Update(ctx context.Context, order *repository.Order) error {
	query := `
		UPDATE orders
		SET status = $1, payment_status = $2, payment_method = $3
		WHERE id = $4
		RETURNING updated_at
	`

	executor := r.GetExecutor(ctx)
	err := executor.QueryRowContext(
		ctx,
		query,
		order.Status,
		order.PaymentStatus,
		database.NullString(order.PaymentMethod),
		order.ID,
	).Scan(&order.UpdatedAt)

	if err != nil {
		if database.IsNoRowsError(err) {
			return database.ErrNotFound
		}
		return fmt.Errorf("failed to update order: %w", err)
	}

	return nil
}

// UpdateStatus updates order status
func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID, status string) error {
	query := `
		UPDATE orders
		SET status = $1
		WHERE id = $2
	`

	executor := r.GetExecutor(ctx)
	result, err := executor.ExecContext(ctx, query, status, orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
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

// UpdatePaymentStatus updates payment status
func (r *OrderRepository) UpdatePaymentStatus(ctx context.Context, orderID, paymentStatus string) error {
	query := `
		UPDATE orders
		SET payment_status = $1
		WHERE id = $2
	`

	executor := r.GetExecutor(ctx)
	result, err := executor.ExecContext(ctx, query, paymentStatus, orderID)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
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

// Cancel cancels an order
func (r *OrderRepository) Cancel(ctx context.Context, orderID string) error {
	query := `
		UPDATE orders
		SET status = 'cancelled', cancelled_at = NOW()
		WHERE id = $1 AND status = 'pending'
	`

	executor := r.GetExecutor(ctx)
	result, err := executor.ExecContext(ctx, query, orderID)
	if err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("order not found or cannot be cancelled")
	}

	return nil
}

// GetExpired retrieves expired pending orders
func (r *OrderRepository) GetExpired(ctx context.Context) ([]*repository.Order, error) {
	query := `
		SELECT id, user_id, event_id, order_number, total_amount
		FROM orders
		WHERE status = 'pending' AND expires_at < NOW()
	`

	executor := r.GetExecutor(ctx)
	rows, err := executor.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get expired orders: %w", err)
	}
	defer rows.Close()

	var orders []*repository.Order
	for rows.Next() {
		order := &repository.Order{}

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.EventID,
			&order.OrderNumber,
			&order.TotalAmount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		orders = append(orders, order)
	}

	return orders, nil
}
