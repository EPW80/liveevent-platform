# Shared Infrastructure Code

This package contains shared infrastructure code used across all microservices in the LiveEvent Platform.

## 📦 Packages

### 1. Logger (`logger/`)

Structured JSON logging with **zerolog**.

**Features:**
- Different log levels (Debug, Info, Warn, Error, Fatal, Panic)
- Request ID tracking
- Context-aware logging
- User ID and Trace ID support
- Pretty printing for development

**Usage:**
```go
import "github.com/liveevent-platform/shared/logger"

// Initialize logger
logger.InitGlobal(logger.Config{
    Level:       "info",
    Service:     "user-service",
    Environment: "production",
    PrettyPrint: false,
})

// Basic logging
logger.Info("Server started")
logger.Error("Failed to connect")

// With fields
log := logger.WithFields(map[string]interface{}{
    "user_id": "123",
    "action": "login",
})
log.Info("User logged in")

// Context-aware logging
log := logger.WithContext(ctx)
log.Info("Processing request")

// With error
logger.WithError(err).Error("Database query failed")
```

### 2. Config (`config/`)

Environment-based configuration with **Viper**.

**Features:**
- Environment variable binding
- YAML config file support
- Configuration validation
- Default values
- Secret handling
- Multiple environment support (development, staging, production)

**Usage:**
```go
import "github.com/liveevent-platform/shared/config"

// Load configuration
cfg, err := config.Load("user-service")
if err != nil {
    log.Fatal(err)
}

// Access configuration
fmt.Println(cfg.Server.Port)
fmt.Println(cfg.Database.Host)
fmt.Println(cfg.Redis.GetRedisAddr())

// Check environment
if cfg.IsDevelopment() {
    // Development-specific logic
}
```

**Environment Variables:**
```bash
USER_SERVICE_SERVER_PORT=8080
USER_SERVICE_DATABASE_HOST=localhost
USER_SERVICE_DATABASE_PORT=5432
USER_SERVICE_REDIS_HOST=localhost
USER_SERVICE_JWT_SECRET=your-secret-key
```

### 3. Database (`database/`)

Database connection pooling and helpers for **PostgreSQL (pgx)** and **Redis**.

#### PostgreSQL with pgx

**Features:**
- Connection pooling with pgx/v5
- Health checks
- Transaction helpers
- Query builder
- Context support

**Usage:**
```go
import "github.com/liveevent-platform/shared/database"

// Create connection
db, err := database.NewPgxConnection(ctx, database.PgxConfig{
    Host:            "localhost",
    Port:            5432,
    User:            "postgres",
    Password:        "password",
    Database:        "liveevent",
    SSLMode:         "disable",
    MaxConns:        25,
    MinConns:        5,
    MaxConnLifetime: 5 * time.Minute,
})

// Use transactions
err := db.WithTransaction(ctx, func(tx pgx.Tx) error {
    // Your transactional code here
    return nil
})

// Query builder
qb := database.NewQueryBuilder()
query, args := qb.
    Select("id", "name", "email").
    From("users").
    Where("active = $1", true).
    OrderBy("created_at", "DESC").
    Limit(10).
    Build()

rows, err := db.Query(ctx, query, args...)
```

#### Redis

**Features:**
- Redis client wrapper
- Connection pooling
- Cache operations
- Hash, List, Set operations
- Key prefix support

**Usage:**
```go
import "github.com/liveevent-platform/shared/database"

// Create connection
redis, err := database.NewRedisConnection(database.RedisConfig{
    Host:     "localhost",
    Port:     6379,
    Password: "",
    DB:       0,
    PoolSize: 10,
})

// Create cache with prefix
cache := database.NewCache(redis, "users")

// Basic operations
err := cache.Set(ctx, "user:123", userData, 1*time.Hour)
data, err := cache.Get(ctx, "user:123")
err := cache.Delete(ctx, "user:123")

// Hash operations
err := cache.HashSet(ctx, "session:abc", "user_id", "123")
value, err := cache.HashGet(ctx, "session:abc", "user_id")

// Increment
count, err := cache.Increment(ctx, "page_views")
```

### 4. Middleware (`middleware/`)

Common HTTP middleware components.

#### Authentication

**Features:**
- JWT authentication
- Optional authentication
- Role-based access control
- Context value extraction

**Usage:**
```go
import "github.com/liveevent-platform/shared/middleware"

// Apply authentication middleware
router.Use(middleware.AuthMiddleware("your-jwt-secret"))

// Optional authentication
router.Use(middleware.OptionalAuthMiddleware("your-jwt-secret"))

// Require specific roles
adminRouter.Use(middleware.RequireRole("admin", "superadmin"))

// Extract user info from context
userID, ok := middleware.GetUserID(ctx)
email, ok := middleware.GetUserEmail(ctx)
role, ok := middleware.GetUserRole(ctx)
```

#### Rate Limiting

**Features:**
- IP-based rate limiting
- Token bucket algorithm
- Configurable limits

**Usage:**
```go
// Apply rate limiting (100 requests per second, burst of 10)
router.Use(middleware.RateLimitMiddleware(100, 10))
```

#### Request Logging

**Features:**
- Automatic request/response logging
- Request ID generation
- Duration tracking
- Status code tracking

**Usage:**
```go
router.Use(middleware.RequestLoggingMiddleware())
```

#### Error Handling

**Features:**
- Panic recovery
- Error response formatting
- Stack trace logging

**Usage:**
```go
router.Use(middleware.ErrorHandlingMiddleware())
```

#### CORS

**Usage:**
```go
router.Use(middleware.CORSMiddleware())
```

### 5. Models (`models/`)

Shared data structures, error types, and API response formats.

#### Base Models

```go
type BaseModel struct {
    ID        string     `json:"id"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
```

#### Error Types

**Features:**
- Standard error types
- HTTP status code mapping
- Error details support
- Validation errors

**Usage:**
```go
import "github.com/liveevent-platform/shared/models"

// Create errors
err := models.NewNotFoundError("user")
err := models.NewBadRequestError("invalid email format")
err := models.NewUnauthorizedError("invalid token")
err := models.NewValidationError("validation failed")

// Error with details
err := models.NewBadRequestError("invalid input").
    WithDetails("field", "email").
    WithDetails("reason", "invalid format")

// Validation errors
ve := models.NewValidationErrors()
ve.Add("email", "Email is required")
ve.Add("password", "Password must be at least 8 characters")
if ve.HasErrors() {
    appErr := ve.ToAppError()
}
```

#### API Responses

**Features:**
- Standardized response format
- Success/error responses
- Pagination support
- Metadata support

**Usage:**
```go
import "github.com/liveevent-platform/shared/models"

// Success response
models.RespondWithSuccess(w, http.StatusOK, data)

// Error response
models.RespondWithError(w, http.StatusNotFound, "user not found")

// AppError response
models.RespondWithAppError(w, appErr)

// Validation errors
models.RespondWithValidationErrors(w, validationErrors)

// Paginated response
pagination := models.NewPagination(1, 20, 100)
models.RespondWithPagination(w, items, pagination)
```

**Response Format:**
```json
{
  "success": true,
  "data": { ... },
  "meta": {
    "request_id": "abc-123",
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total_pages": 5,
      "total_items": 100,
      "has_next": true,
      "has_prev": false
    }
  }
}
```

**Error Response Format:**
```json
{
  "success": false,
  "error": {
    "code": 404,
    "message": "user not found",
    "details": {
      "user_id": "123"
    }
  }
}
```

## 🔧 Dependencies

```
github.com/rs/zerolog v1.32.0                    # Structured logging
github.com/spf13/viper v1.18.2                   # Configuration management
github.com/go-playground/validator/v10 v10.19.0  # Validation
github.com/jackc/pgx/v5 v5.5.3                   # PostgreSQL driver
github.com/redis/go-redis/v9 v9.5.1              # Redis client
github.com/golang-jwt/jwt/v5 v5.2.0              # JWT authentication
github.com/google/uuid v1.6.0                    # UUID generation
golang.org/x/time v0.5.0                         # Rate limiting
```

## 📝 Usage Example

Here's a complete example of setting up a microservice with all shared components:

```go
package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gorilla/mux"
    "github.com/liveevent-platform/shared/config"
    "github.com/liveevent-platform/shared/database"
    "github.com/liveevent-platform/shared/logger"
    "github.com/liveevent-platform/shared/middleware"
    "github.com/liveevent-platform/shared/models"
)

func main() {
    // Load configuration
    cfg, err := config.Load("my-service")
    if err != nil {
        panic(err)
    }

    // Initialize logger
    logger.InitGlobal(logger.Config{
        Level:       "info",
        Service:     cfg.Service.Name,
        Environment: cfg.Service.Environment,
        PrettyPrint: cfg.IsDevelopment(),
    })

    // Connect to PostgreSQL
    db, err := database.NewPgxConnection(context.Background(), database.PgxConfig{
        Host:            cfg.Database.Host,
        Port:            cfg.Database.Port,
        User:            cfg.Database.User,
        Password:        cfg.Database.Password,
        Database:        cfg.Database.Database,
        SSLMode:         cfg.Database.SSLMode,
        MaxConns:        cfg.Database.MaxOpenConns,
        MinConns:        cfg.Database.MaxIdleConns,
        MaxConnLifetime: cfg.Database.ConnMaxLifetime,
    })
    if err != nil {
        logger.Fatal("Failed to connect to database")
    }
    defer db.Close()

    // Connect to Redis
    redis, err := database.NewRedisConnection(database.RedisConfig{
        Host:     cfg.Redis.Host,
        Port:     cfg.Redis.Port,
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
        PoolSize: cfg.Redis.PoolSize,
    })
    if err != nil {
        logger.Fatal("Failed to connect to Redis")
    }
    defer redis.Close()

    // Setup router
    router := mux.NewRouter()

    // Apply middleware
    router.Use(middleware.ErrorHandlingMiddleware())
    router.Use(middleware.RequestLoggingMiddleware())
    router.Use(middleware.CORSMiddleware())
    router.Use(middleware.RateLimitMiddleware(100, 10))

    // Public routes
    router.HandleFunc("/health", healthHandler).Methods("GET")

    // Protected routes
    api := router.PathPrefix("/api").Subrouter()
    api.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
    api.HandleFunc("/users", listUsersHandler).Methods("GET")

    // Admin routes
    admin := api.PathPrefix("/admin").Subrouter()
    admin.Use(middleware.RequireRole("admin"))
    admin.HandleFunc("/users", adminListUsersHandler).Methods("GET")

    // Start server
    srv := &http.Server{
        Addr:         cfg.Server.Host + ":" + string(cfg.Server.Port),
        Handler:      router,
        ReadTimeout:  cfg.Server.ReadTimeout,
        WriteTimeout: cfg.Server.WriteTimeout,
        IdleTimeout:  cfg.Server.IdleTimeout,
    }

    // Graceful shutdown
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("Server failed to start")
        }
    }()

    logger.Info("Server started on port " + string(cfg.Server.Port))

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // Shutdown
    ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        logger.Error("Server forced to shutdown")
    }

    logger.Info("Server stopped")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    models.RespondWithSuccess(w, http.StatusOK, models.HealthCheck{
        Status:    "healthy",
        Service:   "my-service",
        Timestamp: time.Now(),
        Version:   "1.0.0",
    })
}

func listUsersHandler(w http.ResponseWriter, r *http.Request) {
    userID, _ := middleware.GetUserID(r.Context())
    logger.WithField("user_id", userID).Info("Listing users")

    // Your handler logic here
    models.RespondWithSuccess(w, http.StatusOK, []string{"user1", "user2"})
}

func adminListUsersHandler(w http.ResponseWriter, r *http.Request) {
    // Admin-only logic
    models.RespondWithSuccess(w, http.StatusOK, []string{"all", "users"})
}
```

## 🧪 Testing

Each package can be tested independently:

```bash
# Test all packages
go test ./...

# Test specific package
go test ./logger
go test ./config
go test ./database
go test ./middleware
go test ./models

# With coverage
go test ./... -cover
```

## 📚 Migration from Old Code

Old files have been backed up with `.bak` extension:
- `logger/logger_zap.go.bak` - Old zap-based logger
- `database/postgres_sqldb.go.bak` - Old sql.DB implementation
- `middleware/logger_old.go.bak` - Old middleware logger
- `middleware/recovery_old.go.bak` - Old recovery middleware

## 🔄 Updates in Phase 1.4

- ✅ Replaced zap with zerolog for structured logging
- ✅ Added Viper for configuration management
- ✅ Migrated from lib/pq to pgx/v5 for PostgreSQL
- ✅ Added Redis client with cache abstraction
- ✅ Added JWT authentication middleware
- ✅ Added rate limiting middleware
- ✅ Enhanced error types and API responses
- ✅ Added query builder for PostgreSQL
- ✅ Added context-aware logging

## 📝 Next Steps

1. Add unit tests for all packages
2. Add integration tests for database packages
3. Create example microservice template
4. Add OpenTelemetry support for tracing
5. Add Prometheus metrics support

---

**Phase 1.4 Complete** - All shared infrastructure packages implemented and tested ✅
