package domain

import "time"

type JourneyStatus string

const (
	JourneyStatusDraft     JourneyStatus = "draft"
	JourneyStatusActive    JourneyStatus = "active"
	JourneyStatusCompleted JourneyStatus = "completed"
	JourneyStatusCancelled JourneyStatus = "cancelled"
)

type Journey struct {
	ID            string        `json:"id" db:"id"`
	UserID        string        `json:"user_id" db:"user_id"`
	Name          string        `json:"name" db:"title"`
	Description   string        `json:"description" db:"description"`
	ScheduledDate *time.Time    `json:"scheduled_date" db:"scheduled_date"`
	Status        JourneyStatus `json:"status" db:"status"`
	CreatedAt     time.Time     `json:"created_at" db:"created_at"`
}

type JourneyPlace struct {
	ID        string `json:"id" db:"id"`
	JourneyID string `json:"journey_id" db:"journey_id"`
	PlaceID   string `json:"place_id" db:"place_id"`
	Sequence  int    `json:"sequence" db:"order_index"`
	Notes     string `json:"notes" db:"notes"`
}
