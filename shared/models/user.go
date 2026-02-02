package models

import "time"

// User represents a user in the system
type User struct {
	BaseModel
	Email         string `json:"email" bson:"email"`
	PasswordHash  string `json:"-" bson:"password_hash"`
	FirstName     string `json:"first_name" bson:"first_name"`
	LastName      string `json:"last_name" bson:"last_name"`
	Phone         string `json:"phone,omitempty" bson:"phone,omitempty"`
	Role          string `json:"role" bson:"role"`
	Active        bool   `json:"active" bson:"active"`
	EmailVerified bool   `json:"email_verified" bson:"email_verified"`
}

// UserRole defines user roles
type UserRole string

const (
	RoleAdmin     UserRole = "admin"
	RoleOrganizer UserRole = "organizer"
	RoleCustomer  UserRole = "customer"
)

// UserSession represents a user session
type UserSession struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TokenHash string    `json:"-"`
	IPAddress string    `json:"ip_address,omitempty"`
	UserAgent string    `json:"user_agent,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
