package repository

import (
	"context"
	"time"

	"github.com/liveevent-platform/shared/models"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *models.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id string) (*models.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// Update updates a user
	Update(ctx context.Context, user *models.User) error

	// Delete soft deletes a user
	Delete(ctx context.Context, id string) error

	// List retrieves users with pagination
	List(ctx context.Context, limit, offset int) ([]*models.User, error)

	// UpdatePassword updates user password hash
	UpdatePassword(ctx context.Context, userID, passwordHash string) error

	// VerifyEmail marks email as verified
	VerifyEmail(ctx context.Context, userID string) error

	// CreateSession creates a new user session
	CreateSession(ctx context.Context, session *models.UserSession) error

	// GetSession retrieves a session by token hash
	GetSession(ctx context.Context, tokenHash string) (*models.UserSession, error)

	// DeleteSession deletes a session
	DeleteSession(ctx context.Context, sessionID string) error

	// DeleteExpiredSessions deletes all expired sessions
	DeleteExpiredSessions(ctx context.Context) (int64, error)
}

// UserProfile represents extended user information
type UserProfile struct {
	UserID      string
	AvatarURL   string
	Bio         string
	DateOfBirth *time.Time
	Address     map[string]interface{}
	Preferences map[string]interface{}
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// UserProfileRepository defines the interface for user profile operations
type UserProfileRepository interface {
	// Create creates a user profile
	Create(ctx context.Context, profile *UserProfile) error

	// GetByUserID retrieves a user profile
	GetByUserID(ctx context.Context, userID string) (*UserProfile, error)

	// Update updates a user profile
	Update(ctx context.Context, profile *UserProfile) error
}
