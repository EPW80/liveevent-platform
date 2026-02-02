package models

import "time"

// Event represents an event
type Event struct {
	BaseModel
	Title       string    `json:"title" bson:"title"`
	Description string    `json:"description" bson:"description"`
	OrganizerID string    `json:"organizer_id" bson:"organizer_id"`
	VenueID     string    `json:"venue_id" bson:"venue_id"`
	StartTime   time.Time `json:"start_time" bson:"start_time"`
	EndTime     time.Time `json:"end_time" bson:"end_time"`
	Status      string    `json:"status" bson:"status"`
	Category    string    `json:"category" bson:"category"`
	Tags        []string  `json:"tags" bson:"tags"`
}

// EventStatus defines event statuses
type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusCompleted EventStatus = "completed"
)

// Venue represents an event venue
type Venue struct {
	BaseModel
	Name     string  `json:"name" bson:"name"`
	Address  string  `json:"address" bson:"address"`
	City     string  `json:"city" bson:"city"`
	State    string  `json:"state" bson:"state"`
	Country  string  `json:"country" bson:"country"`
	Capacity int     `json:"capacity" bson:"capacity"`
	Lat      float64 `json:"lat" bson:"lat"`
	Lng      float64 `json:"lng" bson:"lng"`
}
