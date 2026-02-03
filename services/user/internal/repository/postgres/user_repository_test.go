package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/liveevent-platform/shared/database"
	"github.com/liveevent-platform/shared/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUserRepository_Create tests creating a user
func TestUserRepository_Create(t *testing.T) {
	// Skip if no database connection
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &models.User{
		BaseModel: models.BaseModel{
			ID: uuid.New().String(),
		},
		Email:        "test@example.com",
		PasswordHash: "hashedpassword",
		FirstName:    "John",
		LastName:     "Doe",
		Role:         string(models.RoleCustomer),
		Active:       true,
	}

	err := repo.Create(ctx, user)
	require.NoError(t, err)
	assert.NotZero(t, user.CreatedAt)
	assert.NotZero(t, user.UpdatedAt)
}

// TestUserRepository_GetByEmail tests retrieving a user by email
func TestUserRepository_GetByEmail(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create a user first
	email := "findme@example.com"
	user := &models.User{
		BaseModel: models.BaseModel{
			ID: uuid.New().String(),
		},
		Email:        email,
		PasswordHash: "hashedpassword",
		FirstName:    "Jane",
		LastName:     "Smith",
		Role:         string(models.RoleCustomer),
		Active:       true,
	}

	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Retrieve the user
	found, err := repo.GetByEmail(ctx, email)
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.FirstName, found.FirstName)
}

// TestUserRepository_Update tests updating a user
func TestUserRepository_Update(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create a user
	user := &models.User{
		BaseModel: models.BaseModel{
			ID: uuid.New().String(),
		},
		Email:        "update@example.com",
		PasswordHash: "hashedpassword",
		FirstName:    "Original",
		LastName:     "Name",
		Role:         string(models.RoleCustomer),
		Active:       true,
	}

	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Update the user
	user.FirstName = "Updated"
	user.LastName = "Name"
	err = repo.Update(ctx, user)
	require.NoError(t, err)

	// Verify update
	found, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", found.FirstName)
}

// TestUserRepository_CreateSession tests creating a user session
func TestUserRepository_CreateSession(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, cleanup := setupTestDB(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create a user first
	user := &models.User{
		BaseModel: models.BaseModel{
			ID: uuid.New().String(),
		},
		Email:        "session@example.com",
		PasswordHash: "hashedpassword",
		FirstName:    "Session",
		LastName:     "User",
		Role:         string(models.RoleCustomer),
		Active:       true,
	}

	err := repo.Create(ctx, user)
	require.NoError(t, err)

	// Create a session
	session := &models.UserSession{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		TokenHash: "token123",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	err = repo.CreateSession(ctx, session)
	require.NoError(t, err)
	assert.NotZero(t, session.CreatedAt)
}

// setupTestDB sets up a test database connection
func setupTestDB(t *testing.T) (*database.DB, func()) {
	t.Helper()

	// This would need to connect to a test database
	// For now, skip if DATABASE_URL is not set
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	// Parse connection string and create config
	// This is simplified - in practice you'd parse the URL properly
	cfg := database.PgxConfig{
		Host:              "localhost",
		Port:              5432,
		User:              "postgres",
		Password:          "postgres",
		Database:          "liveevent_test",
		SSLMode:           "disable",
		MaxConns:          5,
		MinConns:          2,
		MaxConnLifetime:   5 * time.Minute,
		MaxConnIdleTime:   10 * time.Minute,
		HealthCheckPeriod: 30 * time.Second,
	}

	ctx := context.Background()
	pgxDB, err := database.NewPgxConnection(ctx, cfg)
	require.NoError(t, err)
	db := database.NewDB(pgxDB)

	cleanup := func() {
		// Clean up test data
		pgxDB.Exec(ctx, "TRUNCATE users, user_sessions CASCADE")
		pgxDB.Close()
	}

	return db, cleanup
}
